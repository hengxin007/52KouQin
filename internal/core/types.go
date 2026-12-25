package core

// MouseMod represents Delta Force harmonica mouse modifier buttons.
type MouseMod uint8

const (
	MouseNone  MouseMod = 0
	MouseLeft  MouseMod = 1 << 0 // Octave down (-12)
	MouseMid   MouseMod = 1 << 1 // Sharp (+1)
	MouseRight MouseMod = 1 << 2 // Octave up (+12)
)

// DefaultScaleKeys maps degrees 1..7 and ^1 to Z X C V B N M ,
var DefaultScaleKeys = [8]byte{'Z', 'X', 'C', 'V', 'B', 'N', 'M', ','}

type Song struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Tonic      string `json:"tonic"`
	Octave     int    `json:"octave"`
	BPM        int    `json:"bpm"`
	Transpose  int    `json:"transpose"`
	HalfStep   bool   `json:"halfStep"`
	Score      string `json:"score"`
	SourcePath string `json:"sourcePath,omitempty"`
}

type PlanNote struct {
	Index       int
	StartSec    float64
	DurationSec float64
	HoldSec     float64
	Token       string
	MIDI        int
	KeyChar     byte
	MouseMask   MouseMod
}

type RenderResult struct {
	OK               bool
	Error            string
	Notes            []PlanNote
	TotalDurationSec float64
	LowCount         int
	SharpCount       int
	HighCount        int
}

type HeaderInfo struct {
	Title string
	BPM   int
}

type HotkeyConfig struct {
	PlayPause string `json:"playPause"`
	Resume    string `json:"resume"`
	Stop      string `json:"stop"`
	Enabled   bool   `json:"enabled"`
}

func DefaultHotkeyConfig() HotkeyConfig {
	return HotkeyConfig{
		PlayPause: "F1",
		Resume:    "F2",
		Stop:      "F10",
		Enabled:   true,
	}
}

type AppSettings struct {
	DarkTheme    bool         `json:"darkTheme"`
	AccentPreset string       `json:"accentPreset,omitempty"`
	UIScale      float64      `json:"uiScale,omitempty"`
	LastSongID   string       `json:"lastSongId,omitempty"`
	Speed        float64      `json:"speed"`
	Transpose    int          `json:"transpose"`
	HalfStep     bool         `json:"halfStep"`
	Loop         bool         `json:"loop"`
	CountdownSec int          `json:"countdownSec"`
	DryRun       bool         `json:"dryRun"`
	WindowFilter string       `json:"windowFilter"`
	Hotkeys      HotkeyConfig `json:"hotkeys"`
}

func DefaultAppSettings() AppSettings {
	return AppSettings{
		DarkTheme:    false,
		AccentPreset: "mono",
		UIScale:      1.0,
		Speed:        0.75,
		Transpose:    0,
		HalfStep:     true,
		Loop:         false,
		CountdownSec: 3,
		DryRun:       false,
		WindowFilter: "",
		Hotkeys:      DefaultHotkeyConfig(),
	}
}

type PlayState int

const (
	StateIdle PlayState = iota
	StateCountdown
	StatePlaying
	StatePaused
)

type PlaySnapshot struct {
	State         PlayState
	SongID        string
	CountdownLeft int
	ElapsedSec    float64
	TotalSec      float64
	HasBreakpoint bool
	BreakpointSec float64
	StatusMessage string
}

type DiagReport struct {
	ScanCodesOK        bool
	ScanCodeDetail     string
	SelfIntegrityRID   uint32
	SelfIntegrityLabel string
	IsAdmin            bool
	ForegroundTitle    string
}

type ImportOutcome struct {
	OK            bool
	Message       string
	ImportedCount int
	LastSongID    string
}

type MidiTrackInfo struct {
	Index       int
	Name        string
	NoteCount   int // Non-drum notes
	AllNotes    int
	PitchMin    int
	PitchMax    int
	Recommended bool
}

type MidiInspectResult struct {
	OK         bool
	Error      string
	Path       string
	Title      string
	Tracks     []MidiTrackInfo
	AutoTrack  int
	AutoReason string
}

type HotkeyAction int

const (
	HotkeyPlayPause HotkeyAction = iota
	HotkeyResume
	HotkeyStop
)

type HotkeyValidation struct {
	OK    bool
	Error string
}
