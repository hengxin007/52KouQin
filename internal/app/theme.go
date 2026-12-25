package app

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Kano Desktop UI Design System — Multi-DPI 1K / 2K / 4K Crispness Policy.
// Calibrated for Direct3D 11 GPU grayscale anti-aliasing: deepened neutral Zinc ink,
// >= 12.5 DIP floor at 100% scale, Medium (500) weight for primary items, and user uiScale.
const (
	fontDisplaySerif = "Noto Serif SC"
	fontUISans       = "Noto Sans SC"
	fontMono         = "Cascadia Mono"

	kanoTitleBarH  = 44
	kanoRailW      = 58
	kanoControlXS  = 32
	kanoControlSM  = 34
	kanoTableRowH  = 45
	kanoPlayerBarH = 74
)

// TypeScale holds calibrated DIP font sizes for a user uiScale (0.9 / 1.0 / 1.1 / 1.25).
type TypeScale struct {
	Hero    float32 // 29 at 100%
	Title   float32 // 18 at 100%
	Body    float32 // 14.5 at 100%
	Control float32 // 13.5 at 100%
	Caption float32 // 12.5 at 100%
}

// ResolveTypeScale returns crisp DIP typography calibrated for 1K / 2K / 4K GPU rendering.
func ResolveTypeScale(uiScale float64) TypeScale {
	if uiScale <= 0 {
		uiScale = 1.0
	}
	clampMin := func(v, floor float64) float32 {
		if v < floor {
			return float32(floor)
		}
		return float32(math.Round(v*2) / 2)
	}
	return TypeScale{
		Hero:    float32(math.Round(29.0 * uiScale)),
		Title:   float32(math.Round(18.0 * uiScale)),
		Body:    clampMin(14.5*uiScale, 13.5),
		Control: clampMin(13.5*uiScale, 13.0),
		Caption: clampMin(12.5*uiScale, 12.0),
	}
}

type scaleOption struct {
	Value float64
	Label string
}

var uiScaleOptions = []scaleOption{
	{Value: 0.90, Label: "90%"},
	{Value: 1.00, Label: "100%"},
	{Value: 1.10, Label: "110%"},
	{Value: 1.25, Label: "125%"},
}

// Expo-out motion curves matching Kano's animation choreography.
var (
	easeExpoOut = ui.CubicBezier(0.16, 1, 0.3, 1)
	easeMicro   = ui.CubicBezier(0.2, 0, 0, 1)

	animMicro = ui.Animate(&ui.Transition{
		Colors:    true,
		Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: easeMicro},
	})
	animCard = ui.Animate(&ui.Transition{
		Colors:    true,
		Pose:      true,
		Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: easeExpoOut},
	})
	animViewEnter = s.Of(
		s.Enter(s.Opacity(0), s.Y(4)),
		ui.Animate(&ui.Transition{
			Opacity:   true,
			Pose:      true,
			Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: easeExpoOut},
		}),
	)
	animDialogEnter = s.Of(
		s.Enter(s.Opacity(0), s.Scale(0.985)),
		ui.Animate(&ui.Transition{
			Opacity:   true,
			Pose:      true,
			Animation: ui.Animation{Duration: 190 * time.Millisecond, Ease: easeExpoOut},
		}),
	)
)

// Layered neutral Zinc adaptive color tokens with deepened text contrast for GPU clarity.
var (
	colShell        = s.LightDark(s.Hex("#f3f3f5"), s.Hex("#131315"))
	colWorkspace    = s.LightDark(s.Hex("#ffffff"), s.Hex("#212124"))
	colSubtle       = s.LightDark(s.Hex("#f7f7f8"), s.Hex("#2c2c30"))
	colInset        = s.LightDark(s.Hex("#eeeef1"), s.Hex("#323237"))
	colHover        = s.LightDark(s.Hex("#f1f1f3"), s.Hex("#2a2a2e"))
	colSelected     = s.LightDark(s.Hex("#f4f4f6"), s.Hex("#2c2c31"))
	colPressed      = s.LightDark(s.Hex("#e6e6ea"), s.Hex("#38383f"))
	colBorder       = s.LightDark(s.Hex("#e4e4e7"), s.Hex("#35353a"))
	colBorderLight  = s.LightDark(s.Hex("#ececef"), s.Hex("#2c2c31"))
	colBorderCtrl   = s.LightDark(s.Hex("#d7d7dc"), s.Hex("#45454c"))
	colBorderHover  = s.LightDark(s.Hex("#a3a3ad"), s.Hex("#6e6e78"))
	colTextBase     = s.LightDark(s.Hex("#18181b"), s.Hex("#f0f0f2"))
	colTextSec      = s.LightDark(s.Hex("#52525b"), s.Hex("#b4b4bd"))
	colTextMuted    = s.LightDark(s.Hex("#63636e"), s.Hex("#9898a2"))
	colTextDesc     = s.LightDark(s.Hex("#63636e"), s.Hex("#9898a2"))
	colDotSuccess   = s.LightDark(s.Hex("#299f51"), s.Hex("#35c264"))
	colDotWarning   = s.LightDark(s.Hex("#b37824"), s.Hex("#db932e"))
	colDotDanger    = s.LightDark(s.Hex("#d64343"), s.Hex("#f7796d"))
	colDotRunning   = s.LightDark(s.Hex("#268ae0"), s.Hex("#5caaf6"))
	colDangerHover  = s.Hex("#e81123")
	colWhite        = s.Hex("#ffffff")
	colMidiTileBg   = s.LightDark(s.Hex("#ffffff"), s.Hex("#f4f4f6"))
	colGitHubTileBg = s.LightDark(s.Hex("#18181b"), s.Hex("#0e0e11"))
	colTagLowBg     = s.LightDark(s.Hex("#eef2ff"), s.Hex("#282c3a"))
	colTagLowFg     = s.LightDark(s.Hex("#364fc7"), s.Hex("#9cb0ff"))
	colTagSharpBg   = s.LightDark(s.Hex("#fdf4e3"), s.Hex("#362e20"))
	colTagSharpFg   = s.LightDark(s.Hex("#9a5b13"), s.Hex("#f0bd65"))
	colTagHighBg    = s.LightDark(s.Hex("#ebf7ef"), s.Hex("#1e3126"))
	colTagHighFg    = s.LightDark(s.Hex("#166534"), s.Hex("#74db9e"))
)

