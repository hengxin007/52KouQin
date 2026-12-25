package app

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hengxin007/52KouQing/internal/core"
)

const (
	urlMidiShow = "https://www.midishow.com/"
	urlGitHub   = "https://github.com/hengxin007/52KouQing"
)

// Adaptive light/dark semantic colors (zero bindings required at paint time).
var (
	colTitleBg       = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#141821"))
	colSidebarBg     = s.LightDark(s.Hex("#F8FAFC"), s.Hex("#181C26"))
	colMainBg        = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#12151E"))
	colPlayerBg      = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#151923"))
	colCardBg        = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1E2330"))
	colCardSubtleBg  = s.LightDark(s.Hex("#F1F5F9"), s.Hex("#1F2534"))
	colRowZebra        = s.LightDark(s.Hex("#FAFBFD"), s.Hex("#161A25"))
	colRowHover        = s.LightDark(s.Hex("#F1F5F9"), s.Hex("#1F2636"))
	colRowSelected     = s.LightDark(s.Hex("#EFF6FF"), s.Hex("#1B2A47"))
	colRowSelectedText = s.LightDark(s.Hex("#005FB8"), s.Hex("#60A5FA"))
	colWarnBg        = s.LightDark(s.Hex("#FFFBEB"), s.Hex("#2B2313"))
	colWarnBorder    = s.LightDark(s.Hex("#FDE68A"), s.Hex("#5B461B"))
	colWarnText      = s.LightDark(s.Hex("#92400E"), s.Hex("#FCD34D"))
	colHotkeyBg      = s.LightDark(s.Hex("#EFF6FF"), s.Hex("#172544"))
	colHotkeyBorder  = s.LightDark(s.Hex("#BFDBFE"), s.Hex("#253D73"))
	colHotkeyTitle   = s.LightDark(s.Hex("#005FB8"), s.Hex("#60A5FA"))
	colBadgePlainBg  = s.LightDark(s.Hex("#F1F5F9"), s.Hex("#262D3F"))
	colBadgePlainFg  = s.LightDark(s.Hex("#475569"), s.Hex("#94A3B8"))
	colBadgeLowBg    = s.LightDark(s.Hex("#EFF6FF"), s.Hex("#1D335B"))
	colBadgeLowFg    = s.LightDark(s.Hex("#1D4ED8"), s.Hex("#93C5FD"))
	colBadgeSharpBg  = s.LightDark(s.Hex("#FEF3C7"), s.Hex("#473513"))
	colBadgeSharpFg  = s.LightDark(s.Hex("#B45309"), s.Hex("#FCD34D"))
	colBadgeHighBg   = s.LightDark(s.Hex("#ECFDF5"), s.Hex("#12392B"))
	colBadgeHighFg   = s.LightDark(s.Hex("#047857"), s.Hex("#6EE7B7"))
	colResCardBg     = s.LightDark(s.Hex("#F8FAFC"), s.Hex("#1B2130"))
	colResCardHover  = s.LightDark(s.Hex("#EFF6FF"), s.Hex("#212B42"))
	colMidiBadgeBg   = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#F8FAFC"))
	colGitHubBadgeBg = s.LightDark(s.Hex("#0F172A"), s.Hex("#0B0F19"))
	colDangerHover   = s.Hex("#E81123")
	colWhite         = s.Hex("#FFFFFF")
	colBrandBlue     = s.Hex("#0067C0")
	colBrandBlueHov  = s.Hex("#005FB8")
	colBrandBlueAct  = s.Hex("#004E96")
	colEmerald       = s.Hex("#10B981")
	colAmber         = s.Hex("#F59E0B")
)

var (
	smoothHover = ui.Animate(&ui.Transition{
		Colors:    true,
		Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
	})
	smoothCard = ui.Animate(&ui.Transition{
		Colors:    true,
		Pose:      true,
		Animation: ui.Animation{Duration: 165 * time.Millisecond, Ease: ui.EaseOut},
	})
)

func buildThemes() (*ui.Theme, *ui.Theme) {
	light := *ui.LightTheme()
	light.Font = "Microsoft YaHei UI"
	light.FontSize = 13
	light.Radius = 7
	light.Background = s.Hex("#FFFFFF")
	light.Surface = s.Hex("#F8FAFC")
	light.SurfaceHover = s.Hex("#F1F5F9")
	light.SurfacePressed = s.Hex("#E2E8F0")
	light.Border = s.Hex("#E2E8F0")
	light.BorderStrong = s.Hex("#CBD5E1")
	light.Text = s.Hex("#0F172A")
	light.TextMuted = s.Hex("#64748B")
	light.Accent = colBrandBlue
	light.AccentHover = colBrandBlueHov
	light.AccentPressed = colBrandBlueAct
	light.AccentText = colWhite
	light.Selection = s.Hex("#DBEAFE")
	light.Focus = s.Hex("#2563EB")

	dark := *ui.DarkTheme()
	dark.Font = "Microsoft YaHei UI"
	dark.FontSize = 13
	dark.Radius = 7
	dark.Background = s.Hex("#12151E")
	dark.Surface = s.Hex("#1B202E")
	dark.SurfaceHover = s.Hex("#242B3D")
	dark.SurfacePressed = s.Hex("#2D364D")
	dark.Border = s.Hex("#2A3245")
	dark.BorderStrong = s.Hex("#3B4660")
	dark.Text = s.Hex("#F1F5F9")
	dark.TextMuted = s.Hex("#94A3B8")
	dark.Accent = s.Hex("#2563EB")
	dark.AccentHover = s.Hex("#3B82F6")
	dark.AccentPressed = s.Hex("#1D4ED8")
	dark.AccentText = colWhite
	dark.Selection = s.Hex("#1E3A5F")
	dark.Focus = s.Hex("#60A5FA")

	return &light, &dark
}

type App struct {
	Store    *core.LibraryStore
	Player   *core.HarmonicaPlayer
	Audition *core.PianoAudition
	Hotkeys  *core.GlobalHotkeyPoller

	win *mygo.Window
	ctx *ui.Context

	// Reactive UI signals
	songs         *ui.Signal[[]core.Song]
	selectedID    *ui.Signal[string]
	searchQuery   *ui.Signal[string]
	darkTheme     *ui.Signal[bool]
	speed         *ui.Signal[float64]
	transposeStr  *ui.Signal[string]
	halfStep      *ui.Signal[bool]
	loop          *ui.Signal[bool]
	countdownSec  *ui.Signal[int]
	dryRun        *ui.Signal[bool]
	windowFilter  *ui.Signal[string]
	hotkeysCfg    *ui.Signal[core.HotkeyConfig]
	playSnap      *ui.Signal[core.PlaySnapshot]
	auditionID    *ui.Signal[string]
	settingsOpen  *ui.Signal[bool]
	settingsTab   *ui.Signal[int]
	pasteOpen     *ui.Signal[bool]
	pasteText     *ui.Signal[string]
	diagReport    *ui.Signal[core.DiagReport]
	selftestLog   *ui.Signal[string]
	selftestBusy  *ui.Signal[bool]
	isMaximized   *ui.Signal[bool]
	startupNotice string
}

