//go:build windows

package core

import (
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

var (
	procMidiOutGetNumDevs = winmmDLL.NewProc("midiOutGetNumDevs")
	procMidiOutOpen       = winmmDLL.NewProc("midiOutOpen")
	procMidiOutShortMsg   = winmmDLL.NewProc("midiOutShortMsg")
	procMidiOutReset      = winmmDLL.NewProc("midiOutReset")
	procMidiOutClose      = winmmDLL.NewProc("midiOutClose")

	procWaveOutOpen            = winmmDLL.NewProc("waveOutOpen")
	procWaveOutPrepareHeader   = winmmDLL.NewProc("waveOutPrepareHeader")
	procWaveOutWrite           = winmmDLL.NewProc("waveOutWrite")
	procWaveOutReset           = winmmDLL.NewProc("waveOutReset")
	procWaveOutUnprepareHeader = winmmDLL.NewProc("waveOutUnprepareHeader")
	procWaveOutClose           = winmmDLL.NewProc("waveOutClose")
)

const (
	midiMapper   = ^uintptr(0) // (UINT)-1
	waveMapper   = ^uintptr(0) // (UINT)-1
	callbackNull = 0
	whdrDone     = 0x00000001
	waveFmtPCM   = 1
)

type waveFormatEx struct {
	wFormatTag      uint16
	nChannels       uint16
	nSamplesPerSec  uint32
	nAvgBytesPerSec uint32
	nBlockAlign     uint16
	wBitsPerSample  uint16
	cbSize          uint16
}

type waveHdr struct {
	lpData          uintptr
	dwBufferLength  uint32
	dwBytesRecorded uint32
	dwUser          uintptr
	dwFlags         uint32
	dwLoops         uint32
	lpNext          uintptr
	reserved        uintptr
}

func midiMsg(status, d1, d2 byte) uintptr {
	return uintptr(status) | (uintptr(d1) << 8) | (uintptr(d2) << 16)
}

// PianoAudition plays audition audio using Windows native GM Acoustic Grand Piano
// (midiOutOpen Program 0 with warm concert hall reverb), reporting live progress.
type PianoAudition struct {
	mu      sync.Mutex
	playing atomic.Bool
	cancel  atomic.Bool
	doneCh  chan struct{}
}

func NewPianoAudition() *PianoAudition {
	return &PianoAudition{}
}

func (a *PianoAudition) IsPlaying() bool {
	return a.playing.Load()
}

func (a *PianoAudition) Stop() {
	a.cancel.Store(true)
	a.mu.Lock()
	done := a.doneCh
	a.mu.Unlock()
	if done != nil {
		<-done
	}
	a.playing.Store(false)
}

func (a *PianoAudition) Start(notes []PlanNote, totalSec, speed float64, onProgress func(elapsedSec, totalSec float64), onFinished func()) {
	a.Stop()
	if len(notes) == 0 {
		return
	}

	spd := clampFloat(speed, 0.5, 2.0)
	wallTotal := totalSec / spd
	a.cancel.Store(false)
	a.playing.Store(true)

	done := make(chan struct{})
	a.mu.Lock()
	a.doneCh = done
	a.mu.Unlock()

	notesCopy := append([]PlanNote(nil), notes...)
	go func() {
		defer close(done)
		defer func() {
			a.playing.Store(false)
			if onFinished != nil {
				onFinished()
			}
		}()

		numDevs, _, _ := procMidiOutGetNumDevs.Call()
		var hmo uintptr
		opened := false
		if numDevs > 0 {
			r, _, _ := procMidiOutOpen.Call(uintptr(unsafe.Pointer(&hmo)), midiMapper, 0, 0, callbackNull)
			if r == 0 && hmo != 0 {
				opened = true
			}
		}

		if opened {
			a.playMidiGrandPiano(hmo, notesCopy, spd, wallTotal, onProgress)
		} else {
			a.playWarmPianoFallback(notesCopy, totalSec, spd, wallTotal, onProgress)
		}
	}()
}

func (a *PianoAudition) playMidiGrandPiano(hmo uintptr, notes []PlanNote, spd, wallTotal float64, onProgress func(float64, float64)) {
	_, _, _ = procTimeBeginPeriod.Call(1)
	defer procTimeEndPeriod.Call(1)

	// Channel 0: Acoustic Grand Piano (Program 0) with warm hall reverb
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xC0, 0, 0))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 7, 114))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 11, 122))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 91, 56))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 93, 14))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 64, 0))

	type ev struct {
		timeSec float64
		isOn    bool
		pitch   byte
		vel     byte
	}
	evs := make([]ev, 0, len(notes)*2)
	for i, n := range notes {
		onT := n.StartSec / spd
		dur := n.DurationSec / spd
		offT := onT + math.Max(0.14, dur*1.12)
		if i+1 < len(notes) {
			nextOn := notes[i+1].StartSec / spd
			if notes[i+1].MIDI == n.MIDI && offT >= nextOn-0.015 {
				offT = math.Max(onT+0.04, nextOn-0.018)
			}
		}
		vel := byte(82)
		if dur >= 0.65 {
			vel = 98
		} else if dur >= 0.35 {
			vel = 90
		}
		p := byte(clampInt(n.MIDI, 21, 108))
		evs = append(evs, ev{timeSec: onT, isOn: true, pitch: p, vel: vel})
		evs = append(evs, ev{timeSec: offT, isOn: false, pitch: p, vel: 0})
	}

	sort.SliceStable(evs, func(i, j int) bool {
		if math.Abs(evs[i].timeSec-evs[j].timeSec) > 1e-6 {
			return evs[i].timeSec < evs[j].timeSec
		}
		return !evs[i].isOn && evs[j].isOn
	})

	t0 := time.Now()
	lastEmit := time.Time{}
	emitProg := func(force bool) {
		if onProgress == nil {
			return
		}
		now := time.Now()
		if !force && now.Sub(lastEmit) < 55*time.Millisecond {
			return
		}
		lastEmit = now
		el := math.Min(wallTotal, now.Sub(t0).Seconds())
		onProgress(el, wallTotal)
	}
	emitProg(true)

	for _, e := range evs {
		for !a.cancel.Load() {
			emitProg(false)
			rem := e.timeSec - time.Since(t0).Seconds()
			if rem <= 0.001 {
				break
			}
			if rem > 0.015 {
				time.Sleep(8 * time.Millisecond)
			} else {
				time.Sleep(1 * time.Millisecond)
			}
		}
		if a.cancel.Load() {
			break
		}
		if e.isOn {
			_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0x90, e.pitch, e.vel))
		} else {
			_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0x80, e.pitch, 0))
		}
	}

	if !a.cancel.Load() {
		tailEnd := time.Now().Add(450 * time.Millisecond)
		for !a.cancel.Load() && time.Now().Before(tailEnd) {
			emitProg(false)
			time.Sleep(15 * time.Millisecond)
		}
		emitProg(true)
	}

	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 64, 0))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 123, 0))
	_, _, _ = procMidiOutShortMsg.Call(hmo, midiMsg(0xB0, 120, 0))
	_, _, _ = procMidiOutReset.Call(hmo)
	_, _, _ = procMidiOutClose.Call(hmo)
}

