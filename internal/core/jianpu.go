package core

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func TonicToSemitone(tonic string) int {
	switch tonic {
	case "C":
		return 0
	case "C#", "Db":
		return 1
	case "D":
		return 2
	case "D#", "Eb":
		return 3
	case "E":
		return 4
	case "F":
		return 5
	case "F#", "Gb":
		return 6
	case "G":
		return 7
	case "G#", "Ab":
		return 8
	case "A":
		return 9
	case "A#", "Bb":
		return 10
	case "B":
		return 11
	default:
		return 0
	}
}

func SemitoneToTonic(semi int) string {
	names := [12]string{"C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"}
	m := semi % 12
	if m < 0 {
		m += 12
	}
	return names[m]
}

func MidiPitchName(pitch int) string {
	return fmt.Sprintf("%s%d", SemitoneToTonic(pitch), (pitch/12)-1)
}

func ExtractHeader(scoreText string) HeaderInfo {
	var info HeaderInfo
	lines := strings.Split(scoreText, "\n")
	for _, raw := range lines {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		if !strings.HasPrefix(t, "//") {
			break
		}
		body := strings.TrimSpace(t[2:])

		// Detect "<num> BPM"
		for i := 0; i < len(body); i++ {
			if body[i] >= '0' && body[i] <= '9' {
				j := i
				for j < len(body) && body[j] >= '0' && body[j] <= '9' {
					j++
				}
				k := j
				for k < len(body) && body[k] == ' ' {
					k++
				}
				if k+3 <= len(body) && strings.EqualFold(body[k:k+3], "BPM") {
					if val, err := strconv.Atoi(body[i:j]); err == nil && val >= 30 && val <= 260 {
						info.BPM = val
					}
				}
				i = j
			}
		}

		if info.Title == "" {
			cut := len(body)
			for _, sep := range []string{"·", " - ", "|", "—"} {
				if p := strings.Index(body, sep); p >= 0 && p < cut {
					cut = p
				}
			}
			cand := strings.TrimSpace(body[:cut])
			if cand != "" && !strings.Contains(strings.ToUpper(cand), "BPM") {
				info.Title = cand
			}
		}
	}
	return info
}

func parseBeats(s string) (float64, bool) {
	if s == "" {
		return 1.0, true
	}
	if slash := strings.IndexByte(s, '/'); slash >= 0 {
		if strings.IndexByte(s[slash+1:], '/') >= 0 {
			return 0, false
		}
		a, err1 := strconv.ParseFloat(s[:slash], 64)
		b, err2 := strconv.ParseFloat(s[slash+1:], 64)
		if err1 != nil || err2 != nil || math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) || a <= 0 || b <= 0 {
			return 0, false
		}
		v := a / b
		return v, v > 0 && v <= 32.0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 32.0 {
		return 0, false
	}
	return v, true
}

func diatonicIdx(semi int) int {
	switch semi {
	case 0:
		return 0
	case 2:
		return 1
	case 4:
		return 2
	case 5:
		return 3
	case 7:
		return 4
	case 9:
		return 5
	case 11:
		return 6
	case 12:
		return 7
	default:
		return -1
	}
}

func RenderSongPlan(song Song, extraTranspose int, allowHalfStep bool) RenderResult {
	return RenderSongPlanWithKeys(song, extraTranspose, allowHalfStep, DefaultScaleKeys)
}

