package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

var idSeq atomic.Int64

type LibraryStore struct {
	DataDir  string
	Settings AppSettings
	Songs    []Song
}

func NewLibraryStore(dataDir string) *LibraryStore {
	if dataDir == "" {
		dataDir = DefaultDataDir()
	}
	_ = os.MkdirAll(dataDir, 0o755)
	_ = os.MkdirAll(filepath.Join(dataDir, "songs"), 0o755)
	return &LibraryStore{
		DataDir:  dataDir,
		Settings: DefaultAppSettings(),
	}
}

func (l *LibraryStore) SongsDir() string {
	return filepath.Join(l.DataDir, "songs")
}

func (l *LibraryStore) nextID(prefix string) string {
	seq := idSeq.Add(1)
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), seq)
}

func DefaultBuiltInSongs() []Song {
	return []Song{
		{
			ID: "s1", Title: "（三角洲口琴适配）小星星", Tonic: "C", Octave: 5, BPM: 110, HalfStep: true,
			Score: "// 小星星 · 110 BPM\n" +
				"1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2\n" +
				"5 5 4 4 | 3 3 2:2 | 5 5 4 4 | 3 3 2:2\n" +
				"1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2",
		},
		{
			ID: "s2", Title: "（三角洲适配）欢乐颂 - 贝多芬", Tonic: "C", Octave: 5, BPM: 116, HalfStep: true,
			Score: "// 欢乐颂 · 116 BPM\n" +
				"3 3 4 5 | 5 4 3 2 | 1 1 2 3 | 3:1.5 2:0.5 2:2\n" +
				"3 3 4 5 | 5 4 3 2 | 1 1 2 3 | 2:1.5 1:0.5 1:2\n" +
				"2 2 3 1 | 2 3:0.5 4:0.5 3 1 | 2 3:0.5 4:0.5 3 2 | 1 2 _5:2",
		},
		{
			ID: "s3", Title: "两只老虎（轻松入门）", Tonic: "C", Octave: 5, BPM: 120, HalfStep: true,
			Score: "// 两只老虎 · 120 BPM\n" +
				"1 2 3 1 | 1 2 3 1 | 3 4 5:2 | 3 4 5:2\n" +
				"5:0.5 6:0.5 5:0.5 4:0.5 3 1 | 5:0.5 6:0.5 5:0.5 4:0.5 3 1\n" +
				"2 _5 1:2 | 2 _5 1:2",
		},
		{
			ID: "s4", Title: "音阶与变调自检（含低八度 / 半音 / 高八度）", Tonic: "C", Octave: 5, BPM: 96, HalfStep: true,
			Score: "// 全音域自检：低八度(左键) -> 中音 -> 升半音(中键) -> 高八度(右键)\n" +
				"_5 _6 _7 1 | 2 3 4 #4 | 5 6 7 ^1 | ^2 ^3 ^2 ^1:2",
		},
		{
			ID: "s5", Title: "绿袖子（三角洲口琴独奏版）", Tonic: "C", Octave: 5, BPM: 92, HalfStep: true,
			Score: "// Greensleeves · 92 BPM\n" +
				"6 | ^1:2 ^2 | ^3:1.5 ^4:0.5 ^3 | ^2:2 7 | 5:1.5 6:0.5 7\n" +
				"^1:2 6 | 6:1.5 #5:0.5 6 | 7:2 #5 | 3:2 6\n" +
				"^1:2 ^2 | ^3:1.5 ^4:0.5 ^3 | ^2:2 7 | 5:1.5 6:0.5 7\n" +
				"^1:1.5 7:0.5 6 | #5:1.5 #4:0.5 #5 | 6:3 0",
		},
		{
			ID: "s6", Title: "起风了（高潮旋律片段）", Tonic: "C", Octave: 5, BPM: 118, HalfStep: true,
			Score: "// 起风了 · 118 BPM\n" +
				"2 3 5 6 ^1:2 | ^2 ^1 6 5 6:2 | 5 3 2 3 5:2 | 3 2 1 _6 1:2\n" +
				"2 3 5 6 ^1:2 | ^2 ^3 ^2 ^1 6:2 | 5 6 ^1 ^2 ^1:3 | 0",
		},
		{
			ID: "s7", Title: "菊次郎的夏天（轻松片段 · 三角洲口琴版）", Tonic: "C", Octave: 5, BPM: 124, HalfStep: true,
			Score: "// Summer 片段 · 124 BPM\n" +
				"3 5 6 5 | ^1 6 5 3 | 2 3 5 3 | 2:2 0\n" +
				"3 5 6 5 | ^1 ^2 ^1 6 | 5 6 5 3 | 1:2 0",
		},
	}
}