func New(store *core.LibraryStore, startupWarning string) *App {
	st := store.Settings
	initSel := ""
	if len(store.Songs) > 0 {
		initSel = store.Songs[0].ID
	}

	a := &App{
		Store:         store,
		Player:        core.NewHarmonicaPlayer(),
		Audition:      core.NewPianoAudition(),
		Hotkeys:       core.NewGlobalHotkeyPoller(),
		songs:         ui.NewSignalFunc(append([]core.Song(nil), store.Songs...), nil),
		selectedID:    ui.NewSignal(initSel),
		searchQuery:   ui.NewSignal(""),
		darkTheme:     ui.NewSignal(st.DarkTheme),
		speed:         ui.NewSignal(st.Speed),
		transposeStr:  ui.NewSignal(transposeToKey(st.Transpose)),
		halfStep:      ui.NewSignal(st.HalfStep),
		loop:          ui.NewSignal(st.Loop),
		countdownSec:  ui.NewSignal(st.CountdownSec),
		dryRun:        ui.NewSignal(st.DryRun),
		windowFilter:  ui.NewSignal(st.WindowFilter),
		hotkeysCfg:    ui.NewSignal(st.Hotkeys),
		playSnap:      ui.NewSignal(core.PlaySnapshot{State: core.StateIdle, StatusMessage: "就绪 · 切入游戏即可演奏"}),
		auditionID:    ui.NewSignal(""),
		settingsOpen:  ui.NewSignal(false),
		settingsTab:   ui.NewSignal(0),
		pasteOpen:     ui.NewSignal(false),
		pasteText:     ui.NewSignal(""),
		diagReport:    ui.NewSignal(core.RunDiagnostics()),
		selftestLog:   ui.NewSignal("点击上方按钮即可对 SendInput → GetAsyncKeyState 链路进行实时环回自检。"),
		selftestBusy:  ui.NewSignal(false),
		isMaximized:   ui.NewSignal(false),
		startupNotice: startupWarning,
	}
	return a
}

func (a *App) SetWindow(w *mygo.Window) {
	a.win = w
}

func (a *App) Shutdown() {
	a.Hotkeys.Stop()
	a.Player.StopAndJoin()
	a.Audition.Stop()
}

func transposeToKey(t int) string {
	switch t {
	case 2:
		return "+2"
	case -2:
		return "-2"
	case 5:
		return "+5"
	case -5:
		return "-5"
	default:
		return "0"
	}
}

func keyToTranspose(k string) int {
	switch k {
	case "+2":
		return 2
	case "-2":
		return -2
	case "+5":
		return 5
	case "-5":
		return -5
	default:
		return 0
	}
}

func transposeLabel(k string) string {
	switch k {
	case "+2":
		return "+2 半音（升高大二度）"
	case "-2":
		return "-2 半音（降低大二度）"
	case "+5":
		return "+5 半音（升高纯四度）"
	case "-5":
		return "-5 半音（降低纯四度）"
	default:
		return "原调（不移调）"
	}
}

func transposeShort(t int) string {
	if t == 0 {
		return "不移调"
	}
	if t > 0 {
		return fmt.Sprintf("移调 +%d", t)
	}
	return fmt.Sprintf("移调 %d", t)
}

func (a *App) selectedSong() (core.Song, bool) {
	id := a.selectedID.Get()
	list := a.songs.Get()
	for _, song := range list {
		if song.ID == id {
			return song, true
		}
	}
	if len(list) > 0 {
		return list[0], true
	}
	return core.Song{}, false
}

func (a *App) selectedSongPeek() (core.Song, bool) {
	id := a.selectedID.Peek()
	list := a.songs.Peek()
	for _, song := range list {
		if song.ID == id {
			return song, true
		}
	}
	if len(list) > 0 {
		return list[0], true
	}
	return core.Song{}, false
}

func (a *App) persistSettings() {
	a.Store.Settings = core.AppSettings{
		DarkTheme:    a.darkTheme.Peek(),
		Speed:        a.speed.Peek(),
		Transpose:    keyToTranspose(a.transposeStr.Peek()),
		HalfStep:     a.halfStep.Peek(),
		Loop:         a.loop.Peek(),
		CountdownSec: a.countdownSec.Peek(),
		DryRun:       a.dryRun.Peek(),
		WindowFilter: a.windowFilter.Peek(),
		Hotkeys:      a.hotkeysCfg.Peek(),
	}
	_ = a.Store.SaveSettings()
}

func (a *App) toggleTheme() {
	next := !a.darkTheme.Peek()
	a.darkTheme.Set(next)
	if next {
		mygo.Theme.SetSource(mygo.ThemeDark)
	} else {
		mygo.Theme.SetSource(mygo.ThemeLight)
	}
	a.persistSettings()
}

func (a *App) cycleSpeed() {
	cur := a.speed.Peek()
	presets := []float64{0.75, 1.00, 1.25, 0.50}
	next := presets[0]
	for i, v := range presets {
		if math.Abs(cur-v) < 0.02 {
			next = presets[(i+1)%len(presets)]
			break
		}
	}
	a.speed.Set(next)
	a.persistSettings()
}

func (a *App) startOrTogglePlay(fromHotkey bool) {
	snap := a.Player.Snapshot()
	switch snap.State {
	case core.StatePlaying:
		a.Player.Pause()
		return
	case core.StateCountdown:
		a.Player.Stop(false, "已取消倒计时，未发出任何按键")
		return
	}

	song, ok := a.selectedSongPeek()
	if !ok {
		a.toast("曲库为空，请先导入曲谱")
		return
	}

	// Stop audition cleanly before starting auto-play
	a.stopAudition()

	plan := core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Peek()), a.halfStep.Peek())
	if !plan.OK {
		a.toast(plan.Error)
		return
	}
	cd := a.countdownSec.Peek()
	if fromHotkey {
		cd = 0 // Global hotkey triggers immediate play when already inside game
	}
	a.Player.Start(song.ID, plan.Notes, plan.TotalDurationSec, a.speed.Peek(), cd, a.dryRun.Peek(), a.windowFilter.Peek(), false)
}

func (a *App) resumePlay(fromHotkey bool) {
	snap := a.Player.Snapshot()
	if snap.State == core.StatePlaying || snap.State == core.StateCountdown {
		return
	}
	song, ok := a.selectedSongPeek()
	if !ok {
		return
	}
	a.stopAudition()
	plan := core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Peek()), a.halfStep.Peek())
	if !plan.OK {
		a.toast(plan.Error)
		return
	}
	cd := a.countdownSec.Peek()
	if fromHotkey {
		cd = 0
	}
	if !a.Player.Start(song.ID, plan.Notes, plan.TotalDurationSec, a.speed.Peek(), cd, a.dryRun.Peek(), a.windowFilter.Peek(), true) {
		a.toast("当前没有可续播的断点，请先开始演奏")
	}
}

func (a *App) stopPlay() {
	a.Player.Stop(false, "已停止演奏")
}

func (a *App) stopAudition() {
	if a.auditionID.Peek() != "" || a.Audition.IsPlaying() {
		a.Audition.Stop()
		a.auditionID.Set("")
	}
}

