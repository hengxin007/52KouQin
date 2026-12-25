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

type MidiImportResult struct {
	OK    bool
	Error string
	Song  Song
}

type midiNote struct {
	startTick uint64
	endTick   uint64
	pitch     int
	channel   int
	track     int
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

func formatBeatsSuffix(beats float64) string {
	q := math.Max(0.25, math.Round(beats*4.0)/4.0)
	if q > 8.0 {
		q = 8.0
	}
	if math.Abs(q-1.0) < 0.01 {
		return ""
	}
	if math.Abs(q-0.5) < 0.01 {
		return ":1/2"
	}
	if math.Abs(q-0.25) < 0.01 {
		return ":1/4"
	}
	if math.Abs(q-0.75) < 0.01 {
		return ":3/4"
	}
	if math.Abs(q-math.Round(q)) < 0.01 {
		return fmt.Sprintf(":%d", int(math.Round(q)))
	}
	s := fmt.Sprintf(":%.2f", q)
	s = strings.TrimRight(s, "0")
	return s
}

func ImportMidiBytes(data []byte, fallbackTitle string) MidiImportResult {
	var res MidiImportResult
	if len(data) < 14 || !bytes.Equal(data[:4], []byte("MThd")) {
		res.Error = "不是有效的 Standard MIDI (.mid) 文件"
		return res
	}

	r := byteReader{p: data, pos: 4}
	hdrLen := int(r.u32())
	if hdrLen < 6 || !r.has(hdrLen) {
		res.Error = "MIDI 文件头损坏"
		return res
	}
	_ = r.u16() // format
	numTracks := int(r.u16())
	division := r.u16()
	if hdrLen > 6 {
		r.pos += hdrLen - 6
	}
	if (division&0x8000) != 0 || division == 0 {
		res.Error = "暂不支持 SMPTE 时间码格式的 MIDI 文件"
		return res
	}
	ticksPerBeat := float64(division)
	detectedBPM := 110.0
	tempoFound := false

	var allNotes []midiNote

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
				if metaType == 0x51 && mlen == 3 && r.has(3) && !tempoFound {
					usPerBeat := (uint32(r.p[r.pos]) << 16) | (uint32(r.p[r.pos+1]) << 8) | uint32(r.p[r.pos+2])
					if usPerBeat > 0 {
						detectedBPM = clampFloat(60000000.0/float64(usPerBeat), 40.0, 220.0)
						tempoFound = true
					}
				}
				r.pos = min(trkEnd, r.pos+mlen)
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
						if ch != 9 { // Skip GM drum channel
							active[key] = tick
						}
					} else {
						if start, ok := active[key]; ok {
							if tick > start {
								allNotes = append(allNotes, midiNote{
									startTick: start,
									endTick:   tick,
									pitch:     pitch,
									channel:   ch,
									track:     t,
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
		r.pos = trkEnd
	}

	if len(allNotes) == 0 {
		res.Error = "MIDI 中未找到可演奏的旋律音符"
		return res
	}

	byTrack := make(map[int][]midiNote)
	var trackIDs []int
	for _, n := range allNotes {
		if _, ok := byTrack[n.track]; !ok {
			trackIDs = append(trackIDs, n.track)
		}
		byTrack[n.track] = append(byTrack[n.track], n)
	}
	sort.Ints(trackIDs)

	bestTrack := trackIDs[0]
	bestScore := -1e9
	for _, tid := range trackIDs {
		ns := byTrack[tid]
		if len(ns) < 4 && len(byTrack) > 1 {
			continue
		}
		sumPitch := 0.0
		for _, n := range ns {
			sumPitch += float64(n.pitch)
		}
		avgPitch := sumPitch / float64(len(ns))
		score := avgPitch*1.6 + math.Min(float64(len(ns)), 400.0)*0.25
		if score > bestScore {
			bestScore = score
			bestTrack = tid
		}
	}

	notes := append([]midiNote(nil), byTrack[bestTrack]...)
	sort.Slice(notes, func(i, j int) bool {
		if notes[i].startTick != notes[j].startTick {
			return notes[i].startTick < notes[j].startTick
		}
		return notes[i].pitch > notes[j].pitch
	})

	var mono []midiNote
	chordTol := uint64(ticksPerBeat * 0.08)
	for _, n := range notes {
		if len(mono) > 0 && n.startTick <= mono[len(mono)-1].startTick+chordTol {
			if n.pitch > mono[len(mono)-1].pitch {
				mono[len(mono)-1] = n
			}
			continue
		}
		mono = append(mono, n)
	}
	if len(mono) > 1600 {
		mono = mono[:1600]
	}

	pitches := make([]int, len(mono))
	for i, n := range mono {
		pitches[i] = n.pitch
	}
	sort.Ints(pitches)
	medianPitch := pitches[len(pitches)/2]
	bestOctave := clampInt((medianPitch/12)-1, 3, 6)
	baseMIDI := (bestOctave + 1) * 12

	var sb strings.Builder
	fmt.Fprintf(&sb, "// %s · %d BPM\n", fallbackTitle, int(math.Round(detectedBPM)))
	cursor := mono[0].startTick
	col := 0
	for i, n := range mono {
		if n.startTick > cursor {
			restBeats := float64(n.startTick-cursor) / ticksPerBeat
			if restBeats >= 0.25 {
				sb.WriteString("0")
				sb.WriteString(formatBeatsSuffix(restBeats))
				sb.WriteByte(' ')
				col++
				if col%12 == 0 {
					sb.WriteByte('\n')
				}
			}
		}
		nextStart := n.endTick
		if i+1 < len(mono) {
			nextStart = mono[i+1].startTick
		}
		stepEnd := n.endTick
		if nextStart > n.startTick && nextStart < stepEnd {
			stepEnd = nextStart
		}
		if stepEnd <= n.startTick {
			stepEnd = n.startTick + 1
		}
		noteBeats := float64(stepEnd-n.startTick) / ticksPerBeat
		if i+1 < len(mono) && nextStart > stepEnd {
			gapBeats := float64(nextStart-stepEnd) / ticksPerBeat
			if gapBeats < 0.25 {
				noteBeats = float64(nextStart-n.startTick) / ticksPerBeat
				stepEnd = nextStart
			}
		}
		sb.WriteString(midiSemitoneToToken(n.pitch - baseMIDI))
		sb.WriteString(formatBeatsSuffix(noteBeats))
		sb.WriteByte(' ')
		col++
		if col%12 == 0 {
			sb.WriteByte('\n')
		}
		cursor = stepEnd
	}

	song := Song{
		Title:     fallbackTitle,
		Tonic:     "C",
		Octave:    bestOctave,
		BPM:       int(math.Round(detectedBPM)),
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
	return res
}

func ImportMidiFile(path string) MidiImportResult {
	data, err := os.ReadFile(path)
	if err != nil {
		return MidiImportResult{Error: "无法读取 MIDI 文件"}
	}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if base == "" {
		base = "导入的 MIDI 曲目"
	}
	res := ImportMidiBytes(data, base)
	if res.OK {
		res.Song.SourcePath = path
	}
	return res
}