func (a *PianoAudition) playWarmPianoFallback(notes []PlanNote, totalSec, spd, wallTotal float64, onProgress func(float64, float64)) {
	const sr = 44100
	const twoPi = 2.0 * math.Pi
	renderSec := math.Min(90.0, totalSec/spd+1.2)
	numSamples := int(renderSec * sr)
	if numSamples <= 0 {
		return
	}
	mix := make([]float32, numSamples)

	for _, n := range notes {
		startT := n.StartSec / spd
		if startT >= renderSec {
			break
		}
		ringT := math.Min(2.4, math.Max(0.45, (n.DurationSec/spd)*1.45))
		endT := math.Min(renderSec, startT+ringT)
		freq := 440.0 * math.Pow(2.0, float64(n.MIDI-69)/12.0)
		s0 := int(startT * sr)
		s1 := min(numSamples, int(endT*sr))
		for i := s0; i < s1; i++ {
			t := float64(i-s0) / sr
			attack := math.Min(1.0, t/0.008)
			e1 := math.Exp(-t * 2.1)
			e2 := math.Exp(-t * 4.2)
			e3 := math.Exp(-t * 7.5)
			e4 := math.Exp(-t * 12.0)
			ph := twoPi * freq * t
			sample := 0.64*e1*math.Sin(ph) + 0.24*e2*math.Sin(2*ph) + 0.08*e3*math.Sin(3*ph) + 0.04*e4*math.Sin(4*ph)
			mix[i] += float32(sample * attack * 0.34)
		}
	}

	pcm := make([]int16, numSamples)
	for i, v := range mix {
		c := math.Tanh(float64(v))
		pcm[i] = int16(clampFloat(c, -1, 1) * 30000.0)
	}

	wf := waveFormatEx{
		wFormatTag:      waveFmtPCM,
		nChannels:       1,
		nSamplesPerSec:  sr,
		wBitsPerSample:  16,
		nBlockAlign:     2,
		nAvgBytesPerSec: sr * 2,
	}
	var hwo uintptr
	if r, _, _ := procWaveOutOpen.Call(uintptr(unsafe.Pointer(&hwo)), waveMapper, uintptr(unsafe.Pointer(&wf)), 0, 0, callbackNull); r == 0 && hwo != 0 {
		hdr := waveHdr{
			lpData:         uintptr(unsafe.Pointer(&pcm[0])),
			dwBufferLength: uint32(len(pcm) * 2),
		}
		_, _, _ = procWaveOutPrepareHeader.Call(hwo, uintptr(unsafe.Pointer(&hdr)), unsafe.Sizeof(hdr))
		_, _, _ = procWaveOutWrite.Call(hwo, uintptr(unsafe.Pointer(&hdr)), unsafe.Sizeof(hdr))
		t0 := time.Now()
		for !a.cancel.Load() && (hdr.dwFlags&whdrDone) == 0 {
			if onProgress != nil {
				onProgress(math.Min(wallTotal, time.Since(t0).Seconds()), wallTotal)
			}
			time.Sleep(55 * time.Millisecond)
		}
		if a.cancel.Load() {
			_, _, _ = procWaveOutReset.Call(hwo)
		}
		_, _, _ = procWaveOutUnprepareHeader.Call(hwo, uintptr(unsafe.Pointer(&hdr)), unsafe.Sizeof(hdr))
		_, _, _ = procWaveOutClose.Call(hwo)
	}
}