func (a *App) toggleAuditionSong(song core.Song) {
	cur := a.auditionID.Peek()
	if cur == song.ID && a.Audition.IsPlaying() {
		a.stopAudition()
		return
	}

	a.stopAudition()
	plan := core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Peek()), a.halfStep.Peek())
	if !plan.OK {
		a.toast(plan.Error)
		return
	}
	a.selectedID.Set(song.ID)
	a.auditionID.Set(song.ID)
	c := a.ctx
	a.Audition.Start(plan.Notes, plan.TotalDurationSec, a.speed.Peek(), func() {
		if c != nil {
			c.Post(func() {
				if a.auditionID.Peek() == song.ID {
					a.auditionID.Set("")
				}
			})
		}
	})
}

func (a *App) stepSong(delta int) {
	list := a.songs.Peek()
	if len(list) == 0 {
		return
	}
	cur := a.selectedID.Peek()
	idx := 0
	for i, sng := range list {
		if sng.ID == cur {
			idx = i
			break
		}
	}
	nextIdx := (idx + delta + len(list)) % len(list)
	a.stopAudition()
	a.selectedID.Set(list[nextIdx].ID)
}

func (a *App) importFilesDialog() {
	win := a.win
	c := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   win,
			Title:    "导入 MIDI / 简谱曲谱",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "支持的曲谱文件 (*.mid, *.midi, *.txt, *.json)", Extensions: []string{"mid", "midi", "txt", "json"}},
				{Name: "MIDI 文件 (*.mid, *.midi)", Extensions: []string{"mid", "midi"}},
				{Name: "简谱文本 / JSON (*.txt, *.json)", Extensions: []string{"txt", "json"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		totalAdded := 0
		lastID := ""
		var lastMsg string
		for _, p := range paths {
			out := a.Store.ImportFile(p)
			if out.OK {
				totalAdded += out.ImportedCount
				lastID = out.LastSongID
				lastMsg = out.Message
			} else {
				lastMsg = out.Message
			}
		}
		if c != nil {
			c.Post(func() {
				if totalAdded > 0 {
					a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
					if lastID != "" {
						a.selectedID.Set(lastID)
					}
					if len(paths) > 1 {
						a.toast(fmt.Sprintf("已成功导入 %d 首曲目", totalAdded))
					} else {
						a.toast(lastMsg)
					}
				} else if lastMsg != "" {
					a.toast(lastMsg)
				}
			})
		}
	}()
}

func (a *App) refreshSongsFolder() {
	added := a.Store.ScanSongsFolder()
	a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
	if added > 0 {
		a.selectedID.Set(a.Store.Songs[0].ID)
		a.toast(fmt.Sprintf("从 data\\songs\\ 扫描新增 %d 首曲目", added))
	} else {
		a.toast("曲库已是最新")
	}
}

func (a *App) openSongsFolder() {
	_ = mygo.Shell.OpenPath(a.Store.SongsDir())
}

func (a *App) toast(msg string) {
	if a.ctx != nil && msg != "" {
		a.ctx.Toast(msg)
	}
}

// View builds the entire 52KouQing GPU Native UI tree (runs once on window open).
func (a *App) View() {
	c := ui.Current()
	a.ctx = c

	lightTheme, darkTheme := buildThemes()
	c.SetThemes(lightTheme, darkTheme)

	// Wire background engine callbacks cleanly onto UI thread via c.Post
	a.Player.SetCallbacks(
		func(snap core.PlaySnapshot) {
			c.Post(func() {
				a.playSnap.Set(snap)
			})
		},
		func(completed bool) {
			if completed {
				c.Post(func() {
					if a.loop.Peek() {
						song, ok := a.selectedSongPeek()
						if ok {
							plan := core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Peek()), a.halfStep.Peek())
							if plan.OK {
								a.Player.Start(song.ID, plan.Notes, plan.TotalDurationSec, a.speed.Peek(), 0, a.dryRun.Peek(), a.windowFilter.Peek(), false)
							}
						}
					}
				})
			}
		},
	)

	a.Hotkeys.Start(a.hotkeysCfg.Peek(), func(act core.HotkeyAction) {
		c.Post(func() {
			switch act {
			case core.HotkeyStop:
				a.stopPlay()
			case core.HotkeyPlayPause:
				a.startOrTogglePlay(true)
			case core.HotkeyResume:
				a.resumePlay(true)
			}
		})
	})

	if a.startupNotice != "" {
		notice := a.startupNotice
		a.startupNotice = ""
		c.After(350*time.Millisecond, func() {
			c.Toast(notice)
		})
	}

	// Watch settings controls and persist automatically
	ui.Watch(a.speed.Get, func(_, _ float64) { a.persistSettings() })
	ui.Watch(a.transposeStr.Get, func(_, _ string) { a.persistSettings() })
	ui.Watch(a.halfStep.Get, func(_, _ bool) { a.persistSettings() })
	ui.Watch(a.loop.Get, func(_, _ bool) { a.persistSettings() })

	// Derived memos
	filteredSongs := ui.NewMemoFunc(func() []core.Song {
		q := strings.ToLower(strings.TrimSpace(a.searchQuery.Get()))
		all := a.songs.Get()
		if q == "" {
			return all
		}
		var out []core.Song
		for _, song := range all {
			if strings.Contains(strings.ToLower(song.Title), q) {
				out = append(out, song)
			}
		}
		return out
	}, nil)

	activePlan := ui.NewMemoFunc(func() core.RenderResult {
		song, ok := a.selectedSong()
		if !ok {
			return core.RenderResult{}
		}
		return core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Get()), a.halfStep.Get())
	}, nil)

	// Root window frame
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colMainBg)).Children(func() {
		a.buildTitleBar()
		a.buildWarningStrip()

		// Main 2-column workspace (Left 292px settings | Right spacious library)
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch), s.MinHeight(0)).Children(func() {
			a.buildLeftPanel(activePlan)
			a.buildRightLibraryPanel(filteredSongs)
		})

		// Unified bottom player bar (68px)
		a.buildPlayerBar(activePlan)
	})

	// Modal dialogs
	a.buildSettingsDialog()
	a.buildPasteDialog()
}

