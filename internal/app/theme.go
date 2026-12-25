package app

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Kano Desktop UI Design System — WinUI-3-meets-Claude minimalist aesthetic.
// Strictly layered neutral Zinc surfaces, editorial Noto Serif SC headings,
// crisp Noto Sans SC UI copy, Cascadia Mono telemetry, and expo-out motion.
const (
	fontDisplaySerif = "Noto Serif SC"
	fontUISans       = "Noto Sans SC"
	fontMono         = "Cascadia Mono"

	kanoTitleBarH = 40
	kanoRailW     = 58
	kanoControlXS = 28
	kanoControlSM = 32
)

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

// Layered neutral Zinc adaptive color tokens (zero bindings required at paint time).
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
	colTextBase     = s.LightDark(s.Hex("#242426"), s.Hex("#ececee"))
	colTextSec      = s.LightDark(s.Hex("#626269"), s.Hex("#adadb5"))
	colTextMuted    = s.LightDark(s.Hex("#6b6b73"), s.Hex("#96969f"))
	colTextDesc     = s.LightDark(s.Hex("#85858b"), s.Hex("#8e8e98"))
	colDotSuccess   = s.LightDark(s.Hex("#299f51"), s.Hex("#35c264"))
	colDotWarning   = s.LightDark(s.Hex("#b37824"), s.Hex("#db932e"))
	colDotDanger    = s.LightDark(s.Hex("#d64343"), s.Hex("#f7796d"))
	colDotRunning   = s.LightDark(s.Hex("#268ae0"), s.Hex("#5caaf6"))
	colDangerHover  = s.Hex("#e81123")
	colWhite        = s.Hex("#ffffff")
	colMidiTileBg   = s.LightDark(s.Hex("#ffffff"), s.Hex("#f4f4f6"))
	colGitHubTileBg = s.LightDark(s.Hex("#18181b"), s.Hex("#0e0e11"))
	colTagLowBg     = s.LightDark(s.Hex("#f1f5f9"), s.Hex("#282c36"))
	colTagLowFg     = s.LightDark(s.Hex("#3b5bdb"), s.Hex("#91a7ff"))
	colTagSharpBg   = s.LightDark(s.Hex("#faf5eb"), s.Hex("#332c20"))
	colTagSharpFg   = s.LightDark(s.Hex("#a66316"), s.Hex("#e8b35a"))
	colTagHighBg    = s.LightDark(s.Hex("#eef7f1"), s.Hex("#1f3026"))
	colTagHighFg    = s.LightDark(s.Hex("#1d7a46"), s.Hex("#6bd498"))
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

// buildKanoThemes builds Light & Dark MyGo themes strictly following Kano's Zinc palette.
func buildKanoThemes(accentID string) (*ui.Theme, *ui.Theme) {
	ac := findAccent(accentID)

	light := *ui.LightTheme()
	light.Font = fontUISans
	light.FontSize = 13
	light.Radius = 8
	light.Background = s.Hex("#ffffff")
	light.Surface = s.Hex("#f7f7f8")
	light.SurfaceHover = s.Hex("#f1f1f3")
	light.SurfacePressed = s.Hex("#e6e6ea")
	light.Border = s.Hex("#e4e4e7")
	light.BorderStrong = s.Hex("#d7d7dc")
	light.Text = s.Hex("#242426")
	light.TextMuted = s.Hex("#6b6b73")
	light.Accent = ac.LightBase
	light.AccentHover = ac.LightHover
	light.AccentPressed = ac.LightHover
	light.AccentText = ac.LightFg
	light.Selection = s.Hex("#e9e9ec")
	light.Focus = ac.LightBase

	dark := *ui.DarkTheme()
	dark.Font = fontUISans
	dark.FontSize = 13
	dark.Radius = 8
	dark.Background = s.Hex("#212124")
	dark.Surface = s.Hex("#2c2c30")
	dark.SurfaceHover = s.Hex("#323237")
	dark.SurfacePressed = s.Hex("#3c3c43")
	dark.Border = s.Hex("#35353a")
	dark.BorderStrong = s.Hex("#48484e")
	dark.Text = s.Hex("#ececee")
	dark.TextMuted = s.Hex("#96969f")
	dark.Accent = ac.DarkBase
	dark.AccentHover = ac.DarkHover
	dark.AccentPressed = ac.DarkHover
	dark.AccentText = ac.DarkFg
	dark.Selection = s.Hex("#323238")
	dark.Focus = ac.DarkBase

	return &light, &dark
}
