package core

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const maxMidiNotes = 2000

type MidiImportResult struct {
	OK             bool
	Error          string
	Song           Song
	TrackIndex     int
	TrackName      string
	TrackReason    string
	TruncatedCount int
}

type midiNote struct {
	startTick uint64
	endTick   uint64
	startSec  float64
	endSec    float64
	pitch     int
	channel   int
	track     int
}

type tempoEvent struct {
	tick      uint64
	usPerBeat uint32
}

type parsedMidi struct {
	ticksPerBeat float64
	tempos       []tempoEvent
	trackNames   map[int]string
	allNotes     []midiNote
	numTracks    int
}

type byteReader struct {
	p   []byte
	pos int
}

func (r *byteReader) has(n int) bool { return r.pos+n <= len(r.p) }
func (r *byteReader) u8() byte {
	if !r.has(1) {
		return 0
	}
	b := r.p[r.pos]
	r.pos++
	return b
}
func (r *byteReader) u16() uint16 {
	hi := uint16(r.u8())
	lo := uint16(r.u8())
	return (hi << 8) | lo
}
func (r *byteReader) u32() uint32 {
	a := uint32(r.u8())
	b := uint32(r.u8())
	c := uint32(r.u8())
	d := uint32(r.u8())
	return (a << 24) | (b << 16) | (c << 8) | d
}
func (r *byteReader) vlq() uint32 {
	var v uint32
	for i := 0; i < 4 && r.has(1); i++ {
		b := r.u8()
		v = (v << 7) | uint32(b&0x7F)
		if b&0x80 == 0 {
			break
		}
	}
	return v
}

var melodyKeywords = []string{
	"melody", "lead", "main", "vocal", "solo", "voice", "singer", "theme",
	"主音", "主旋律", "主旋", "旋律", "主奏", "主轨", "主声道", "人声",
}

func parseMidiBytes(data []byte) (*parsedMidi, string) {
	if len(data) < 14 || !bytes.Equal(data[:4], []byte("MThd")) {
		return nil, "不是有效的 Standard MIDI (.mid) 文件"
	}

	r := byteReader{p: data, pos: 4}
	hdrLen := int(r.u32())
	if hdrLen < 6 || !r.has(hdrLen) {
		return nil, "MIDI 文件头损坏"
	}
	_ = r.u16() // format
	numTracks := int(r.u16())
	division := r.u16()
	if hdrLen > 6 {
		r.pos += hdrLen - 6
	}
	if (division&0x8000) != 0 || division == 0 {
		return nil, "暂不支持 SMPTE 时间码格式的 MIDI 文件"
	}

	pm := &parsedMidi{
		ticksPerBeat: float64(division),
		trackNames:   make(map[int]string),
		numTracks:    numTracks,
	}

	for t := 0; t < numTracks && r.has(8); t++ {
		if !bytes.Equal(r.p[r.pos:r.pos+4], []byte("MTrk")) {
			break
		}
		r.pos += 4
		trkLen := int(r.u32())
		trkEnd := min(len(r.p), r.pos+trkLen)

		var tick uint64
		var runningStatus byte
		active := make(map[int]uint64)

		for r.pos < trkEnd {
			tick += uint64(r.vlq())
			if r.pos >= trkEnd {
				break
			}
			status := r.p[r.pos]
			if status&0x80 != 0 {
				r.pos++
				if status < 0xF0 {
					runningStatus = status
				}
			} else {
				status = runningStatus
			}

			switch {
			case status == 0xFF:
				metaType := r.u8()
				mlen := int(r.vlq())
				endPos := min(trkEnd, r.pos+mlen)
				if metaType == 0x51 && mlen == 3 && r.pos+3 <= endPos {
					usPerBeat := (uint32(r.p[r.pos]) << 16) | (uint32(r.p[r.pos+1]) << 8) | uint32(r.p[r.pos+2])
					if usPerBeat > 0 {
						pm.tempos = append(pm.tempos, tempoEvent{tick: tick, usPerBeat: usPerBeat})
					}
				} else if metaType == 0x03 && mlen > 0 && pm.trackNames[t] == "" {
					name := strings.TrimSpace(DecodeTextAuto(r.p[r.pos:endPos]))
					if name != "" {
						pm.trackNames[t] = name
					}
				}
				r.pos = endPos
			case status == 0xF0 || status == 0xF7:
				slen := int(r.vlq())
				r.pos = min(trkEnd, r.pos+slen)
			default:
				kind := status & 0xF0
				ch := int(status & 0x0F)
				switch kind {
				case 0x90, 0x80:
					pitch := int(r.u8())
					vel := r.u8()
					key := ch*128 + pitch
					if kind == 0x90 && vel > 0 {
						if prevStart, exists := active[key]; exists && tick > prevStart {
							pm.allNotes = append(pm.allNotes, midiNote{
								startTick: prevStart, endTick: tick, pitch: pitch, channel: ch, track: t,
							})
						}
						active[key] = tick
					} else {
						if start, ok := active[key]; ok {
							if tick > start {
								pm.allNotes = append(pm.allNotes, midiNote{
									startTick: start, endTick: tick, pitch: pitch, channel: ch, track: t,
								})
							}
							delete(active, key)
						}
					}
				case 0xC0, 0xD0:
					_ = r.u8()
				case 0xA0, 0xB0, 0xE0:
					_ = r.u8()
					_ = r.u8()
				}
			}
		}
		// Flush unclosed notes at track end
		for key, start := range active {
			if tick > start {
				pm.allNotes = append(pm.allNotes, midiNote{
					startTick: start, endTick: tick, pitch: key % 128, channel: key / 128, track: t,
				})
			}
		}
		r.pos = trkEnd
	}

	if len(pm.allNotes) == 0 {
		return nil, "MIDI 中未找到音符"
	}

	// Build sorted piecewise tempo map (default 500000 us/beat = 120 BPM)
	sort.SliceStable(pm.tempos, func(i, j int) bool { return pm.tempos[i].tick < pm.tempos[j].tick })
	if len(pm.tempos) == 0 || pm.tempos[0].tick > 0 {
		pm.tempos = append([]tempoEvent{{tick: 0, usPerBeat: 500000}}, pm.tempos...)
	}

	// Convert every note tick -> exact seconds using all tempo events
	for i := range pm.allNotes {
		pm.allNotes[i].startSec = pm.tickToSec(pm.allNotes[i].startTick)
		pm.allNotes[i].endSec = pm.tickToSec(pm.allNotes[i].endTick)
	}
	return pm, ""
}