func (a *App) buildTitleBar() {
	titleBtn := s.Of(
		s.Height(28),
		s.Padding(0, 10),
		s.Radius(6),
		s.Gap(6),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		smoothHover,
	)

	winCtrlBtn := s.Of(
		s.Width(42),
		s.Height(42),
		s.Radius(0),
		s.Padding(0),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		smoothHover,
	)

	winCloseBtn := s.Of(
		winCtrlBtn,
		s.Hover(s.Background(colDangerHover), s.TextColor(colWhite)),
		s.Pressed(s.Background(s.Hex("#C40E1D")), s.TextColor(colWhite)),
	)

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(42),
		s.Background(colTitleBg),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
		s.Align(s.Center),
		s.Padding(0, 0, 0, 14),
		s.Gap(6),
	).Children(func() {
		// Left draggable brand area
		ui.Row().DragWindow().Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Gap(9),
		).Children(func() {
			ui.Image(svgLogo).Style(s.Width(22), s.Height(22), s.NoShrink(true))
			ui.Text("52KouQing").Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.NoWrap(true))
			ui.Text("· 三角洲口琴播放器").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		})

		// Right-aligned search pill
		ui.SearchField(a.searchQuery).
			Placeholder("搜索曲名…").
			Label("搜索曲名").
			Style(s.Width(208), s.Height(28), s.Radius(14), s.FontSize(12.5))

		// Theme toggle button
		ui.Button("").Label("切换深浅色主题").Style(titleBtn).OnClick(a.toggleTheme).Children(func() {
			ui.Show(a.darkTheme, func() {
				ui.Icon(svgSun).Style(s.Width(14), s.Height(14))
				ui.Text("浅色").Style(s.FontSize(12.5), s.NoWrap(true))
			}, func() {
				ui.Icon(svgMoon).Style(s.Width(14), s.Height(14))
				ui.Text("深色").Style(s.FontSize(12.5), s.NoWrap(true))
			})
		})

		// Crisp gear icon Settings button
		ui.Button("").Label("打开设置").Style(titleBtn).OnClick(func() {
			a.diagReport.Set(core.RunDiagnostics())
			a.settingsOpen.Set(true)
		}).Children(func() {
			ui.Icon(svgGear).Style(s.Width(14), s.Height(14))
			ui.Text("设置").Style(s.FontSize(12.5), s.NoWrap(true))
		})

		// Subtle vertical divider before window controls
		ui.Box().Style(s.Width(1), s.Height(16), s.Background(s.Palette.Border), s.Margin(0, 2, 0, 2))

		// Window controls (Minimize, Maximize, Close)
		ui.ButtonBase().Label("最小化").Style(winCtrlBtn).OnClick(func() {
			if a.win != nil {
				a.win.Minimize()
			}
		}).Children(func() {
			ui.Icon(svgMin).Style(s.Width(11), s.Height(11))
		})

		ui.ButtonBase().Label("最大化").MaximizeButton().Style(winCtrlBtn).OnClick(func() {
			if a.win == nil {
				return
			}
			if a.win.IsMaximized() {
				a.win.Unmaximize()
				a.isMaximized.Set(false)
			} else {
				a.win.Maximize()
				a.isMaximized.Set(true)
			}
		}).Children(func() {
			ui.Icon(svgMax).Style(s.Width(10), s.Height(10))
		})

		ui.ButtonBase().Label("关闭").Style(winCloseBtn).OnClick(func() {
			if a.win != nil {
				a.win.Close()
			}
		}).Children(func() {
			ui.Icon(svgClose).Style(s.Width(10), s.Height(10))
		})
	})
}

func (a *App) buildWarningStrip() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinHeight(32),
		s.Padding(5, 16),
		s.Gap(8),
		s.Align(s.Center),
		s.Background(colWarnBg),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colWarnBorder),
	).Children(func() {
		ui.Icon(svgWarn).Style(s.Width(14), s.Height(14), s.TextColor(colWarnText), s.NoShrink(true))
		ui.Text("自动按键和鼠标输入可能违反游戏规则并导致封禁。请自行承担风险，切勿在对局中使用。").Style(
			s.FontSize(12),
			s.TextColor(colWarnText),
			s.Grow(1),
		)

		ui.Show(func() bool { return !a.hotkeysCfg.Get().Enabled }, func() {
			ui.Text("全局热键已停用").Style(
				s.FontSize(11),
				s.FontWeight(s.Medium),
				s.Padding(2, 8),
				s.Radius(10),
				s.Background(colBadgeSharpBg),
				s.TextColor(colBadgeSharpFg),
				s.NoWrap(true),
			)
		})

		ui.Show(a.dryRun, func() {
			ui.Text("演练模式 · 不发键").Style(
				s.FontSize(11),
				s.FontWeight(s.Medium),
				s.Padding(2, 8),
				s.Radius(10),
				s.Background(colBadgeLowBg),
				s.TextColor(colBadgeLowFg),
				s.NoWrap(true),
			)
		})
	})
}

func (a *App) buildLeftPanel(activePlan *ui.Memo[core.RenderResult]) {
	ui.Column().Style(
		s.Width(292),
		s.NoShrink(true),
		s.Height(s.Fill),
		s.Background(colSidebarBg),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(s.Palette.Border),
		s.Padding(16, 16, 14, 16),
		s.Gap(12),
	).Children(func() {
		ui.Text("演奏设置").Style(s.FontSize(15), s.FontWeight(s.Bold))

		// Transpose row
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("调性移调").Style(s.Width(58), s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.SelectNamed(a.transposeStr, []string{"0", "+2", "-2", "+5", "-5"}, transposeLabel).
				Label("调性移调").
				Style(s.Grow(1), s.Height(32))
		})

		// Speed row
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("演奏速度").Style(s.Width(58), s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			num := ui.NumberInput(a.speed, 0.50, 2.00, 0.05).Label("演奏速度").Style(s.Gap(3))
			num.Input().Style(s.Width(68), s.Height(30))
			ui.Text("倍速").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		})

		// Checkboxes
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(18), s.Padding(2, 0, 2, 0)).Children(func() {
			ui.Checkbox(a.halfStep, "允许半音")
			ui.Checkbox(a.loop, "单曲循环")
		})

		// Live info & keymap card
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(12),
			s.Gap(6),
			s.Radius(10),
			s.Background(colCardBg),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(func() string {
				song, ok := a.selectedSong()
				plan := activePlan.Get()
				if !ok {
					return "未选择曲目"
				}
				if !plan.OK {
					return "简谱解析提示：" + plan.Error
				}
				spd := a.speed.Get()
				if spd <= 0 {
					spd = 0.75
				}
				return fmt.Sprintf("%d 个演奏音符 · %s · %s%d · %d BPM · %s",
					len(plan.Notes),
					core.FormatDurationMMSS(plan.TotalDurationSec/spd),
					song.Tonic, song.Octave, song.BPM,
					transposeShort(keyToTranspose(a.transposeStr.Get())),
				)
			}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.LineHeight(1.45))

			ui.Text(func() string {
				plan := activePlan.Get()
				if !plan.OK {
					return "请调整调性或勾选「允许半音」后重试。"
				}
				var parts []string
				if plan.LowCount > 0 {
					parts = append(parts, fmt.Sprintf("%d 个低八度(左键)", plan.LowCount))
				}
				if plan.SharpCount > 0 {
					parts = append(parts, fmt.Sprintf("%d 个升半音(中键)", plan.SharpCount))
				}
				if plan.HighCount > 0 {
					parts = append(parts, fmt.Sprintf("%d 个高八度(右键)", plan.HighCount))
				}
				if len(parts) == 0 {
					return "全部音符在中音区，仅使用键盘音阶键。"
				}
				return "其中 " + strings.Join(parts, "、") + "。"
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45))

			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.Margin(4, 0, 4, 0))

			ui.Text("按键 1–7/^1：Z X C V B N M ,").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			ui.Text("鼠标：左键降八度 · 中键升半音 · 右键升八度").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
		})

		// Blue Hotkey Guide Card
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(11, 12),
			s.Gap(4),
			s.Radius(10),
			s.Background(colHotkeyBg),
			s.BorderWidth(1),
			s.BorderColor(colHotkeyBorder),
		).Children(func() {
			ui.Text(func() string {
				hk := a.hotkeysCfg.Get()
				if !hk.Enabled {
					return "全局热键已停用（可在设置中重新开启）"
				}
				return fmt.Sprintf("%s 开始/暂停 · %s 续播 · %s 急停", hk.PlayPause, hk.Resume, hk.Stop)
			}).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colHotkeyTitle))

			ui.Text(func() string {
				cd := a.countdownSec.Get()
				if cd <= 0 {
					return "点击底栏开始按钮：立即开始自动演奏"
				}
				return fmt.Sprintf("点击底栏开始按钮：倒计时 %d 秒后自动演奏", cd)
			}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
		})

		// Push footnote cleanly to bottom
		ui.Box().Style(s.Grow(1))

		// Required footnote verbatim (no leading "纯本地 Win32 运行，")
		ui.Text("仅通过标准 SendInput 发键，不上传内容，也不读写游戏内存。").Style(
			s.FontSize(11.5),
			s.TextColor(s.Palette.TextMuted),
			s.LineHeight(1.5),
		)
	})
}