type accentOption struct {
	ID         string
	Name       string
	LightBase  s.Color
	LightHover s.Color
	LightFg    s.Color
	DarkBase   s.Color
	DarkHover  s.Color
	DarkFg     s.Color
	Swatch     s.Color
}

var accentOptions = []accentOption{
	{
		ID: "mono", Name: "极简黑白",
		LightBase: s.Hex("#242426"), LightHover: s.Hex("#3b3b3f"), LightFg: s.Hex("#ffffff"),
		DarkBase: s.Hex("#ececee"), DarkHover: s.Hex("#d5d5da"), DarkFg: s.Hex("#202022"),
		Swatch: s.Hex("#242426"),
	},
	{
		ID: "indigo", Name: "靛蓝",
		LightBase: s.Hex("#5865f2"), LightHover: s.Hex("#4752c4"), LightFg: s.Hex("#ffffff"),
		DarkBase: s.Hex("#8c96ff"), DarkHover: s.Hex("#a0a8ff"), DarkFg: s.Hex("#16161a"),
		Swatch: s.Hex("#5865f2"),
	},
	{
		ID: "emerald", Name: "翠绿",
		LightBase: s.Hex("#18794e"), LightHover: s.Hex("#146641"), LightFg: s.Hex("#ffffff"),
		DarkBase: s.Hex("#4cc38a"), DarkHover: s.Hex("#63cf9b"), DarkFg: s.Hex("#141816"),
		Swatch: s.Hex("#18794e"),
	},
	{
		ID: "rose", Name: "玫瑰",
		LightBase: s.Hex("#c83e5b"), LightHover: s.Hex("#ad314b"), LightFg: s.Hex("#ffffff"),
		DarkBase: s.Hex("#f27b94"), DarkHover: s.Hex("#f792a7"), DarkFg: s.Hex("#1c1416"),
		Swatch: s.Hex("#c83e5b"),
	},
	{
		ID: "amber", Name: "琥珀",
		LightBase: s.Hex("#b45309"), LightHover: s.Hex("#92400e"), LightFg: s.Hex("#ffffff"),
		DarkBase: s.Hex("#f59e0b"), DarkHover: s.Hex("#fbbf24"), DarkFg: s.Hex("#1c1917"),
		Swatch: s.Hex("#b45309"),
	},
}

func findAccent(id string) accentOption {
	for _, opt := range accentOptions {
		if opt.ID == id {
			return opt
		}
	}
	return accentOptions[0]
}

// buildKanoThemes builds Light & Dark MyGo themes with deepened contrast & calibrated base FontSize.
func buildKanoThemes(accentID string, uiScale float64) (*ui.Theme, *ui.Theme) {
	ac := findAccent(accentID)
	ts := ResolveTypeScale(uiScale)

	light := *ui.LightTheme()
	light.Font = fontUISans
	light.FontSize = ts.Control
	light.Radius = 8
	light.Background = s.Hex("#ffffff")
	light.Surface = s.Hex("#f7f7f8")
	light.SurfaceHover = s.Hex("#f1f1f3")
	light.SurfacePressed = s.Hex("#e6e6ea")
	light.Border = s.Hex("#e4e4e7")
	light.BorderStrong = s.Hex("#d7d7dc")
	light.Text = s.Hex("#18181b")
	light.TextMuted = s.Hex("#63636e")
	light.Accent = ac.LightBase
	light.AccentHover = ac.LightHover
	light.AccentPressed = ac.LightHover
	light.AccentText = ac.LightFg
	light.Selection = s.Hex("#e9e9ec")
	light.Focus = ac.LightBase

	dark := *ui.DarkTheme()
	dark.Font = fontUISans
	dark.FontSize = ts.Control
	dark.Radius = 8
	dark.Background = s.Hex("#212124")
	dark.Surface = s.Hex("#2c2c30")
	dark.SurfaceHover = s.Hex("#323237")
	dark.SurfacePressed = s.Hex("#3c3c43")
	dark.Border = s.Hex("#35353a")
	dark.BorderStrong = s.Hex("#48484e")
	dark.Text = s.Hex("#f0f0f2")
	dark.TextMuted = s.Hex("#9898a2")
	dark.Accent = ac.DarkBase
	dark.AccentHover = ac.DarkHover
	dark.AccentPressed = ac.DarkHover
	dark.AccentText = ac.DarkFg
	dark.Selection = s.Hex("#323238")
	dark.Focus = ac.DarkBase

	return &light, &dark
}