func (l *LibraryStore) LoadAll() string {
	var warn strings.Builder

	// 1. Settings
	setPath := filepath.Join(l.DataDir, "settings.json")
	if raw, err := os.ReadFile(setPath); err == nil {
		cfg := DefaultAppSettings()
		if err := json.Unmarshal([]byte(DecodeTextAuto(raw)), &cfg); err != nil {
			moved := QuarantineCorruptFile(setPath)
			fmt.Fprintf(&warn, "settings.json 损坏，已隔离备份为 %s 并恢复默认设置。", moved)
			l.Settings = DefaultAppSettings()
			_ = l.SaveSettings()
		} else {
			cfg.Speed = clampFloat(cfg.Speed, 0.50, 2.00)
			if cfg.UIScale <= 0 {
				cfg.UIScale = 1.0
			} else {
				cfg.UIScale = clampFloat(cfg.UIScale, 0.90, 1.25)
			}
			cfg.Transpose = clampInt(cfg.Transpose, -12, 12)
			cfg.CountdownSec = clampInt(cfg.CountdownSec, 0, 10)
			if cfg.Hotkeys.PlayPause == "" && cfg.Hotkeys.Resume == "" && cfg.Hotkeys.Stop == "" {
				cfg.Hotkeys = DefaultHotkeyConfig()
			} else if v := ValidateHotkeyConfig(cfg.Hotkeys); !v.OK {
				cfg.Hotkeys = DefaultHotkeyConfig()
				warn.WriteString("设置中的热键配置无效，已恢复默认 F1/F2/F10。")
			}
			l.Settings = cfg
		}
	} else {
		l.Settings = DefaultAppSettings()
		_ = l.SaveSettings()
	}

	// 2. Library
	l.Songs = nil
	libPath := filepath.Join(l.DataDir, "library.json")
	if raw, err := os.ReadFile(libPath); err == nil {
		var disk struct {
			Version int    `json:"version"`
			Songs   []Song `json:"songs"`
		}
		if err := json.Unmarshal([]byte(DecodeTextAuto(raw)), &disk); err != nil {
			moved := QuarantineCorruptFile(libPath)
			fmt.Fprintf(&warn, "library.json 损坏，已隔离为 %s 并载入内置示例。", moved)
			l.Songs = DefaultBuiltInSongs()
			_ = l.SaveLibrary()
		} else {
			for _, s := range disk.Songs {
				if strings.TrimSpace(s.Score) == "" {
					continue
				}
				if s.ID == "" {
					s.ID = l.nextID("s")
				}
				if s.Title == "" {
					s.Title = "未命名曲目"
				}
				if s.Tonic == "" {
					s.Tonic = "C"
				}
				if s.Octave == 0 {
					s.Octave = 5
				}
				s.Octave = clampInt(s.Octave, 3, 6)
				if s.BPM == 0 {
					s.BPM = 110
				}
				s.BPM = clampInt(s.BPM, 30, 260)
				s.Transpose = clampInt(s.Transpose, -12, 12)
				l.Songs = append(l.Songs, s)
			}
		}
	} else {
		l.Songs = DefaultBuiltInSongs()
		_ = l.SaveLibrary()
	}

	if len(l.Songs) == 0 {
		l.Songs = DefaultBuiltInSongs()
		_ = l.SaveLibrary()
	}

	// 3. Auto-scan data\songs\
	l.ScanSongsFolder()

	return warn.String()
}