func (a *App) buildRightLibraryPanel(filteredSongs *ui.Memo[[]core.Song]) {
	isSelected := ui.NewSelector(a.selectedID)
	isAuditioning := ui.NewSelector(a.auditionID)

	toolBtn := s.Of(
		s.Height(30),
		s.Padding(0, 11),
		s.Radius(7),
		s.FontSize(12.5),
		smoothHover,
	)

	ui.Column().Style(
		s.Grow(1),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Padding(14, 18, 10, 18),
		s.Gap(10),
	).Children(func() {
		// Library header bar
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("我的曲库").Style(s.FontSize(16), s.FontWeight(s.Bold), s.NoWrap(true))
			ui.Text(func() string {
				return fmt.Sprintf("共 %d 首", len(filteredSongs.Get()))
			}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

			ui.Box().Style(s.Grow(1))

			ui.PrimaryButton("＋ 导入曲谱").Style(toolBtn).OnClick(a.importFilesDialog)
			ui.Button("粘贴简谱").Style(toolBtn).OnClick(func() {
				a.pasteOpen.Set(true)
			})
			ui.Button("刷新").Style(toolBtn).OnClick(a.refreshSongsFolder)
			ui.Button("目录").Style(toolBtn).OnClick(a.openSongsFolder)
		})

		// Table wrapper
		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Radius(10),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Background(colMainBg),
			s.Overflow(s.Clip),
		).Children(func() {
			// Table header row
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(34),
				s.Padding(0, 12),
				s.Align(s.Center),
				s.Background(colSidebarBg),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				hdrText := s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
				ui.Text("#").Style(hdrText, s.Width(36))
				ui.Text("曲目名称").Style(hdrText, s.Grow(1))
				ui.Text("调式 / BPM").Style(hdrText, s.Width(88))
				ui.Text("变调键提示").Style(hdrText, s.Width(132))
				ui.Text("时长").Style(hdrText, s.Width(58), s.Padding(0, 8, 0, 0), s.TextAlign(s.End))
				ui.Text("试听").Style(hdrText, s.Width(52), s.TextAlign(s.Center))
			})

			// Scrollable track rows
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Show(func() bool { return len(filteredSongs.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(44, 16), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text("未找到匹配的曲目").Style(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
						ui.Text("试试清空搜索词，或点击上方「导入曲谱 / 粘贴简谱」添加新曲目。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
				}, func() {
					// Index tracks cleanly for numbering & zebra stripes
					type indexedSong struct {
						idx  int
						song core.Song
					}
					rows := ui.NewMemoFunc(func() []indexedSong {
						list := filteredSongs.Get()
						out := make([]indexedSong, len(list))
						for i, sng := range list {
							out[i] = indexedSong{idx: i, song: sng}
						}
						return out
					}, nil)

					ui.For(rows, func(it indexedSong) string { return it.song.ID }, func(it indexedSong) {
						song := it.song
						baseBg := colMainBg
						if it.idx%2 == 1 {
							baseBg = colRowZebra
						}

						rowStyle := s.Of(
							s.Width(s.Fill),
							s.Height(42),
							s.Padding(0, 12, 0, 9),
							s.Align(s.Center),
							s.Background(baseBg),
							s.BorderWidth(0, 0, 0, 3),
							s.BorderColor(s.Transparent),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(colRowHover)),
							smoothHover,
						)
						activeStyle := s.Of(
							s.Background(colRowSelected),
							s.BorderColor(s.Palette.Accent),
							s.Hover(s.Background(colRowSelected)),
						)

						// Precompute static plan summary for row tags & reactive duration
						rowPlan := ui.NewMemoFunc(func() core.RenderResult {
							return core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Get()), a.halfStep.Get())
						}, nil)

						ui.Row().
							Style(rowStyle, s.When(func() bool { return isSelected.Is(song.ID) }, activeStyle)).
							OnClick(func() {
								a.selectedID.Set(song.ID)
							}).
							Children(func() {
								// Track index
								ui.Text(fmt.Sprintf("%02d", it.idx+1)).Style(
									s.Width(36),
									s.FontSize(12),
									s.FontWeight(s.Medium),
									s.TextColor(s.Palette.TextMuted),
									s.When(func() bool { return isSelected.Is(song.ID) }, s.TextColor(colRowSelectedText), s.FontWeight(s.Bold)),
								)

								// Title
								ui.Text(song.Title).Style(
									s.Grow(1),
									s.MinWidth(0),
									s.SingleLine(true),
									s.FontSize(13),
									s.Padding(0, 10, 0, 0),
									s.When(func() bool { return isSelected.Is(song.ID) }, s.FontWeight(s.Semibold), s.TextColor(colRowSelectedText)),
								)

								// Key / BPM
								ui.Text(fmt.Sprintf("%s%d · %d", song.Tonic, song.Octave, song.BPM)).Style(
									s.Width(88),
									s.FontSize(12),
									s.TextColor(s.Palette.TextMuted),
									s.NoWrap(true),
								)

								// Modifier badges (纯键盘 or 左↓ 中# 右↑)
								ui.Row().Style(s.Width(132), s.Gap(4), s.Align(s.Center)).Children(func() {
									badge := s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.Padding(2, 6), s.Radius(4), s.NoWrap(true))
									ui.Dynamic(func() {
										p := rowPlan.Get()
										if !p.OK {
											ui.Text("需调音").Style(badge, s.Background(colBadgeSharpBg), s.TextColor(colBadgeSharpFg))
											return
										}
										if p.LowCount == 0 && p.SharpCount == 0 && p.HighCount == 0 {
											ui.Text("纯键盘").Style(badge, s.Background(colBadgePlainBg), s.TextColor(colBadgePlainFg))
											return
										}
										if p.LowCount > 0 {
											ui.Text("左↓").Style(badge, s.Background(colBadgeLowBg), s.TextColor(colBadgeLowFg))
										}
										if p.SharpCount > 0 {
											ui.Text("中#").Style(badge, s.Background(colBadgeSharpBg), s.TextColor(colBadgeSharpFg))
										}
										if p.HighCount > 0 {
											ui.Text("右↑").Style(badge, s.Background(colBadgeHighBg), s.TextColor(colBadgeHighFg))
										}
									})
								})

								// Duration at current speed
								ui.Text(func() string {
									p := rowPlan.Get()
									if !p.OK {
										return "--:--"
									}
									spd := a.speed.Get()
									if spd <= 0 {
										spd = 0.75
									}
									return core.FormatDurationMMSS(p.TotalDurationSec / spd)
								}).Style(
									s.Width(58),
									s.Padding(0, 8, 0, 0),
									s.FontSize(12),
									s.TextColor(s.Palette.TextMuted),
									s.TextAlign(s.End),
								)

								// Single audition speaker icon button (NO edit button!)
								ui.Row().Style(s.Width(52), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
									audBtnBase := s.Of(
										s.Width(28),
										s.Height(28),
										s.Radius(14),
										s.Padding(0),
										s.Align(s.Center),
										s.Justify(s.Center),
										s.Background(s.Transparent),
										s.TextColor(s.Palette.TextMuted),
										s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)),
										smoothHover,
									)
									audBtnActive := s.Of(
										s.Background(s.Palette.Accent),
										s.TextColor(colWhite),
										s.Hover(s.Background(s.Palette.AccentHover), s.TextColor(colWhite)),
									)
									ui.ButtonBase().
										Label("钢琴试听").
										Tooltip("钢琴音色试听").
										Style(audBtnBase, s.When(func() bool { return isAuditioning.Is(song.ID) }, audBtnActive)).
										OnClick(func() {
											a.toggleAuditionSong(song)
										}).
										Children(func() {
											ui.Icon(svgSpeaker).Style(s.Width(14), s.Height(14))
										})
								})
							})
					})
				})
			})
		})
	})
}