func RenderSongPlanWithKeys(song Song, extraTranspose int, allowHalfStep bool, scaleKeys [8]byte) RenderResult {
	var res RenderResult
	degreeSemi := [8]int{0, 0, 2, 4, 5, 7, 9, 11}

	bpm := clampInt(song.BPM, 30, 260)
	spb := 60.0 / float64(bpm)
	totalTranspose := song.Transpose + extraTranspose
	baseMIDI := (song.Octave+1)*12 + TonicToSemitone(song.Tonic)

	lines := strings.Split(song.Score, "\n")
	cursorSec := 0.0
	noteIdx := 0

	for idxLine, rawLine := range lines {
		lineNo := idxLine + 1
		line := rawLine
		if cmt := strings.Index(line, "//"); cmt >= 0 {
			line = line[:cmt]
		}
		line = strings.ReplaceAll(line, "|", " ")
		tokens := strings.Fields(line)

		for _, tok := range tokens {
			pitchPart := tok
			durPart := ""
			if colon := strings.IndexByte(tok, ':'); colon >= 0 {
				if strings.IndexByte(tok[colon+1:], ':') >= 0 {
					res.Error = fmt.Sprintf("第 %d 行：记号 %q 包含多余冒号", lineNo, tok)
					return res
				}
				pitchPart = tok[:colon]
				durPart = tok[colon+1:]
			}

			beats, ok := parseBeats(durPart)
			if !ok {
				res.Error = fmt.Sprintf("第 %d 行：非法时值 \":%s\"", lineNo, durPart)
				return res
			}
			durSec := beats * spb

			if pitchPart == "0" {
				cursorSec += durSec
				continue
			}
			if len(pitchPart) > 0 && pitchPart[len(pitchPart)-1] == '0' {
				res.Error = fmt.Sprintf("第 %d 行：休止符 0 不支持变调（%q）", lineNo, tok)
				return res
			}
			if len(pitchPart) == 0 || pitchPart[len(pitchPart)-1] < '1' || pitchPart[len(pitchPart)-1] > '7' {
				res.Error = fmt.Sprintf("第 %d 行：无法识别的简谱记号 %q", lineNo, tok)
				return res
			}

			degree := int(pitchPart[len(pitchPart)-1] - '0')
			ups, downs, acc := 0, 0, 0
			for i := 0; i+1 < len(pitchPart); i++ {
				switch pitchPart[i] {
				case '^':
					ups++
				case '_':
					downs++
				case '#':
					acc++
				case 'b':
					acc--
				default:
					res.Error = fmt.Sprintf("第 %d 行：非法修饰符 %q", lineNo, tok)
					return res
				}
			}
			if ups > 0 && downs > 0 {
				res.Error = fmt.Sprintf("第 %d 行：不能混用升八度 ^ 与降八度 _（%q）", lineNo, tok)
				return res
			}
			if ups > 1 || downs > 1 {
				res.Error = fmt.Sprintf("第 %d 行：八度偏移超过 ±1 档（%q）", lineNo, tok)
				return res
			}
			if acc > 1 || acc < -1 {
				res.Error = fmt.Sprintf("第 %d 行：暂不支持重升/重降（%q）", lineNo, tok)
				return res
			}

			relSemi := (ups-downs)*12 + degreeSemi[degree] + acc + totalTranspose
			midi := baseMIDI + relSemi
			if midi < 0 || midi > 127 {
				res.Error = fmt.Sprintf("第 %d 行：音高越界（%q）", lineNo, tok)
				return res
			}

			mouseMask := MouseNone
			s := relSemi
			if s < 0 {
				if s < -12 {
					res.Error = fmt.Sprintf("第 %d 行：音符 %q 低于口琴音域", lineNo, tok)
					return res
				}
				mouseMask |= MouseLeft
				s += 12
			} else if s > 12 {
				if s > 24 {
					res.Error = fmt.Sprintf("第 %d 行：音符 %q 高于口琴音域", lineNo, tok)
					return res
				}
				mouseMask |= MouseRight
				s -= 12
			}

			idx := diatonicIdx(s)
			if idx < 0 {
				if !allowHalfStep {
					res.Error = fmt.Sprintf("第 %d 行：音符 %q 需要升半音，请勾选「允许半音」", lineNo, tok)
					return res
				}
				idx = diatonicIdx(s - 1)
				if idx < 0 {
					res.Error = fmt.Sprintf("第 %d 行：音符 %q 无法映射到口琴键位", lineNo, tok)
					return res
				}
				mouseMask |= MouseMid
			}

			if mouseMask&MouseLeft != 0 {
				res.LowCount++
			}
			if mouseMask&MouseMid != 0 {
				res.SharpCount++
			}
			if mouseMask&MouseRight != 0 {
				res.HighCount++
			}

			holdSec := math.Min(0.84*durSec, math.Max(0.035, durSec-0.02))
			res.Notes = append(res.Notes, PlanNote{
				Index:       noteIdx,
				StartSec:    cursorSec,
				DurationSec: durSec,
				HoldSec:     holdSec,
				Token:       tok,
				MIDI:        midi,
				KeyChar:     scaleKeys[idx],
				MouseMask:   mouseMask,
			})
			noteIdx++
			cursorSec += durSec
		}
	}

	if len(res.Notes) == 0 {
		res.Error = "简谱中没有可演奏的音符"
		return res
	}

	res.OK = true
	res.TotalDurationSec = cursorSec
	return res
}

// RecommendTranspose searches [-6, +6] semitones for the transpose with the fewest
// mouse modifiers (penalizing sharps and left-mouse octave down, preferring 0 on ties).
func RecommendTranspose(song Song, allowHalfStep bool) (bestTr int, bestPlan RenderResult, ok bool) {
	bestCost := math.MaxInt
	for tr := -6; tr <= 6; tr++ {
		p := RenderSongPlan(song, tr, allowHalfStep)
		if !p.OK {
			continue
		}
		// Weight sharps highest, left-mouse slightly higher than right-mouse, slight tie-break toward 0
		cost := p.SharpCount*12 + p.LowCount*5 + p.HighCount*3
		better := !ok || cost < bestCost || (cost == bestCost && absInt(tr) < absInt(bestTr))
		if better {
			ok = true
			bestCost = cost
			bestTr = tr
			bestPlan = p
		}
	}
	return bestTr, bestPlan, ok
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func FormatDurationMMSS(sec float64) string {
	s := int(math.Round(sec))
	if s < 0 {
		s = 0
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