func (l *LibraryStore) SaveSettings() error {
	b, err := json.MarshalIndent(l.Settings, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(filepath.Join(l.DataDir, "settings.json"), b)
}

func (l *LibraryStore) SaveLibrary() error {
	disk := struct {
		Version int    `json:"version"`
		Songs   []Song `json:"songs"`
	}{
		Version: 1,
		Songs:   l.Songs,
	}
	b, err := json.MarshalIndent(disk, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(filepath.Join(l.DataDir, "library.json"), b)
}

func (l *LibraryStore) RenameSong(id, newTitle string) bool {
	title := strings.TrimSpace(newTitle)
	if title == "" {
		return false
	}
	for i := range l.Songs {
		if l.Songs[i].ID == id {
			l.Songs[i].Title = title
			_ = l.SaveLibrary()
			return true
		}
	}
	return false
}

func (l *LibraryStore) DeleteSong(id string) bool {
	for i := range l.Songs {
		if l.Songs[i].ID == id {
			l.Songs = append(l.Songs[:i], l.Songs[i+1:]...)
			_ = l.SaveLibrary()
			return true
		}
	}
	return false
}

func songFromMap(obj map[string]any, keyTitle string) (Song, bool) {
	rawScore, _ := obj["score"].(string)
	if strings.TrimSpace(rawScore) == "" {
		return Song{}, false
	}
	hdr := ExtractHeader(rawScore)
	title, _ := obj["title"].(string)
	if strings.TrimSpace(title) == "" {
		if strings.TrimSpace(keyTitle) != "" {
			title = keyTitle
		} else if hdr.Title != "" {
			title = hdr.Title
		} else {
			title = "导入曲目"
		}
	}
	tonic, _ := obj["tonic"].(string)
	if tonic == "" {
		tonic = "C"
	}
	octave := 5
	if v, ok := obj["octave"].(float64); ok {
		octave = clampInt(int(v), 3, 6)
	}
	bpm := 110
	if hdr.BPM > 0 {
		bpm = hdr.BPM
	}
	if v, ok := obj["bpm"].(float64); ok {
		bpm = clampInt(int(v), 30, 260)
	}
	transpose := 0
	if v, ok := obj["transpose"].(float64); ok {
		transpose = clampInt(int(v), -12, 12)
	}
	halfStep := true
	if v, ok := obj["half_step"].(bool); ok {
		halfStep = v
	} else if v, ok := obj["halfStep"].(bool); ok {
		halfStep = v
	}
	return Song{
		Title:     title,
		Tonic:     tonic,
		Octave:    octave,
		BPM:       bpm,
		Transpose: transpose,
		HalfStep:  halfStep,
		Score:     rawScore,
	}, true
}

func (l *LibraryStore) ImportTextOrJSON(raw []byte, defaultTitle string) ImportOutcome {
	text := strings.TrimSpace(DecodeTextAuto(raw))
	if text == "" {
		return ImportOutcome{Message: "内容为空，请粘贴简谱或选择文件"}
	}

	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		var parsed any
		if err := json.Unmarshal([]byte(text), &parsed); err != nil {
			return ImportOutcome{Message: "JSON 解析失败：" + err.Error()}
		}

		container := parsed
		if m, ok := parsed.(map[string]any); ok {
			if pl, ok := m["payload"].(map[string]any); ok && pl["songs"] != nil {
				container = pl["songs"]
			} else if m["songs"] != nil {
				container = m["songs"]
			}
		}

		var candidates []Song
		switch v := container.(type) {
		case []any:
			for _, it := range v {
				if m, ok := it.(map[string]any); ok {
					if s, ok := songFromMap(m, ""); ok {
						candidates = append(candidates, s)
					}
				}
			}
		case map[string]any:
			if _, hasScore := v["score"]; hasScore {
				if s, ok := songFromMap(v, defaultTitle); ok {
					candidates = append(candidates, s)
				}
			} else {
				for k, sub := range v {
					if m, ok := sub.(map[string]any); ok {
						if s, ok := songFromMap(m, k); ok {
							candidates = append(candidates, s)
						}
					}
				}
			}
		}

		if len(candidates) == 0 {
			return ImportOutcome{Message: "JSON 中未找到包含 score 的有效曲谱"}
		}

		added := 0
		lastID := ""
		for _, s := range candidates {
			if check := RenderSongPlan(s, 0, true); !check.OK {
				continue
			}
			s.ID = l.nextID("imp")
			lastID = s.ID
			l.Songs = append([]Song{s}, l.Songs...)
			added++
		}
		if added == 0 {
			return ImportOutcome{Message: "JSON 中的曲谱均未通过简谱校验"}
		}
		_ = l.SaveLibrary()
		return ImportOutcome{
			OK:            true,
			ImportedCount: added,
			LastSongID:    lastID,
			Message:       fmt.Sprintf("成功导入 %d 首曲目", added),
		}
	}

	// Plain Jianpu text
	hdr := ExtractHeader(text)
	title := hdr.Title
	if title == "" {
		if defaultTitle != "" {
			title = defaultTitle
		} else {
			title = fmt.Sprintf("导入简谱 %d", len(l.Songs)+1)
		}
	}
	bpm := 100
	if hdr.BPM > 0 {
		bpm = hdr.BPM
	}
	s := Song{
		ID:       l.nextID("imp"),
		Title:    title,
		Tonic:    "C",
		Octave:   5,
		BPM:      bpm,
		HalfStep: true,
		Score:    text,
	}
	if check := RenderSongPlan(s, 0, true); !check.OK {
		return ImportOutcome{Message: "简谱校验失败：" + check.Error}
	}
	l.Songs = append([]Song{s}, l.Songs...)
	_ = l.SaveLibrary()
	return ImportOutcome{
		OK:            true,
		ImportedCount: 1,
		LastSongID:    s.ID,
		Message:       fmt.Sprintf("成功导入「%s」", s.Title),
	}
}

func (l *LibraryStore) ImportMidiTrack(filePath string, trackIdx int) ImportOutcome {
	mr := ImportMidiFileTrack(filePath, trackIdx)
	if !mr.OK {
		return ImportOutcome{Message: mr.Error}
	}
	mr.Song.ID = l.nextID("mid")
	l.Songs = append([]Song{mr.Song}, l.Songs...)
	_ = l.SaveLibrary()

	msg := fmt.Sprintf("成功导入 MIDI「%s」（%s%d 调）", mr.Song.Title, mr.Song.Tonic, mr.Song.Octave)
	if mr.TruncatedCount > 0 {
		msg = fmt.Sprintf("%s，超长已截断后 %d 个音符", msg, mr.TruncatedCount)
	}
	return ImportOutcome{
		OK:            true,
		ImportedCount: 1,
		LastSongID:    mr.Song.ID,
		Message:       msg,
	}
}

func (l *LibraryStore) ImportFile(filePath string) ImportOutcome {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".mid" || ext == ".midi" {
		return l.ImportMidiTrack(filePath, -1)
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return ImportOutcome{Message: "无法读取文件"}
	}
	base := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	out := l.ImportTextOrJSON(raw, base)
	if out.OK && len(l.Songs) > 0 && l.Songs[0].SourcePath == "" {
		l.Songs[0].SourcePath = filePath
		_ = l.SaveLibrary()
	}
	return out
}

func (l *LibraryStore) ScanSongsFolder() int {
	dir := l.SongsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	known := make(map[string]bool, len(l.Songs))
	for _, s := range l.Songs {
		if s.SourcePath != "" {
			known[strings.ToLower(s.SourcePath)] = true
		}
	}

	added := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		full := filepath.Join(dir, entry.Name())
		if known[strings.ToLower(full)] {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".mid" && ext != ".midi" && ext != ".txt" && ext != ".json" {
			continue
		}
		r := l.ImportFile(full)
		if r.OK {
			known[strings.ToLower(full)] = true
			added += r.ImportedCount
		}
	}
	return added
}