func (a *App) buildPlayerBar(activePlan *ui.Memo[core.RenderResult]) {
	iconCircleBtn := s.Of(
		s.Width(30),
		s.Height(30),
		s.Radius(15),
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		smoothHover,
	)

	pillBtn := s.Of(
		s.Height(32),
		s.Padding(0, 12),
		s.Radius(16),
		s.Gap(5),
		s.FontSize(12.5),
		s.FontWeight(s.Medium),
		s.Background(colCardSubtleBg),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		smoothHover,
	)

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(68),
		s.NoShrink(true),
		s.Padding(0, 16),
		s.Gap(14),
		s.Align(s.Center),
		s.Background(colPlayerBg),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		// Left: Disc badge + current song + live status dot
		ui.Row().Style(s.Width(246), s.NoShrink(true), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(
				s.Width(38),
				s.Height(38),
				s.NoShrink(true),
				s.Radius(10),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(s.Palette.Accent),
				s.TextColor(colWhite),
			).Children(func() {
				ui.Icon(svgMusic).Style(s.Width(18), s.Height(18))
			})

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if song, ok := a.selectedSong(); ok {
						return song.Title
					}
					return "未选择曲目"
				}).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(s.Semibold))

				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Box().Style(
						s.Width(7),
						s.Height(7),
						s.Radius(4),
						s.NoShrink(true),
						s.Background(func() s.Color {
							if a.auditionID.Get() != "" {
								return colBrandBlue
							}
							switch a.playSnap.Get().State {
							case core.StatePlaying:
								return colEmerald
							case core.StateCountdown, core.StatePaused:
								return colAmber
							default:
								return s.Palette.TextMuted
							}
						}),
					)
					ui.Text(func() string {
						if a.auditionID.Get() != "" {
							return "钢琴音色试听中…"
						}
						return a.playSnap.Get().StatusMessage
					}).Style(s.SingleLine(true), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
				})
			})
		})

		// Center: Transport buttons + rounded progress bar
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.ButtonBase().Label("上一首").Tooltip("上一首").Style(iconCircleBtn).OnClick(func() {
					a.stepSong(-1)
				}).Children(func() {
					ui.Icon(svgPrev).Style(s.Width(14), s.Height(14))
				})

				// Primary play / countdown / pause / resume pill
				ui.PrimaryButton("").
					Label("开始或暂停演奏").
					Style(s.Height(34), s.Padding(0, 18), s.Radius(17), s.Gap(7), s.FontSize(13), s.FontWeight(s.Semibold), smoothHover).
					OnClick(func() {
						snap := a.playSnap.Peek()
						if snap.State == core.StatePaused && snap.HasBreakpoint {
							a.resumePlay(false)
						} else {
							a.startOrTogglePlay(false)
						}
					}).
					Children(func() {
						ui.Dynamic(func() {
							snap := a.playSnap.Get()
							hk := a.hotkeysCfg.Get()
							cd := a.countdownSec.Get()
							switch snap.State {
							case core.StatePlaying:
								ui.Icon(svgPause).Style(s.Width(13), s.Height(13))
								ui.Text(fmt.Sprintf("暂停（%s）", hk.PlayPause)).Style(s.NoWrap(true))
							case core.StateCountdown:
								ui.Icon(svgStop).Style(s.Width(12), s.Height(12))
								ui.Text(fmt.Sprintf("倒计时 %d 秒（点击取消）", snap.CountdownLeft)).Style(s.NoWrap(true))
							case core.StatePaused:
								ui.Icon(svgPlay).Style(s.Width(13), s.Height(13))
								ui.Text(fmt.Sprintf("继续（%s）", hk.Resume)).Style(s.NoWrap(true))
							default:
								ui.Icon(svgPlay).Style(s.Width(13), s.Height(13))
								if cd > 0 {
									ui.Text(fmt.Sprintf("开始演奏（%d 秒后）", cd)).Style(s.NoWrap(true))
								} else {
									ui.Text("开始演奏").Style(s.NoWrap(true))
								}
							}
						})
					})

				// Stop button
				ui.Button("").
					Label("停止演奏").
					Disabled(func() bool {
						st := a.playSnap.Get().State
						return st == core.StateIdle && !a.playSnap.Get().HasBreakpoint
					}).
					Style(s.Height(32), s.Padding(0, 13), s.Radius(16), s.Gap(6), s.FontSize(12.5), smoothHover).
					OnClick(a.stopPlay).
					Children(func() {
						ui.Icon(svgStop).Style(s.Width(11), s.Height(11))
						ui.Text(func() string {
							return fmt.Sprintf("停止（%s）", a.hotkeysCfg.Get().Stop)
						}).Style(s.NoWrap(true))
					})

				ui.ButtonBase().Label("下一首").Tooltip("下一首").Style(iconCircleBtn).OnClick(func() {
					a.stepSong(1)
				}).Children(func() {
					ui.Icon(svgNext).Style(s.Width(14), s.Height(14))
				})
			})

			// Progress bar row
			ui.Row().Style(s.Width(s.Fill), s.MaxWidth(440), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					spd := a.speed.Get()
					if spd <= 0 {
						spd = 0.75
					}
					return core.FormatDurationMMSS(a.playSnap.Get().ElapsedSec / spd)
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(36), s.TextAlign(s.End))

				ui.ProgressBar(func() float64 {
					snap := a.playSnap.Get()
					if snap.TotalSec <= 0 {
						return 0
					}
					v := snap.ElapsedSec / snap.TotalSec
					if v < 0 {
						return 0
					}
					if v > 1 {
						return 1
					}
					return v
				}).Label("演奏进度").Style(s.Grow(1), s.Height(6), s.Radius(3))

				ui.Text(func() string {
					plan := activePlan.Get()
					spd := a.speed.Get()
					if spd <= 0 {
						spd = 0.75
					}
					if !plan.OK {
						return "00:00"
					}
					return core.FormatDurationMMSS(plan.TotalDurationSec / spd)
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(36))
			})
		})

		// Right: Quick speed pill + Audition pill
		ui.Row().Style(s.Width(164), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.ButtonBase().
				Label("快捷切换倍速").
				Tooltip("点击循环切换 0.75× / 1.00× / 1.25× / 0.50×").
				Style(pillBtn).
				OnClick(a.cycleSpeed).
				Children(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%.2f×", a.speed.Get())
					}).Style(s.NoWrap(true))
				})

			audActive := s.Of(
				s.Background(s.Palette.Accent),
				s.BorderColor(s.Palette.Accent),
				s.TextColor(colWhite),
				s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover), s.TextColor(colWhite)),
			)
			ui.ButtonBase().
				Label("试听当前曲目").
				Style(pillBtn, s.When(func() bool { return a.auditionID.Get() != "" }, audActive)).
				OnClick(func() {
					if a.auditionID.Peek() != "" {
						a.stopAudition()
						return
					}
					if song, ok := a.selectedSongPeek(); ok {
						a.toggleAuditionSong(song)
					}
				}).
				Children(func() {
					ui.Icon(svgSpeaker).Style(s.Width(14), s.Height(14))
					ui.Text(func() string {
						if a.auditionID.Get() != "" {
							return "停止"
						}
						return "试听"
					}).Style(s.NoWrap(true))
				})
		})
	})
}