func (pm *parsedMidi) tickToSec(target uint64) float64 {
	var sec float64
	var curTick uint64
	curUS := pm.tempos[0].usPerBeat
	for _, te := range pm.tempos[1:] {
		if te.tick >= target {
			break
		}
		if te.tick > curTick {
			sec += (float64(te.tick-curTick) / pm.ticksPerBeat) * (float64(curUS) / 1e6)
			curTick = te.tick
		}
		curUS = te.usPerBeat
	}
	if target > curTick {
		sec += (float64(target-curTick) / pm.ticksPerBeat) * (float64(curUS) / 1e6)
	}
	return sec
}

func (pm *parsedMidi) initialBPM() float64 {
	if len(pm.tempos) == 0 || pm.tempos[0].usPerBeat == 0 {
		return 110.0
	}
	return clampFloat(60000000.0/float64(pm.tempos[0].usPerBeat), 40.0, 220.0)
}

func (pm *parsedMidi) describeTracks() ([]MidiTrackInfo, int, string) {
	byTrack := make(map[int][]midiNote)
	for _, n := range pm.allNotes {
		byTrack[n.track] = append(byTrack[n.track], n)
	}
	var ids []int
	for tid := range byTrack {
		ids = append(ids, tid)
	}
	sort.Ints(ids)

	tracks := make([]MidiTrackInfo, 0, len(ids))
	for _, tid := range ids {
		ns := byTrack[tid]
		nonDrum := 0
		pMin, pMax := 127, 0
		for _, n := range ns {
			if n.channel != 9 {
				nonDrum++
				if n.pitch < pMin {
					pMin = n.pitch
				}
				if n.pitch > pMax {
					pMax = n.pitch
				}
			}
		}
		if nonDrum == 0 {
			pMin, pMax = 0, 0
		}
		tracks = append(tracks, MidiTrackInfo{
			Index:     tid,
			Name:      pm.trackNames[tid],
			NoteCount: nonDrum,
			AllNotes:  len(ns),
			PitchMin:  pMin,
			PitchMax:  pMax,
		})
	}

	if len(tracks) == 0 {
		return nil, -1, ""
	}
	if len(tracks) == 1 {
		tracks[0].Recommended = true
		return tracks, tracks[0].Index, "单音轨"
	}

	// 1. Prefer track whose name matches melody keywords
	for i := range tracks {
		if tracks[i].NoteCount == 0 {
			continue
		}
		lo := strings.ToLower(tracks[i].Name)
		for _, kw := range melodyKeywords {
			if strings.Contains(lo, kw) {
				tracks[i].Recommended = true
				return tracks, tracks[i].Index, fmt.Sprintf("轨道名匹配「%s」", kw)
			}
		}
	}

	// 2. Otherwise pick highest melody score (higher average pitch + strong note count)
	bestIdx := 0
	bestScore := -1e9
	for i, tr := range tracks {
		if tr.NoteCount == 0 {
			continue
		}
		if tr.NoteCount < 4 && len(tracks) > 1 {
			continue
		}
		ns := byTrack[tr.Index]
		sumPitch := 0.0
		cnt := 0
		for _, n := range ns {
			if n.channel != 9 {
				sumPitch += float64(n.pitch)
				cnt++
			}
		}
		avgPitch := sumPitch / float64(max(1, cnt))
		score := avgPitch*1.5 + math.Min(float64(tr.NoteCount), 450.0)*0.28
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	tracks[bestIdx].Recommended = true
	return tracks, tracks[bestIdx].Index, fmt.Sprintf("主旋律推荐（%d 音符）", tracks[bestIdx].NoteCount)
}

func isMonophonicNotes(notes []midiNote) bool {
	end := -1.0
	for _, n := range notes {
		if n.startSec < end-0.012 {
			return false
		}
		if n.endSec > end {
			end = n.endSec
		}
	}
	return true
}

func pickMonophonicChannel(notes []midiNote) ([]midiNote, bool) {
	byCh := make(map[int][]midiNote)
	for _, n := range notes {
		if n.channel == 9 {
			continue
		}
		byCh[n.channel] = append(byCh[n.channel], n)
	}
	if len(byCh) <= 1 {
		return nil, false
	}
	var best []midiNote
	for _, grp := range byCh {
		sort.Slice(grp, func(i, j int) bool {
			if grp[i].startSec != grp[j].startSec {
				return grp[i].startSec < grp[j].startSec
			}
			return grp[i].pitch > grp[j].pitch
		})
		if isMonophonicNotes(grp) && len(grp) > len(best) {
			best = grp
		}
	}
	if len(best) >= 4 {
		return best, true
	}
	return nil, false
}

// findBestTonic enumerates MIDI tonics [36..96] to find the cleanest key/octave
// minimizing octave folds, middle-mouse sharps, and left-mouse low octaves.
func findBestTonic(notes []midiNote) int {
	pitches := make([]int, len(notes))
	present := make(map[int]bool, len(notes))
	for i, n := range notes {
		pitches[i] = n.pitch
		present[n.pitch] = true
	}
	sorted := append([]int(nil), pitches...)
	sort.Ints(sorted)
	center := sorted[len(sorted)/2]

	bestTonic := 72 // C5 fallback
	bestCost := math.MaxInt
	bestPresent := false
	bestDist := math.MaxInt

	for tonic := 36; tonic <= 96; tonic++ {
		folded, sharp, low, high := 0, 0, 0, 0
		for _, p := range pitches {
			rel := p - tonic
			for rel < -12 {
				rel += 12
				folded++
			}
			for rel > 24 {
				rel -= 12
				folded++
			}
			s := rel
			if s < 0 {
				low++
				s += 12
			} else if s > 12 {
				high++
				s -= 12
			}
			if diatonicIdx(s) < 0 {
				sharp++
			}
		}
		cost := folded*1000 + sharp*10 + low*4 + high*3
		isPres := present[tonic]
		dist := absInt(tonic - center)

		better := false
		if cost < bestCost {
			better = true
		} else if cost == bestCost {
			if isPres && !bestPresent {
				better = true
			} else if isPres == bestPresent && dist < bestDist {
				better = true
			}
		}
		if better {
			bestCost = cost
			bestTonic = tonic
			bestPresent = isPres
			bestDist = dist
		}
	}
	return bestTonic
}

func midiSemitoneToToken(relSemi int) string {
	for relSemi < -12 {
		relSemi += 12
	}
	for relSemi > 24 {
		relSemi -= 12
	}
	prefix := ""
	s := relSemi
	if s < 0 {
		prefix = "_"
		s += 12
	} else if s >= 12 {
		prefix = "^"
		s -= 12
		if s >= 12 {
			s -= 12
		}
	}
	names := [12]string{"1", "#1", "2", "#2", "3", "4", "#4", "5", "#5", "6", "#6", "7"}
	return prefix + names[s%12]
}

// formatBeatsSuffix preserves clean binary fractions AND triplets (1/3, 2/3, 1/6)
// as well as smooth decimal durations for expressive/rubato tempo changes.
func formatBeatsSuffix(beats float64) string {
	b := clampFloat(beats, 0.08, 12.0)
	if math.Abs(b-1.0) < 0.03 {
		return ""
	}
	type frac struct {
		val float64
		str string
	}
	common := []frac{
		{0.25, ":1/4"}, {1.0 / 3.0, ":1/3"}, {0.5, ":1/2"},
		{2.0 / 3.0, ":2/3"}, {0.75, ":3/4"}, {1.5, ":1.5"},
		{2.0, ":2"}, {3.0, ":3"}, {4.0, ":4"},
	}
	for _, f := range common {
		if math.Abs(b-f.val) < 0.025 {
			return f.str
		}
	}
	if math.Abs(b-math.Round(b)) < 0.03 {
		return fmt.Sprintf(":%d", int(math.Round(b)))
	}
	s := fmt.Sprintf(":%.2f", b)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == ":1" {
		return ""
	}
	return s
}

func InspectMidiFile(path string) MidiInspectResult {
	data, err := os.ReadFile(path)
	if err != nil {
		return MidiInspectResult{Error: "无法读取 MIDI 文件"}
	}
	pm, errMsg := parseMidiBytes(data)
	if errMsg != "" {
		return MidiInspectResult{Error: errMsg}
	}
	tracks, autoIdx, reason := pm.describeTracks()
	if len(tracks) == 0 {
		return MidiInspectResult{Error: "MIDI 中未找到可用音轨"}
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if base == "" {
		base = "导入的 MIDI 曲目"
	}
	return MidiInspectResult{
		OK:         true,
		Path:       path,
		Title:      base,
		Tracks:     tracks,
		AutoTrack:  autoIdx,
		AutoReason: reason,
	}
}

func ImportMidiBytes(data []byte, fallbackTitle string) MidiImportResult {
	return ImportMidiBytesTrack(data, fallbackTitle, -1)
}

func ImportMidiBytesTrack(data []byte, fallbackTitle string, trackIdx int) MidiImportResult {
	var res MidiImportResult
	pm, errMsg := parseMidiBytes(data)
	if errMsg != "" {
		res.Error = errMsg
		return res
	}
	tracks, autoTrack, autoReason := pm.describeTracks()
	if len(tracks) == 0 {
		res.Error = "MIDI 中未找到可演奏的旋律音符"
		return res
	}

	chosenTrack := autoTrack
	reason := autoReason
	if trackIdx >= 0 {
		found := false
		for _, tr := range tracks {
			if tr.Index == trackIdx && tr.NoteCount > 0 {
				found = true
				break
			}
		}
		if !found {
			res.Error = fmt.Sprintf("音轨 #%d 不存在或无旋律音符", trackIdx)
			return res
		}
		chosenTrack = trackIdx
		reason = "手动选择"
	}

	var notes []midiNote
	for _, n := range pm.allNotes {
		if n.track == chosenTrack && n.channel != 9 {
			notes = append(notes, n)
		}
	}
	if len(notes) == 0 {
		res.Error = "所选音轨没有可演奏的旋律音符"
		return res
	}

	sort.Slice(notes, func(i, j int) bool {
		if notes[i].startSec != notes[j].startSec {
			return notes[i].startSec < notes[j].startSec
		}
		return notes[i].pitch > notes[j].pitch
	})

	// If polyphonic, try splitting a clean monophonic channel first (Type 0 files)
	var mono []midiNote
	if !isMonophonicNotes(notes) {
		if chNotes, ok := pickMonophonicChannel(notes); ok {
			mono = chNotes
		}
	}
	if len(mono) == 0 {
		// Collapse chords to top melody voice
		const chordTolSec = 0.015
		for _, n := range notes {
			if len(mono) > 0 && n.startSec <= mono[len(mono)-1].startSec+chordTolSec {
				if n.pitch > mono[len(mono)-1].pitch {
					mono[len(mono)-1] = n
				}
				continue
			}
			mono = append(mono, n)
		}
	}

	if len(mono) > maxMidiNotes {
		res.TruncatedCount = len(mono) - maxMidiNotes
		mono = mono[:maxMidiNotes]
	}

	// Auto-enumerate cleanest tonic (minimum folds, sharps, left-mouse modifiers)
	bestTonic := findBestTonic(mono)
	tonicName := SemitoneToTonic(bestTonic)
	bestOctave := clampInt((bestTonic/12)-1, 3, 6)
	baseMIDI := (bestOctave+1)*12 + TonicToSemitone(tonicName)

	bpm := int(math.Round(pm.initialBPM()))
	spb := 60.0 / float64(bpm)

	// Emit Jianpu using exact tempo-integrated seconds (handles multi-tempo MIDI cleanly!)
	var sb strings.Builder
	fmt.Fprintf(&sb, "// %s · %d BPM\n", fallbackTitle, bpm)
	cursorSec := mono[0].startSec
	col := 0
	for i, n := range mono {
		if n.startSec > cursorSec {
			restSec := n.startSec - cursorSec
			if restSec >= 0.03 {
				restBeats := restSec / spb
				sb.WriteString("0")
				sb.WriteString(formatBeatsSuffix(restBeats))
				sb.WriteByte(' ')
				col++
				if col%12 == 0 {
					sb.WriteByte('\n')
				}
			}
		}

		nextStart := n.endSec
		if i+1 < len(mono) {
			nextStart = mono[i+1].startSec
		}
		stepEnd := n.endSec
		if nextStart > n.startSec && nextStart < stepEnd {
			stepEnd = nextStart
		}
		if stepEnd <= n.startSec+0.02 {
			stepEnd = n.startSec + 0.05
		}
		// Absorb tiny gaps (< 0.03s) into note length so phrasing stays smooth
		if i+1 < len(mono) && nextStart > stepEnd && (nextStart-stepEnd) < 0.03 {
			stepEnd = nextStart
		}

		noteBeats := (stepEnd - n.startSec) / spb
		sb.WriteString(midiSemitoneToToken(n.pitch - baseMIDI))
		sb.WriteString(formatBeatsSuffix(noteBeats))
		sb.WriteByte(' ')
		col++
		if col%12 == 0 {
			sb.WriteByte('\n')
		}
		cursorSec = stepEnd
	}

	song := Song{
		Title:     fallbackTitle,
		Tonic:     tonicName,
		Octave:    bestOctave,
		BPM:       bpm,
		Transpose: 0,
		HalfStep:  true,
		Score:     sb.String(),
	}
	if check := RenderSongPlan(song, 0, true); !check.OK {
		res.Error = "MIDI 转换后校验失败：" + check.Error
		return res
	}
	res.OK = true
	res.Song = song
	res.TrackIndex = chosenTrack
	res.TrackName = pm.trackNames[chosenTrack]
	res.TrackReason = reason
	return res
}

func ImportMidiFile(path string) MidiImportResult {
	return ImportMidiFileTrack(path, -1)
}

func ImportMidiFileTrack(path string, trackIdx int) MidiImportResult {
	data, err := os.ReadFile(path)
	if err != nil {
		return MidiImportResult{Error: "无法读取 MIDI 文件"}
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if base == "" {
		base = "导入的 MIDI 曲目"
	}
	title := base
	if trackIdx >= 0 {
		title = fmt.Sprintf("%s (轨 %d)", base, trackIdx)
	}
	res := ImportMidiBytesTrack(data, title, trackIdx)
	if res.OK {
		res.Song.SourcePath = path
	}
	return res
}