func (a *App) buildSettingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		panel.Label("设置").Style(s.Width(560), s.Padding(20), s.Radius(14), s.Gap(14))

		// Draft signals for Tab 0 (applied on Save)
		curHK := a.hotkeysCfg.Peek()
		draftPlay := ui.NewSignal(curHK.PlayPause)
		draftResume := ui.NewSignal(curHK.Resume)
		draftStop := ui.NewSignal(curHK.Stop)
		draftHKEnabled := ui.NewSignal(curHK.Enabled)
		draftCountdown := ui.NewSignal(float64(a.countdownSec.Peek()))
		draftDryRun := ui.NewSignal(a.dryRun.Peek())
		draftFilter := ui.NewSignal(a.windowFilter.Peek())
		errMsg := ui.NewSignal("")

		// Header row
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(svgGear).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.Accent))
			ui.Text("设置").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.ButtonBase().Label("关闭设置").Style(
				s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			).OnClick(func() { a.settingsOpen.Set(false) }).Children(func() {
				ui.Icon(svgClose).Style(s.Width(10), s.Height(10))
			})
		})

		// 3-tab segmented control
		ui.Segmented(a.settingsTab, "热键与常规", "环境诊断", "更多资源").FillEqually().Label("设置分类")

		// Tab panels
		ui.TabPanels(
			a.settingsTab,
			// Tab 0: 热键与常规
			func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(6, 0, 0, 0)).Children(func() {
					hkNames := core.SupportedHotkeyNames()

					hkRow := func(label string, sig *ui.Signal[string]) {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
							ui.Text(label).Style(s.Grow(1), s.FontSize(13))
							ui.Select(sig, hkNames).Label(label).Style(s.Width(120), s.Height(30))
						})
					}
					hkRow("开始 / 暂停演奏", draftPlay)
					hkRow("断点继续演奏", draftResume)
					hkRow("紧急停止演奏", draftStop)

					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text("按钮启动倒计时（秒）").Style(s.Grow(1), s.FontSize(13))
						n := ui.NumberInput(draftCountdown, 0, 10, 1).Label("倒计时秒数")
						n.Input().Style(s.Width(58), s.Height(30))
					})

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
							ui.Text("启用全局热键").Style(s.FontSize(13))
							ui.Text("采用非独占 GetAsyncKeyState 轮询，不抢占游戏按键").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
						})
						ui.Switch(draftHKEnabled, "").Label("启用全局热键")
					})

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
							ui.Text("演练模式（不发键）").Style(s.FontSize(13))
							ui.Text("仅模拟演奏进度与守卫逻辑，不向系统注入任何键盘鼠标事件").Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
						})
						ui.Switch(draftDryRun, "").Label("演练模式")
					})

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Text("目标窗口关键词（可选）").Style(s.Width(156), s.FontSize(13))
						ui.TextInput(draftFilter).Placeholder("留空不限，如：三角洲").Label("目标窗口关键词").Style(s.Grow(1), s.Height(30))
					})

					ui.Show(func() bool { return errMsg.Get() != "" }, func() {
						ui.Text(errMsg).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
					})

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(6, 0, 0, 0)).Children(func() {
						ui.Button("恢复默认").OnClick(func() {
							def := core.DefaultHotkeyConfig()
							draftPlay.Set(def.PlayPause)
							draftResume.Set(def.Resume)
							draftStop.Set(def.Stop)
							draftHKEnabled.Set(def.Enabled)
							draftCountdown.Set(3)
							draftDryRun.Set(false)
							draftFilter.Set("")
							errMsg.Set("")
						})
						ui.Box().Style(s.Grow(1))
						ui.Button("取消").OnClick(func() { a.settingsOpen.Set(false) })
						ui.PrimaryButton("保存").OnClick(func() {
							cand := core.HotkeyConfig{
								PlayPause: draftPlay.Peek(),
								Resume:    draftResume.Peek(),
								Stop:      draftStop.Peek(),
								Enabled:   draftHKEnabled.Peek(),
							}
							if v := core.ValidateHotkeyConfig(cand); !v.OK {
								errMsg.Set(v.Error)
								return
							}
							a.hotkeysCfg.Set(cand)
							a.countdownSec.Set(int(math.Round(draftCountdown.Peek())))
							a.dryRun.Set(draftDryRun.Peek())
							a.windowFilter.Set(strings.TrimSpace(draftFilter.Peek()))
							a.Hotkeys.Reconfigure(cand)
							a.persistSettings()
							a.settingsOpen.Set(false)
							a.toast("设置已保存并立即生效")
						})
					})
				})
			},

			// Tab 1: 环境诊断
			func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Padding(6, 0, 0, 0)).Children(func() {
					diagRow := func(label string, valFn func() string) {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(9, 12),
							s.Radius(8),
							s.Background(colResCardBg),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Border),
							s.Align(s.Center),
						).Children(func() {
							ui.Text(label).Style(s.Width(155), s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
							ui.Text(valFn).Style(s.Grow(1), s.FontSize(12.5), s.FontWeight(s.Medium))
						})
					}

					diagRow("渲染引擎", func() string { return "Direct3D 11 GPU Native UI（无 WebView2）" })
					diagRow("音阶扫描码 (Z.. ,)", func() string { return a.diagReport.Get().ScanCodeDetail })
					diagRow("进程完整性 (UIPI)", func() string { return a.diagReport.Get().SelfIntegrityLabel })
					diagRow("便携数据目录", func() string { return a.Store.DataDir })

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
						ui.PrimaryButton(func() string {
							if a.selftestBusy.Get() {
								return "自检执行中…"
							}
							return "运行 SendInput 环回自检"
						}).Disabled(a.selftestBusy).OnClick(func() {
							a.selftestBusy.Set(true)
							a.selftestLog.Set("正在创建临时接收窗口并验证 SendInput → GetAsyncKeyState 环回…")
							c := a.ctx
							go func() {
								res := core.RunLoopbackSelftest()
								rep := core.RunDiagnostics()
								if c != nil {
									c.Post(func() {
										a.diagReport.Set(rep)
										a.selftestLog.Set(res)
										a.selftestBusy.Set(false)
									})
								}
							}()
						})
						ui.Button("刷新状态").OnClick(func() {
							a.diagReport.Set(core.RunDiagnostics())
						})
					})

					ui.Box().Style(
						s.Width(s.Fill),
						s.MinHeight(104),
						s.Padding(10, 12),
						s.Radius(8),
						s.Background(colCardSubtleBg),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Text(a.selftestLog).Style(s.Font("Consolas"), s.FontSize(11.5), s.LineHeight(1.5))
					})

					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						ui.Button("关闭").OnClick(func() { a.settingsOpen.Set(false) })
					})
				})
			},

			// Tab 2: 更多资源 (Official MidiShow SVG + GitHub Octocat)
			func() {
				resCard := s.Of(
					s.Width(s.Fill),
					s.Padding(14),
					s.Gap(14),
					s.Radius(12),
					s.Align(s.Center),
					s.Background(colResCardBg),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colResCardHover), s.BorderColor(s.Palette.Accent)),
					smoothCard,
				)

				ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(6, 0, 0, 0)).Children(func() {
					ui.Text("曲谱与开源项目").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))

					// Card 1: MidiShow 曲谱站 (Official #33AAE5 SVG emblem)
					ui.Row().Style(resCard).OnClick(func() {
						_ = mygo.Shell.OpenExternal(urlMidiShow)
					}).Children(func() {
						ui.Box().Style(
							s.Width(52), s.Height(52), s.NoShrink(true),
							s.Radius(12), s.Background(colMidiBadgeBg),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Align(s.Center), s.Justify(s.Center),
						).Children(func() {
							ui.Image(svgMidiShow).Style(s.Width(38), s.Height(30))
						})

						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text("MidiShow 曲谱站").Style(s.FontSize(14.5), s.FontWeight(s.Bold))
								ui.Text("海量曲库").Style(
									s.FontSize(11), s.FontWeight(s.Medium), s.Padding(2, 7), s.Radius(10),
									s.Background(colBadgeLowBg), s.TextColor(colBadgeLowFg),
								)
							})
							ui.Text("查找流行、游戏、动漫与纯音乐 MIDI 乐谱素材，快速扩充你的口琴演奏曲库。").Style(
								s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4),
							)
							ui.Text(urlMidiShow).Style(s.FontSize(11.5), s.TextColor(s.Palette.Accent))
						})

						ui.PrimaryButton("").Label("访问 MidiShow").Style(s.Height(32), s.Padding(0, 14), s.Radius(16), s.Gap(5), s.NoShrink(true)).OnClick(func() {
							_ = mygo.Shell.OpenExternal(urlMidiShow)
						}).Children(func() {
							ui.Text("前往访问").Style(s.FontSize(12.5), s.NoWrap(true))
							ui.Icon(svgExtLink).Style(s.Width(12), s.Height(12))
						})
					})

					// Card 2: 52KouQing GitHub Repo
					ui.Row().Style(resCard).OnClick(func() {
						_ = mygo.Shell.OpenExternal(urlGitHub)
					}).Children(func() {
						ui.Box().Style(
							s.Width(52), s.Height(52), s.NoShrink(true),
							s.Radius(12), s.Background(colGitHubBadgeBg),
							s.Align(s.Center), s.Justify(s.Center),
							s.TextColor(colWhite),
						).Children(func() {
							ui.Icon(svgGitHub).Style(s.Width(28), s.Height(28))
						})

						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text("52KouQing 开源仓库").Style(s.FontSize(14.5), s.FontWeight(s.Bold))
								ui.Text("GitHub").Style(
									s.FontSize(11), s.FontWeight(s.Medium), s.Padding(2, 7), s.Radius(10),
									s.Background(colBadgePlainBg), s.TextColor(colBadgePlainFg),
								)
							})
							ui.Text("获取最新便携版、查阅详细简谱语法文档，或提交问题反馈与功能建议。").Style(
								s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4),
							)
							ui.Text(urlGitHub).Style(s.FontSize(11.5), s.TextColor(s.Palette.Accent))
						})

						ui.Button("").Label("打开 GitHub 仓库").Style(s.Height(32), s.Padding(0, 14), s.Radius(16), s.Gap(5), s.NoShrink(true)).OnClick(func() {
							_ = mygo.Shell.OpenExternal(urlGitHub)
						}).Children(func() {
							ui.Text("打开仓库").Style(s.FontSize(12.5), s.NoWrap(true))
							ui.Icon(svgExtLink).Style(s.Width(12), s.Height(12))
						})
					})

					ui.Box().Style(
						s.Width(s.Fill),
						s.Padding(10, 12),
						s.Radius(8),
						s.Background(colCardSubtleBg),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Text("提示：点击卡片将调用系统默认浏览器打开外部网页，本程序自身保持纯本地运行，不会发起后台联网请求。").Style(
							s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45),
						)
					})

					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						ui.Button("关闭").OnClick(func() { a.settingsOpen.Set(false) })
					})
				})
			},
		)
	})
}

func (a *App) buildPasteDialog() {
	ui.Dialog(a.pasteOpen, func(panel ui.Element) {
		panel.Label("粘贴或导入简谱").Style(s.Width(520), s.Padding(20), s.Radius(14), s.Gap(12))
		errMsg := ui.NewSignal("")

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text("粘贴简谱或导入文件").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.ButtonBase().Label("关闭").Style(
				s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			).OnClick(func() { a.pasteOpen.Set(false) }).Children(func() {
				ui.Icon(svgClose).Style(s.Width(10), s.Height(10))
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Button("从本地选择 .mid / .txt / .json").OnClick(func() {
				a.pasteOpen.Set(false)
				a.importFilesDialog()
			})
			ui.Button("填入示例《兰亭序片段》").OnClick(func() {
				a.pasteText.Set("// 兰亭序片段 · 92 BPM\n" +
					"6 ^1 ^2 ^3 | ^2:1.5 ^1:0.5 6:2 | 5 6 ^1 ^2 | ^1:1.5 6:0.5 5:2\n" +
					"3 5 6 ^1 | 6:1.5 5:0.5 3:2 | 2 3 5 6 | 5:2 0:2")
				errMsg.Set("")
			})
		})

		ui.TextArea(a.pasteText).
			Placeholder("// 曲名 · 110 BPM\n1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2\n支持 _1(低八度) ^1(高八度) #4(升半音) 0(休止) :0.5/:1/2(拍数)，或直接粘贴 JSON 曲库。").
			Label("简谱内容").
			Style(s.Width(s.Fill), s.Height(180), s.Font("Consolas"), s.FontSize(12.5))

		ui.Show(func() bool { return errMsg.Get() != "" }, func() {
			ui.Text(errMsg).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("取消").OnClick(func() { a.pasteOpen.Set(false) })
			ui.PrimaryButton("确认导入").OnClick(func() {
				out := a.Store.ImportTextOrJSON([]byte(a.pasteText.Peek()), "")
				if !out.OK {
					errMsg.Set(out.Message)
					return
				}
				a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
				if out.LastSongID != "" {
					a.selectedID.Set(out.LastSongID)
				}
				a.pasteText.Set("")
				a.pasteOpen.Set(false)
				a.toast(out.Message)
			})
		})
	})
}
