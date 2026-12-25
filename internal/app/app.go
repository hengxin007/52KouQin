package app

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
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

type NavTab int

const (
	TabLibrary NavTab = iota
	TabImport
	TabDiag
	TabResources
	TabSettings
)

type FilterKind int

const (
	FilterAll FilterKind = iota
	FilterKeyboardOnly
	FilterWithModifiers
)

var transposeKeys = []string{
	"auto", "0", "+1", "+2", "+3", "+4", "+5", "+6", "-1", "-2", "-3", "-4", "-5", "-6",
}

type App struct {
	Store    *core.LibraryStore
	Player   *core.HarmonicaPlayer
	Audition *core.PianoAudition
	Hotkeys  *core.GlobalHotkeyPoller

	win *mygo.Window
	ctx *ui.Context

	// Navigation & UI state signals
	activeTab       *ui.Signal[NavTab]
	filterKind      *ui.Signal[FilterKind]
	cmdOpen         *ui.Signal[bool]
	cmdQuery        *ui.Signal[string]
	renameOpen      *ui.Signal[bool]
	renameID        *ui.Signal[string]
	renameDraft     *ui.Signal[string]
	fileDragOver    *ui.Signal[bool]
	midiInspect     *ui.Signal[*core.MidiInspectResult]
	songs           *ui.Signal[[]core.Song]
	selectedID      *ui.Signal[string]
	darkTheme       *ui.Signal[bool]
	accentPreset    *ui.Signal[string]
	uiScale         *ui.Signal[float64]
	speed           *ui.Signal[float64]
	transposeStr    *ui.Signal[string]
	halfStep        *ui.Signal[bool]
	loop            *ui.Signal[bool]
	countdownSec    *ui.Signal[int]
	dryRun          *ui.Signal[bool]
	windowFilter    *ui.Signal[string]
	hotkeysCfg      *ui.Signal[core.HotkeyConfig]
	playSnap        *ui.Signal[core.PlaySnapshot]
	auditionID      *ui.Signal[string]
	auditionElapsed *ui.Signal[float64]
	auditionTotal   *ui.Signal[float64]
	pasteText       *ui.Signal[string]
	pasteErr        *ui.Signal[string]
	diagReport      *ui.Signal[core.DiagReport]
	selftestLog     *ui.Signal[string]
	selftestBusy    *ui.Signal[bool]
	settingsErr     *ui.Signal[string]

	startupNotice string
}

func New(store *core.LibraryStore, startupWarning string) *App {
	st := store.Settings
	initSel := ""
	if st.LastSongID != "" {
		for _, sng := range store.Songs {
			if sng.ID == st.LastSongID {
				initSel = sng.ID
				break
			}
		}
	}
	if initSel == "" && len(store.Songs) > 0 {
		initSel = store.Songs[0].ID
	}
	accent := st.AccentPreset
	if accent == "" {
		accent = "mono"
	}
	scale := st.UIScale
	if scale <= 0 {
		scale = 1.0
	}

	return &App{
		Store:           store,
		Player:          core.NewHarmonicaPlayer(),
		Audition:        core.NewPianoAudition(),
		Hotkeys:         core.NewGlobalHotkeyPoller(),
		activeTab:       ui.NewSignal(TabLibrary),
		filterKind:      ui.NewSignal(FilterAll),
		cmdOpen:         ui.NewSignal(false),
		cmdQuery:        ui.NewSignal(""),
		renameOpen:      ui.NewSignal(false),
		renameID:        ui.NewSignal(""),
		renameDraft:     ui.NewSignal(""),
		fileDragOver:    ui.NewSignal(false),
		midiInspect:     ui.NewSignal[*core.MidiInspectResult](nil),
		songs:           ui.NewSignalFunc(append([]core.Song(nil), store.Songs...), nil),
		selectedID:      ui.NewSignal(initSel),
		darkTheme:       ui.NewSignal(st.DarkTheme),
		accentPreset:    ui.NewSignal(accent),
		uiScale:         ui.NewSignal(scale),
		speed:           ui.NewSignal(st.Speed),
		transposeStr:    ui.NewSignal(transposeToKey(st.Transpose)),
		halfStep:        ui.NewSignal(st.HalfStep),
		loop:            ui.NewSignal(st.Loop),
		countdownSec:    ui.NewSignal(st.CountdownSec),
		dryRun:          ui.NewSignal(st.DryRun),
		windowFilter:    ui.NewSignal(st.WindowFilter),
		hotkeysCfg:      ui.NewSignal(st.Hotkeys),
		playSnap:        ui.NewSignal(core.PlaySnapshot{State: core.StateIdle, StatusMessage: "就绪 · 切入游戏即可演奏"}),
		auditionID:      ui.NewSignal(""),
		auditionElapsed: ui.NewSignal(0.0),
		auditionTotal:   ui.NewSignal(0.0),
		pasteText:       ui.NewSignal(""),
		pasteErr:        ui.NewSignal(""),
		diagReport:      ui.NewSignal(core.RunDiagnostics()),
		selftestLog:     ui.NewSignal("点击上方「运行环回自检」验证 SendInput → GetAsyncKeyState 链路。"),
		selftestBusy:    ui.NewSignal(false),
		settingsErr:     ui.NewSignal(""),
		startupNotice:   startupWarning,
	}
}

func (a *App) SetWindow(w *mygo.Window) {
	a.win = w
}

func (a *App) Shutdown() {
	a.Hotkeys.Stop()
	a.Player.StopAndJoin()
	a.Audition.Stop()
}

// Reactive Multi-DPI TypeScale accessors (never < 12.5 DIP at 100%).
func (a *App) ts() TypeScale      { return ResolveTypeScale(a.uiScale.Get()) }
func (a *App) fsHero() float32    { return a.ts().Hero }
func (a *App) fsTitle() float32   { return a.ts().Title }
func (a *App) fsBody() float32    { return a.ts().Body }
func (a *App) fsControl() float32 { return a.ts().Control }
func (a *App) fsCaption() float32 { return a.ts().Caption }
func (a *App) rowHeight() s.Length {
	return s.Px(float32(math.Round(float64(kanoTableRowH) * a.uiScale.Get())))
}
func (a *App) rowIndicatorTop() s.Length {
	h := math.Round(float64(kanoTableRowH) * a.uiScale.Get())
	return s.Px(float32(math.Round((h - 22) / 2)))
}

func transposeToKey(t int) string {
	if t < -6 {
		t = -6
	}
	if t > 6 {
		t = 6
	}
	if t == 0 {
		return "0"
	}
	if t > 0 {
		return fmt.Sprintf("+%d", t)
	}
	return fmt.Sprintf("%d", t)
}

func keyToTranspose(k string) int {
	if k == "auto" || k == "" || k == "0" {
		return 0
	}
	v, err := strconv.Atoi(strings.TrimPrefix(k, "+"))
	if err != nil {
		return 0
	}
	if v < -6 {
		v = -6
	}
	if v > 6 {
		v = 6
	}
	return v
}

func transposeLabel(k string) string {
	if k == "auto" {
		return "推荐移调"
	}
	v := keyToTranspose(k)
	if v == 0 {
		return "原调"
	}
	if v > 0 {
		return fmt.Sprintf("移调 +%d", v)
	}
	return fmt.Sprintf("移调 %d", v)
}

func transposeShort(t int) string {
	if t == 0 {
		return "原调"
	}
	if t > 0 {
		return fmt.Sprintf("+%d 半音", t)
	}
	return fmt.Sprintf("%d 半音", t)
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
		AccentPreset: a.accentPreset.Peek(),
		UIScale:      a.uiScale.Peek(),
		LastSongID:   a.selectedID.Peek(),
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

func (a *App) applyThemes() {
	if a.ctx == nil {
		return
	}
	lt, dk := buildKanoThemes(a.accentPreset.Peek(), a.uiScale.Peek())
	a.ctx.SetThemes(lt, dk)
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

func (a *App) setAccent(id string) {
	a.accentPreset.Set(id)
	a.applyThemes()
	a.persistSettings()
}

func (a *App) setUIScale(scale float64) {
	if scale < 0.90 {
		scale = 0.90
	}
	if scale > 1.25 {
		scale = 1.25
	}
	a.uiScale.Set(scale)
	a.applyThemes()
	a.persistSettings()
}

func (a *App) applyRecommendedTranspose(song core.Song) {
	bestTr, plan, ok := core.RecommendTranspose(song, a.halfStep.Peek())
	if !ok {
		a.toast("无法为当前曲目计算推荐移调")
		return
	}
	a.transposeStr.Set(transposeToKey(bestTr))
	mods := plan.LowCount + plan.SharpCount + plan.HighCount
	if mods == 0 {
		a.toast(fmt.Sprintf("已切换至「%s」：纯键盘零变调键", transposeShort(bestTr)))
	} else {
		a.toast(fmt.Sprintf("已切换至「%s」：仅需 %d 次鼠标变调（左 %d / 中 %d / 右 %d）",
			transposeShort(bestTr), mods, plan.LowCount, plan.SharpCount, plan.HighCount))
	}
}

func (a *App) adjustSpeed(delta float64) {
	cur := math.Round((a.speed.Peek()+delta)*20.0) / 20.0
	if cur < 0.50 {
		cur = 0.50
	}
	if cur > 2.00 {
		cur = 2.00
	}
	a.speed.Set(cur)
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
		a.toast("当前没有可续播的断点")
	}
}

func (a *App) stopPlay() {
	a.Player.Stop(false, "已停止演奏")
}

func (a *App) stopAudition() {
	if a.auditionID.Peek() != "" || a.Audition.IsPlaying() {
		a.Audition.Stop()
		a.auditionID.Set("")
		a.auditionElapsed.Set(0)
		a.auditionTotal.Set(0)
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
	spd := a.speed.Peek()
	if spd <= 0 {
		spd = 0.75
	}
	a.selectedID.Set(song.ID)
	a.auditionID.Set(song.ID)
	a.auditionElapsed.Set(0)
	a.auditionTotal.Set(plan.TotalDurationSec / spd)

	c := a.ctx
	a.Audition.Start(
		plan.Notes,
		plan.TotalDurationSec,
		spd,
		func(el, tot float64) {
			if c != nil {
				c.Post(func() {
					if a.auditionID.Peek() == song.ID {
						a.auditionElapsed.Set(el)
						a.auditionTotal.Set(tot)
					}
				})
			}
		},
		func() {
			if c != nil {
				c.Post(func() {
					if a.auditionID.Peek() == song.ID {
						a.auditionID.Set("")
						a.auditionElapsed.Set(0)
						a.auditionTotal.Set(0)
					}
				})
			}
		},
	)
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

func (a *App) handleDroppedOrPickedPaths(paths []string, allowTrackPicker bool) {
	if len(paths) == 0 {
		return
	}
	// If user explicitly picked a single multi-track MIDI from Import view, show Track Picker!
	if allowTrackPicker && len(paths) == 1 {
		ext := strings.ToLower(filepath.Ext(paths[0]))
		if ext == ".mid" || ext == ".midi" {
			insp := core.InspectMidiFile(paths[0])
			if insp.OK && len(insp.Tracks) > 1 {
				inspCopy := insp
				a.midiInspect.Set(&inspCopy)
				a.activeTab.Set(TabImport)
				a.toast(fmt.Sprintf("检测到 %d 条音轨，可直接导入推荐轨或手动选择", len(insp.Tracks)))
				return
			}
		}
	}

	totalAdded := 0
	lastID := ""
	var lastMsg string
	for _, p := range paths {
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".mid" && ext != ".midi" && ext != ".txt" && ext != ".json" {
			lastMsg = "不支持的文件格式：" + filepath.Base(p)
			continue
		}
		out := a.Store.ImportFile(p)
		if out.OK {
			totalAdded += out.ImportedCount
			lastID = out.LastSongID
			lastMsg = out.Message
		} else {
			lastMsg = out.Message
		}
	}
	if totalAdded > 0 {
		a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
		if lastID != "" {
			a.selectedID.Set(lastID)
		}
		a.activeTab.Set(TabLibrary)
		if len(paths) > 1 {
			a.toast(fmt.Sprintf("已成功导入 %d 首曲目", totalAdded))
		} else {
			a.toast(lastMsg)
		}
	} else if lastMsg != "" {
		a.toast(lastMsg)
	}
}

func (a *App) importFilesDialog(allowTrackPicker bool) {
	win := a.win
	c := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   win,
			Title:    "导入 MIDI / 简谱曲谱",
			Multiple: !allowTrackPicker,
			Filters: []mygo.FileFilter{
				{Name: "支持的曲谱文件 (*.mid, *.midi, *.txt, *.json)", Extensions: []string{"mid", "midi", "txt", "json"}},
				{Name: "MIDI 文件 (*.mid, *.midi)", Extensions: []string{"mid", "midi"}},
				{Name: "简谱文本 / JSON (*.txt, *.json)", Extensions: []string{"txt", "json"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if c != nil {
			c.Post(func() {
				a.handleDroppedOrPickedPaths(paths, allowTrackPicker)
			})
		}
	}()
}

func (a *App) openRenameDialog(song core.Song) {
	a.renameID.Set(song.ID)
	a.renameDraft.Set(song.Title)
	a.renameOpen.Set(true)
}

func (a *App) deleteSongByID(song core.Song) {
	if a.auditionID.Peek() == song.ID {
		a.stopAudition()
	}
	if a.playSnap.Peek().SongID == song.ID {
		a.Player.Stop(false, "曲目已移除")
	}
	if a.Store.DeleteSong(song.ID) {
		a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
		if a.selectedID.Peek() == song.ID {
			if len(a.Store.Songs) > 0 {
				a.selectedID.Set(a.Store.Songs[0].ID)
			} else {
				a.selectedID.Set("")
			}
		}
		a.toast(fmt.Sprintf("已删除「%s」", song.Title))
	}
}

func (a *App) refreshSongsFolder() {
	added := a.Store.ScanSongsFolder()
	a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
	if added > 0 {
		a.selectedID.Set(a.Store.Songs[0].ID)
		a.toast(fmt.Sprintf("已从 data\\songs\\ 新增 %d 首曲目", added))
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

// View constructs the Kano 5-part minimalist desktop shell once on window mount.
func (a *App) View() {
	c := ui.Current()
	a.ctx = c
	a.applyThemes()

	// Ctrl+K global in-window shortcut for Kano Command Palette
	ui.Shortcut(ui.Ctrl, ui.KeyK, func() {
		a.cmdQuery.Set("")
		a.cmdOpen.Set(true)
	})

	// Wire engine callbacks onto UI main thread
	a.Player.SetCallbacks(
		func(snap core.PlaySnapshot) {
			c.Post(func() { a.playSnap.Set(snap) })
		},
		func(completed bool) {
			if completed {
				c.Post(func() {
					if a.loop.Peek() {
						if song, ok := a.selectedSongPeek(); ok {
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
		c.After(350*time.Millisecond, func() { c.Toast(notice) })
	}

	// Watch settings & persist automatically (including LastSongID & "auto" recommend transpose)
	ui.Watch(a.speed.Get, func(_, _ float64) { a.persistSettings() })
	ui.Watch(a.selectedID.Get, func(_, _ string) { a.persistSettings() })
	ui.Watch(a.halfStep.Get, func(_, _ bool) { a.persistSettings() })
	ui.Watch(a.loop.Get, func(_, _ bool) { a.persistSettings() })
	ui.Watch(a.transposeStr.Get, func(next, _ string) {
		if next == "auto" {
			if song, ok := a.selectedSongPeek(); ok {
				a.applyRecommendedTranspose(song)
			} else {
				a.transposeStr.Set("0")
			}
			return
		}
		a.persistSettings()
	})

	activePlan := ui.NewMemoFunc(func() core.RenderResult {
		song, ok := a.selectedSong()
		if !ok {
			return core.RenderResult{}
		}
		return core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Get()), a.halfStep.Get())
	}, nil)

	// 1. Outer Shell (#f3f3f5 light / #131315 dark) with global Drag-and-Drop import
	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colShell), s.Position(s.Relative)).
		OnFileDragOver(a.fileDragOver.Set).
		OnFileDrop(func(files []string) {
			a.fileDragOver.Set(false)
			a.handleDroppedOrPickedPaths(files, false)
		}).
		Children(func() {
			// 2. Frameless 44px TitleBar with centered 32px Ctrl+K command trigger
			a.buildTitleBar()

			// 3. Body: 58px Left Rail + Rounded Inner Workspace Canvas
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				a.buildNavRail()

				// 4. Rounded Inner Workspace Canvas (#ffffff / #212124, top-left radius 12px)
				ui.Column().Style(
					s.Grow(1),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.MinHeight(0),
					s.Background(colWorkspace),
					s.Radius(12, 0, 0, 0),
					s.BorderWidth(1, 0, 0, 1),
					s.BorderColor(colBorderLight),
					s.Overflow(s.Clip),
					s.Position(s.Relative),
				).Children(func() {
					// Dynamic Active Page View
					ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.DynamicOn(a.activeTab.Get, func(tab NavTab) {
							switch tab {
							case TabLibrary:
								a.buildLibraryView(activePlan)
							case TabImport:
								a.buildImportView()
							case TabDiag:
								a.buildDiagView()
							case TabResources:
								a.buildResourcesView()
							case TabSettings:
								a.buildSettingsView()
							}
						})
					})

					// Persistent Minimalist Player Dock (74px)
					a.buildPlayerDock(activePlan)

					// Subtle Kano File Drop Overlay while dragging files over window
					ui.Show(a.fileDragOver, func() {
						ui.Column().Style(
							s.Position(s.Absolute),
							s.Top(12), s.Right(12), s.Bottom(12), s.Left(12),
							s.Radius(14),
							s.Background(colWorkspace.Alpha(0.92)),
							s.BorderWidth(2),
							s.BorderStyle(s.Dashed),
							s.BorderColor(s.Palette.Accent),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Gap(8),
						).PassThrough(true).Children(func() {
							ui.Icon(svgNavImport).Style(s.Width(32), s.Height(32), s.TextColor(colTextBase))
							ui.Text("松开鼠标即可导入曲谱").Style(s.Font(fontDisplaySerif), s.FontSize(a.fsTitle), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
							ui.Text("支持 .mid / .midi / .txt / .json，导入后自动分析最顺手调性").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
						})
					})
				})
			})
		})

	// Modal overlays: Ctrl+K Command Palette & Minimal Song Rename Dialog
	a.buildCommandPalette()
	a.buildRenameDialog()
}

func (a *App) buildTitleBar() {
	utilBtn := s.Of(
		s.Width(32),
		s.Height(32),
		s.Radius(8),
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.TextColor(colTextSec),
		s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
		s.Pressed(s.Background(colPressed)),
		animMicro,
	)

	winCtrl := s.Of(
		s.Width(44),
		s.Height(kanoTitleBarH),
		s.Radius(0),
		s.Padding(0),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.TextColor(colTextSec),
		s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
		s.Pressed(s.Background(colPressed)),
		animMicro,
	)
	winClose := s.Of(
		winCtrl,
		s.Hover(s.Background(colDangerHover), s.TextColor(colWhite)),
		s.Pressed(s.Background(s.Hex("#c40e1d")), s.TextColor(colWhite)),
	)

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(kanoTitleBarH),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Padding(0, 0, 0, 16),
	).Children(func() {
		// Left draggable brand zone
		ui.Row().DragWindow().Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Gap(9),
		).Children(func() {
			ui.Icon(svgHarmonicaMark).Style(s.Width(19), s.Height(19), s.TextColor(colTextBase), s.NoShrink(true))
			ui.Text("52KouQing").Style(
				s.FontSize(a.fsBody),
				s.FontWeight(s.Semibold),
				s.LetterSpacing(-0.2),
				s.TextColor(colTextBase),
				s.NoWrap(true),
			)
		})

		// Center Kano 32px Ctrl+K command & search trigger pill
		ui.ButtonBase().
			Label("快捷搜索与命令 (Ctrl+K)").
			Tooltip("搜索曲目或执行快捷操作 (Ctrl+K)").
			Style(
				s.Width(368),
				s.Height(kanoControlXS),
				s.Padding(0, 8, 0, 12),
				s.Radius(8),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(colWorkspace),
				s.BorderWidth(1),
				s.BorderColor(colBorderCtrl),
				s.Cursor(s.CursorPointer),
				s.Hover(s.BorderColor(colBorderHover)),
				animMicro,
			).
			OnClick(func() {
				a.cmdQuery.Set("")
				a.cmdOpen.Set(true)
			}).
			Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Icon(svgSearch).Style(s.Width(14), s.Height(14), s.TextColor(colTextSec))
					ui.Text("搜索曲目、跳转或执行命令…").Style(
						s.FontSize(a.fsControl),
						s.FontWeight(s.Medium),
						s.TextColor(colTextMuted),
						s.NoWrap(true),
					)
				})
				ui.Text("Ctrl+K").Style(
					s.Font(fontMono),
					s.FontSize(a.fsCaption),
					s.FontWeight(s.Medium),
					s.TextColor(colTextSec),
					s.Background(colSubtle),
					s.BorderWidth(1),
					s.BorderColor(colBorderLight),
					s.Radius(5),
					s.Padding(1, 7),
					s.NoWrap(true),
				)
			})

		// Right draggable spacer + compact utility icons + WinUI window controls
		ui.Row().DragWindow().Style(s.Grow(1), s.Height(s.Fill))

		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Padding(0, 8, 0, 0)).Children(func() {
			ui.ButtonBase().
				Label("切换浅色/深色外观").
				Tooltip("切换浅色 / 深色外观").
				Style(utilBtn).
				OnClick(a.toggleTheme).
				Children(func() {
					ui.Show(a.darkTheme, func() {
						ui.Icon(svgSun).Style(s.Width(16), s.Height(16))
					}, func() {
						ui.Icon(svgMoon).Style(s.Width(16), s.Height(16))
					})
				})
		})

		// Flat Windows controls
		ui.ButtonBase().Label("最小化").Style(winCtrl).OnClick(func() {
			if a.win != nil {
				a.win.Minimize()
			}
		}).Children(func() {
			ui.Icon(svgMin).Style(s.Width(11), s.Height(11))
		})

		ui.ButtonBase().Label("最大化").MaximizeButton().Style(winCtrl).OnClick(func() {
			if a.win == nil {
				return
			}
			if a.win.IsMaximized() {
				a.win.Unmaximize()
			} else {
				a.win.Maximize()
			}
		}).Children(func() {
			ui.Icon(svgMax).Style(s.Width(10), s.Height(10))
		})

		ui.ButtonBase().Label("关闭").Style(winClose).OnClick(func() {
			if a.win != nil {
				a.win.Close()
			}
		}).Children(func() {
			ui.Icon(svgClose).Style(s.Width(10), s.Height(10))
		})
	})
}

func (a *App) buildNavRail() {
	isTab := ui.NewSelector(a.activeTab)

	railSlot := func(tab NavTab, icon *ui.SVG, tip string) {
		tileBase := s.Of(
			s.Width(40),
			s.Height(40),
			s.Radius(10),
			s.Padding(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Transparent),
			s.BorderWidth(1),
			s.BorderColor(s.Transparent),
			s.TextColor(colTextSec),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
			s.Pressed(s.Background(colPressed)),
			animMicro,
		)
		tileActive := s.Of(
			s.Background(colWorkspace),
			s.BorderColor(colBorderLight),
			s.TextColor(colTextBase),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.05)}),
			s.Hover(s.Background(colWorkspace), s.TextColor(colTextBase)),
		)

		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(44),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Position(s.Relative),
		).Children(func() {
			ui.Show(func() bool { return isTab.Is(tab) }, func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Top(13),
					s.Width(3),
					s.Height(18),
					s.Radius(0, 3, 3, 0),
					s.Background(s.Palette.Accent),
				)
			})

			ui.ButtonBase().
				Label(tip).
				Tooltip(tip).
				Style(tileBase, s.When(func() bool { return isTab.Is(tab) }, tileActive)).
				OnClick(func() {
					if tab == TabDiag {
						a.diagReport.Set(core.RunDiagnostics())
					}
					a.activeTab.Set(tab)
				}).
				Children(func() {
					ui.Icon(icon).Style(s.Width(19), s.Height(19))
				})
		})
	}

	ui.Column().Style(
		s.Width(kanoRailW),
		s.NoShrink(true),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Padding(8, 0, 14, 0),
		s.Gap(5),
	).Children(func() {
		railSlot(TabLibrary, svgNavLibrary, "曲库演奏")
		railSlot(TabImport, svgNavImport, "导入与粘贴简谱")
		railSlot(TabDiag, svgNavDiag, "环境诊断与自检")
		railSlot(TabResources, svgNavDiscover, "曲谱与开源资源")

		ui.Box().Style(s.Grow(1))

		railSlot(TabSettings, svgGear, "偏好设置")
	})
}

func (a *App) buildLibraryView(activePlan *ui.Memo[core.RenderResult]) {
	isSelected := ui.NewSelector(a.selectedID)
	isAuditioning := ui.NewSelector(a.auditionID)
	isFilter := ui.NewSelector(a.filterKind)

	type songRow struct {
		idx  int
		song core.Song
		plan core.RenderResult
	}

	visibleRows := ui.NewMemoFunc(func() []songRow {
		all := a.songs.Get()
		fk := a.filterKind.Get()
		tr := keyToTranspose(a.transposeStr.Get())
		hs := a.halfStep.Get()

		var out []songRow
		for _, sng := range all {
			plan := core.RenderSongPlan(sng, tr, hs)
			hasMods := plan.LowCount > 0 || plan.SharpCount > 0 || plan.HighCount > 0
			if fk == FilterKeyboardOnly && hasMods {
				continue
			}
			if fk == FilterWithModifiers && !hasMods {
				continue
			}
			out = append(out, songRow{idx: len(out), song: sng, plan: plan})
		}
		return out
	}, nil)

	pillTab := func(kind FilterKind, label string) {
		base := s.Of(
			s.Height(28),
			s.Padding(0, 13),
			s.Radius(7),
			s.FontSize(a.fsControl),
			s.FontWeight(s.Medium),
			s.Background(s.Transparent),
			s.TextColor(colTextSec),
			s.Cursor(s.CursorPointer),
			s.Hover(s.TextColor(colTextBase)),
			animMicro,
		)
		active := s.Of(
			s.Background(colWorkspace),
			s.TextColor(colTextBase),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.06)}),
		)
		ui.ButtonBase().
			Label(label).
			Style(base, s.When(func() bool { return isFilter.Is(kind) }, active)).
			OnClick(func() { a.filterKind.Set(kind) }).
			Children(func() { ui.Text(label).Style(s.NoWrap(true)) })
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(20, 26, 16, 26),
		s.Gap(15),
		animViewEnter,
	).Children(func() {
		// 1. Editorial Serif Hero Header (29 SemiBold) + Kano Status Pill
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(14)).Children(func() {
			ui.Column().Style(s.Gap(5), s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Text("三角洲口琴").Style(
					s.Font(fontDisplaySerif),
					s.FontSize(a.fsHero),
					s.FontWeight(s.Semibold),
					s.LetterSpacing(-0.4),
					s.TextColor(colTextBase),
				)
				ui.Text(func() string {
					song, ok := a.selectedSong()
					plan := activePlan.Get()
					if !ok {
						return "暂无曲目 · 拖拽 .mid / .txt 到窗口或点击右上角导入"
					}
					if !plan.OK {
						return "简谱提示：" + plan.Error
					}
					spd := a.speed.Get()
					if spd <= 0 {
						spd = 0.75
					}
					var mods []string
					if plan.LowCount > 0 {
						mods = append(mods, fmt.Sprintf("左键 %d", plan.LowCount))
					}
					if plan.SharpCount > 0 {
						mods = append(mods, fmt.Sprintf("中键 %d", plan.SharpCount))
					}
					if plan.HighCount > 0 {
						mods = append(mods, fmt.Sprintf("右键 %d", plan.HighCount))
					}
					modText := "纯键盘音阶"
					if len(mods) > 0 {
						modText = strings.Join(mods, " · ")
					}
					return fmt.Sprintf("%d 音符 · %s · %s%d · %d BPM · %s · %s",
						len(plan.Notes),
						core.FormatDurationMMSS(plan.TotalDurationSec/spd),
						song.Tonic, song.Octave, song.BPM,
						transposeShort(keyToTranspose(a.transposeStr.Get())),
						modText,
					)
				}).Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec), s.SingleLine(true))
			})

			// Compact Kano Status Pill
			ui.Row().
				Tooltip("自动按键可能违反游戏规则，请勿在对局中使用。本程序仅通过标准 SendInput 发键，不读写游戏内存。").
				Style(
					s.Align(s.Center),
					s.Gap(7),
					s.Height(30),
					s.Padding(0, 13),
					s.Radius(999),
					s.Background(colSubtle),
					s.BorderWidth(1),
					s.BorderColor(colBorderLight),
					s.NoShrink(true),
				).
				Children(func() {
					ui.Box().Style(
						s.Width(8), s.Height(8), s.Radius(999), s.NoShrink(true),
						s.Background(func() s.Color {
							if a.auditionID.Get() != "" {
								return colDotRunning
							}
							switch a.playSnap.Get().State {
							case core.StatePlaying:
								return colDotSuccess
							case core.StateCountdown, core.StatePaused:
								return colDotWarning
							default:
								if !a.hotkeysCfg.Get().Enabled {
									return colDotWarning
								}
								return colDotSuccess
							}
						}),
					)
					ui.Text(func() string {
						if a.auditionID.Get() != "" {
							return "钢琴试听中"
						}
						if a.dryRun.Get() {
							return "演练模式 · 不发键"
						}
						hk := a.hotkeysCfg.Get()
						switch a.playSnap.Get().State {
						case core.StatePlaying:
							return "演奏中 · 前台守卫"
						case core.StateCountdown:
							return fmt.Sprintf("倒计时 %ds", a.playSnap.Get().CountdownLeft)
						case core.StatePaused:
							return fmt.Sprintf("已设断点 · %s 续播", hk.Resume)
						default:
							if !hk.Enabled {
								return "就绪 · 热键已关"
							}
							return fmt.Sprintf("就绪 · %s 开始", hk.PlayPause)
						}
					}).Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextSec), s.NoWrap(true))
				})
		})

		// 2. Kano Section Bar: Pill Filter Segmented Control + Compact Tuning + Ink CTA
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Row().Style(
				s.Padding(3),
				s.Gap(2),
				s.Radius(10),
				s.Background(colInset),
				s.Align(s.Center),
			).Children(func() {
				pillTab(FilterAll, "全部")
				pillTab(FilterKeyboardOnly, "纯键盘")
				pillTab(FilterWithModifiers, "含变调")
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.SelectNamed(a.transposeStr, transposeKeys, transposeLabel).
					Label("调性移调").
					Style(s.Width(112), s.Height(kanoControlSM), s.FontSize(a.fsControl), s.FontWeight(s.Medium))

				halfPillBase := s.Of(
					s.Height(kanoControlSM),
					s.Padding(0, 12),
					s.Radius(8),
					s.FontSize(a.fsControl),
					s.FontWeight(s.Medium),
					s.Background(colSubtle),
					s.BorderWidth(1),
					s.BorderColor(colBorder),
					s.TextColor(colTextSec),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
					animMicro,
				)
				halfPillOn := s.Of(
					s.Background(colSelected),
					s.BorderColor(colBorderHover),
					s.TextColor(colTextBase),
				)
				ui.ButtonBase().
					Label("允许半音").
					Tooltip("勾选后允许使用鼠标中键演奏升半音 (#)").
					Style(halfPillBase, s.When(a.halfStep, halfPillOn)).
					OnClick(func() { a.halfStep.Set(!a.halfStep.Peek()) }).
					Children(func() {
						ui.Text(func() string {
							if a.halfStep.Get() {
								return "半音 · 开"
							}
							return "半音 · 关"
						}).Style(s.NoWrap(true))
					})

				ui.ButtonBase().
					Label("刷新曲库").
					Tooltip("扫描 data\\songs\\ 新增曲谱").
					Style(
						s.Width(kanoControlSM), s.Height(kanoControlSM), s.Radius(8),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(colSubtle), s.BorderWidth(1), s.BorderColor(colBorder),
						s.TextColor(colTextSec), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
						animMicro,
					).
					OnClick(a.refreshSongsFolder).
					Children(func() {
						ui.Icon(svgRefresh).Style(s.Width(15), s.Height(15))
					})

				ui.PrimaryButton("＋ 导入曲谱").
					Style(
						s.Height(kanoControlSM),
						s.Padding(0, 16),
						s.Radius(8),
						s.FontSize(a.fsControl),
						s.FontWeight(s.Medium),
						animMicro,
					).
					OnClick(func() { a.importFilesDialog(false) })
			})
		})

		// 3. Main Minimalist Track Container Card (14px radius, 45px calibrated rows, right-click menu + double-click audition)
		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Radius(14),
			s.BorderWidth(1),
			s.BorderColor(colBorderLight),
			s.Background(colWorkspace),
			s.Overflow(s.Clip),
		).Children(func() {
			// Table header (36px, >= 12.5 DIP Medium)
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(36),
				s.Padding(0, 16),
				s.Align(s.Center),
				s.Background(colSubtle),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(colBorderLight),
			).Children(func() {
				hdr := s.Of(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextSec))
				ui.Text("#").Style(hdr, s.Width(38))
				ui.Text("曲目名称").Style(hdr, s.Grow(1))
				ui.Text("调式 · BPM").Style(hdr, s.Width(108))
				ui.Text("变调键").Style(hdr, s.Width(148))
				ui.Text("时长").Style(hdr, s.Width(68), s.Padding(0, 10, 0, 0), s.TextAlign(s.End))
				ui.Text("试听").Style(hdr, s.Width(48), s.TextAlign(s.Center))
			})

			// Scrollable rows
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Show(func() bool { return len(visibleRows.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(44, 16), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Text("当前筛选下暂无曲目").Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextSec))
						ui.Text("切换上方筛选条件，拖拽 .mid/.txt 到窗口，或按 Ctrl+K 搜索。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
					})
				}, func() {
					ui.For(visibleRows, func(r songRow) string { return r.song.ID }, func(r songRow) {
						song := r.song
						plan := r.plan

						rowPlain := s.Of(
							s.Width(s.Fill),
							s.Height(a.rowHeight),
							s.Padding(0, 16),
							s.Align(s.Center),
							s.Position(s.Relative),
							s.Background(colWorkspace),
							s.BorderWidth(0, 0, 1, 0),
							s.BorderColor(colBorderLight),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(colHover)),
							animMicro,
						)
						rowSel := s.Of(
							s.Background(colSelected),
							s.Hover(s.Background(colSelected)),
						)

						ui.Row().
							Style(rowPlain, s.When(func() bool { return isSelected.Is(song.ID) }, rowSel)).
							OnClick(func() { a.selectedID.Set(song.ID) }).
							OnPointer(func(ev ui.PointerEvent) {
								if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
									a.toggleAuditionSong(song)
								}
							}).
							ContextMenu(func(m *ui.Menu) {
								audLabel := "钢琴试听"
								if a.auditionID.Peek() == song.ID {
									audLabel = "停止试听"
								}
								m.Item(audLabel).OnClick(func() { a.toggleAuditionSong(song) })
								m.Item("推荐最顺手移调").OnClick(func() {
									a.selectedID.Set(song.ID)
									a.applyRecommendedTranspose(song)
								})
								m.Separator()
								m.Item("重命名曲目…").OnClick(func() { a.openRenameDialog(song) })
								m.Item("复制简谱到剪贴板").OnClick(func() {
									if a.ctx != nil {
										a.ctx.WriteClipboard(song.Score)
										a.toast("已复制「" + song.Title + "」简谱")
									}
								})
								if song.SourcePath != "" {
									m.Item("在资源管理器中显示").OnClick(func() {
										_ = mygo.Shell.RevealItem(song.SourcePath)
									})
								}
								m.Separator()
								m.Item("删除曲目").Danger().OnClick(func() { a.deleteSongByID(song) })
							}).
							Children(func() {
								ui.Show(func() bool { return isSelected.Is(song.ID) }, func() {
									ui.Box().Style(
										s.Position(s.Absolute),
										s.Left(0),
										s.Top(a.rowIndicatorTop),
										s.Width(3),
										s.Height(22),
										s.Radius(0, 3, 3, 0),
										s.Background(s.Palette.Accent),
									)
								})

								ui.Text(fmt.Sprintf("%02d", r.idx+1)).Style(
									s.Width(38),
									s.Font(fontMono),
									s.FontSize(a.fsCaption),
									s.FontWeight(s.Medium),
									s.TextColor(colTextMuted),
									s.When(func() bool { return isSelected.Is(song.ID) }, s.TextColor(colTextBase), s.FontWeight(s.Semibold)),
								)

								ui.Text(song.Title).Style(
									s.Grow(1),
									s.MinWidth(0),
									s.SingleLine(true),
									s.FontSize(a.fsBody),
									s.FontWeight(s.Medium),
									s.TextColor(colTextBase),
									s.Padding(0, 12, 0, 0),
									s.When(func() bool { return isSelected.Is(song.ID) }, s.FontWeight(s.Semibold)),
								)

								ui.Text(fmt.Sprintf("%s%d · %d", song.Tonic, song.Octave, song.BPM)).Style(
									s.Width(108),
									s.Font(fontMono),
									s.FontSize(a.fsCaption),
									s.TextColor(colTextSec),
									s.NoWrap(true),
								)

								ui.Row().Style(s.Width(148), s.Gap(5), s.Align(s.Center)).Children(func() {
									tag := s.Of(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.Padding(2, 7), s.Radius(5), s.NoWrap(true))
									if !plan.OK {
										ui.Text("需调音").Style(tag, s.Background(colTagSharpBg), s.TextColor(colTagSharpFg))
									} else if plan.LowCount == 0 && plan.SharpCount == 0 && plan.HighCount == 0 {
										ui.Text("纯键盘").Style(tag, s.Background(colSubtle), s.TextColor(colTextSec))
									} else {
										if plan.LowCount > 0 {
											ui.Text("左↓").Style(tag, s.Background(colTagLowBg), s.TextColor(colTagLowFg))
										}
										if plan.SharpCount > 0 {
											ui.Text("中#").Style(tag, s.Background(colTagSharpBg), s.TextColor(colTagSharpFg))
										}
										if plan.HighCount > 0 {
											ui.Text("右↑").Style(tag, s.Background(colTagHighBg), s.TextColor(colTagHighFg))
										}
									}
								})

								ui.Text(func() string {
									if !plan.OK {
										return "--:--"
									}
									spd := a.speed.Get()
									if spd <= 0 {
										spd = 0.75
									}
									return core.FormatDurationMMSS(plan.TotalDurationSec / spd)
								}).Style(
									s.Width(68),
									s.Padding(0, 10, 0, 0),
									s.Font(fontMono),
									s.FontSize(a.fsCaption),
									s.TextColor(colTextSec),
									s.TextAlign(s.End),
								)

								ui.Row().Style(s.Width(48), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
									audBase := s.Of(
										s.Width(30), s.Height(30), s.Radius(8), s.Padding(0),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(s.Transparent), s.TextColor(colTextSec),
										s.Hover(s.Background(colInset), s.TextColor(colTextBase)),
										animMicro,
									)
									audOn := s.Of(
										s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
										s.Hover(s.Background(s.Palette.AccentHover), s.TextColor(s.Palette.AccentText)),
									)
									ui.ButtonBase().
										Label("钢琴试听").
										Tooltip("原声大钢琴试听（双击曲目行也可快速试听）").
										Style(audBase, s.When(func() bool { return isAuditioning.Is(song.ID) }, audOn)).
										OnClick(func() { a.toggleAuditionSong(song) }).
										Children(func() {
											ui.Icon(svgSpeaker).Style(s.Width(15), s.Height(15))
										})
								})
							})
					})
				})
			})
		})

		// 4. Kano Signature 3-Column Horizontal Utility Cards
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.NoShrink(true)).Children(func() {
			a.kanoActionCard(svgKeyboard, "口琴键位", "Z X C V B N M , · 右键曲目可管理", func() {
				a.activeTab.Set(TabResources)
			})
			a.kanoActionCardDynamic(svgCommand, "全局热键", func() string {
				hk := a.hotkeysCfg.Get()
				if !hk.Enabled {
					return "全局热键已停用 · 点击开启"
				}
				return fmt.Sprintf("%s 开始/暂停 · %s 续播 · %s 急停", hk.PlayPause, hk.Resume, hk.Stop)
			}, func() {
				a.activeTab.Set(TabSettings)
			})
			a.kanoActionCard(svgFolder, "便携曲谱目录", "支持直接拖拽 .mid / .txt 到窗口导入", a.openSongsFolder)
		})
	})
}

func (a *App) kanoActionCard(icon *ui.SVG, title, subtitle string, onClick func()) {
	a.kanoActionCardDynamic(icon, title, func() string { return subtitle }, onClick)
}

func (a *App) kanoActionCardDynamic(icon *ui.SVG, title string, subtitleFn func() string, onClick func()) {
	ui.Row().
		Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Padding(12, 14),
			s.Radius(13),
			s.Gap(12),
			s.Align(s.Center),
			s.Background(colWorkspace),
			s.BorderWidth(1),
			s.BorderColor(colBorderLight),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(colSubtle), s.BorderColor(colBorderHover)),
			animCard,
		).
		OnClick(onClick).
		Children(func() {
			ui.Box().Style(
				s.Width(34), s.Height(34), s.NoShrink(true),
				s.Radius(9), s.Background(colSubtle),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(colTextSec),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(16), s.Height(16))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(title).Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase), s.SingleLine(true))
				ui.Text(subtitleFn).Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted), s.SingleLine(true))
			})
			ui.Icon(svgChevronRight).Style(s.Width(15), s.Height(15), s.TextColor(colTextMuted), s.NoShrink(true))
		})
}

func (a *App) buildImportView() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(22, 26, 18, 26),
		s.Gap(14),
		animViewEnter,
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Gap(5)).Children(func() {
				ui.Text("导入与简谱工作台").Style(
					s.Font(fontDisplaySerif), s.FontSize(a.fsHero), s.FontWeight(s.Semibold),
					s.LetterSpacing(-0.4), s.TextColor(colTextBase),
				)
				ui.Text("支持多音轨 MIDI 智能选轨与自动调性优化、直接拖拽导入、简谱文本及 JSON。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Button("挑选多音轨 MIDI…").Style(
					s.Height(kanoControlSM), s.Padding(0, 14), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium),
				).OnClick(func() { a.importFilesDialog(true) })
				ui.PrimaryButton("选择本地文件…").Style(
					s.Height(kanoControlSM), s.Padding(0, 16), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium),
				).OnClick(func() { a.importFilesDialog(false) })
			})
		})

		// Multi-track MIDI selector card (appears automatically when inspecting a multi-track .mid)
		ui.Dynamic(func() {
			insp := a.midiInspect.Get()
			if insp == nil || !insp.OK {
				return
			}
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(14, 16),
				s.Gap(10),
				s.Radius(14),
				s.Background(colSubtle),
				s.BorderWidth(1),
				s.BorderColor(colBorder),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Column().Style(s.Gap(2)).Children(func() {
						ui.Text(fmt.Sprintf("多音轨 MIDI 选轨：%s", insp.Title)).Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
						ui.Text(fmt.Sprintf("自动推荐：音轨 #%d（%s）· 点击任意音轨即可按最优调性导入", insp.AutoTrack, insp.AutoReason)).Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
					})
					ui.Button("收起").Style(s.Height(kanoControlXS), s.FontSize(a.fsCaption)).OnClick(func() { a.midiInspect.Set(nil) })
				})

				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(150)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						for _, tr := range insp.Tracks {
							tr := tr
							if tr.NoteCount == 0 {
								continue
							}
							name := tr.Name
							if name == "" {
								name = fmt.Sprintf("音轨 %d", tr.Index)
							}
							ui.Row().Style(
								s.Width(s.Fill), s.Padding(8, 12), s.Radius(9),
								s.Align(s.Center), s.Justify(s.SpaceBetween),
								s.Background(colWorkspace), s.BorderWidth(1), s.BorderColor(colBorderLight),
								s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(colBorderHover)),
								animMicro,
							).OnClick(func() {
								out := a.Store.ImportMidiTrack(insp.Path, tr.Index)
								if out.OK {
									a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
									if out.LastSongID != "" {
										a.selectedID.Set(out.LastSongID)
									}
									a.midiInspect.Set(nil)
									a.activeTab.Set(TabLibrary)
								}
								a.toast(out.Message)
							}).Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
									ui.Text(fmt.Sprintf("#%d", tr.Index)).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
									ui.Text(name).Style(s.FontSize(a.fsControl), s.FontWeight(s.Medium), s.TextColor(colTextBase))
									if tr.Recommended {
										ui.Text("推荐").Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.Padding(1, 7), s.Radius(999), s.Background(colTagHighBg), s.TextColor(colTagHighFg))
									}
								})
								ui.Text(fmt.Sprintf("%d 音符 · %s–%s", tr.NoteCount, core.MidiPitchName(tr.PitchMin), core.MidiPitchName(tr.PitchMax))).Style(
									s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec),
								)
							})
						}
					})
				})
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			a.kanoActionCard(svgFolder, "打开便携曲谱目录", a.Store.SongsDir(), a.openSongsFolder)
			a.kanoActionCard(svgRefresh, "扫描目录新增文件", "立即检测 data\\songs\\ 中新放入的曲谱", a.refreshSongsFolder)
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Padding(18),
			s.Gap(12),
			s.Radius(14),
			s.Background(colWorkspace),
			s.BorderWidth(1),
			s.BorderColor(colBorderLight),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("粘贴简谱或 JSON").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Button("填入示例《兰亭序片段》").Style(s.Height(kanoControlXS), s.FontSize(a.fsControl), s.FontWeight(s.Medium)).OnClick(func() {
						a.pasteText.Set("// 兰亭序片段 · 92 BPM\n" +
							"6 ^1 ^2 ^3 | ^2:1.5 ^1:0.5 6:2 | 5 6 ^1 ^2 | ^1:1.5 6:0.5 5:2\n" +
							"3 5 6 ^1 | 6:1.5 5:0.5 3:2 | 2 3 5 6 | 5:2 0:2")
						a.pasteErr.Set("")
					})
					ui.Button("清空").Style(s.Height(kanoControlXS), s.FontSize(a.fsControl), s.FontWeight(s.Medium)).OnClick(func() {
						a.pasteText.Set("")
						a.pasteErr.Set("")
					})
				})
			})

			ui.TextArea(a.pasteText).
				Placeholder("// 曲名 · 110 BPM\n1 1 5 5 | 6 6 5:2 | 4 4 3 3 | 2 2 1:2\n支持 _1(低八度) ^1(高八度) #4(升半音) 0(休止) :0.5/:1/3(拍数)，或直接粘贴 JSON。").
				Label("简谱编辑区").
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(110), s.Font(fontMono), s.FontSize(a.fsControl))

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(a.pasteErr).Style(s.FontSize(a.fsCaption), s.TextColor(colDotDanger))
				ui.PrimaryButton("验证并导入曲库").Style(
					s.Height(kanoControlSM), s.Padding(0, 18), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium),
				).OnClick(func() {
					out := a.Store.ImportTextOrJSON([]byte(a.pasteText.Peek()), "")
					if !out.OK {
						a.pasteErr.Set(out.Message)
						return
					}
					a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
					if out.LastSongID != "" {
						a.selectedID.Set(out.LastSongID)
					}
					a.pasteText.Set("")
					a.pasteErr.Set("")
					a.activeTab.Set(TabLibrary)
					a.toast(out.Message)
				})
			})
		})
	})
}

func (a *App) buildDiagView() {
	metricCard := func(label string, valFn func() string) {
		ui.Column().Style(
			s.Grow(1), s.MinWidth(0),
			s.Padding(14, 16), s.Gap(5), s.Radius(12),
			s.Background(colSubtle), s.BorderWidth(1), s.BorderColor(colBorderLight),
		).Children(func() {
			ui.Text(label).Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextMuted))
			ui.Text(valFn).Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase), s.SingleLine(true))
		})
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(22, 26, 18, 26),
		s.Gap(16),
		animViewEnter,
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Column().Style(s.Gap(5)).Children(func() {
				ui.Text("环境诊断").Style(
					s.Font(fontDisplaySerif), s.FontSize(a.fsHero), s.FontWeight(s.Semibold),
					s.LetterSpacing(-0.4), s.TextColor(colTextBase),
				)
				ui.Text("检查硬件扫描码、Windows UIPI 权限层级与 SendInput 实时环回链路。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
			})
			ui.Button("刷新检测").Style(s.Height(kanoControlSM), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium)).OnClick(func() {
				a.diagReport.Set(core.RunDiagnostics())
				a.toast("诊断状态已更新")
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				metricCard("渲染引擎", func() string { return "Direct3D 11 原生 GPU UI（Per-Monitor V2 DPI）" })
				metricCard("音阶扫描码 (Z.. ,)", func() string { return a.diagReport.Get().ScanCodeDetail })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				metricCard("进程完整性 (UIPI)", func() string { return a.diagReport.Get().SelfIntegrityLabel })
				metricCard("便携数据目录", func() string { return a.Store.DataDir })
			})
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Padding(18),
			s.Gap(12),
			s.Radius(14),
			s.Background(colWorkspace),
			s.BorderWidth(1),
			s.BorderColor(colBorderLight),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(3)).Children(func() {
					ui.Text("SendInput 环回自检").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
					ui.Text("验证鼠标提前 8/12ms、同键防吞 30ms 与 Z / , 的按下释放零残留回环。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
				})
				ui.PrimaryButton(func() string {
					if a.selftestBusy.Get() {
						return "自检执行中…"
					}
					return "运行环回自检"
				}).Disabled(a.selftestBusy).Style(
					s.Height(kanoControlSM), s.Padding(0, 16), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium),
				).OnClick(func() {
					a.selftestBusy.Set(true)
					a.selftestLog.Set("正在执行 SendInput → GetAsyncKeyState 环回验证…")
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
			})

			ui.ScrollView().Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(88),
				s.Padding(14, 16), s.Radius(10),
				s.Background(colSubtle), s.BorderWidth(1), s.BorderColor(colBorderLight),
			).Children(func() {
				ui.Text(a.selftestLog).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.LineHeight(1.6), s.TextColor(colTextBase))
			})
		})
	})
}

func (a *App) buildResourcesView() {
	resCard := s.Of(
		s.Width(s.Fill),
		s.Padding(18),
		s.Gap(16),
		s.Radius(14),
		s.Align(s.Center),
		s.Background(colWorkspace),
		s.BorderWidth(1),
		s.BorderColor(colBorderLight),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSubtle), s.BorderColor(colBorderHover)),
		animCard,
	)

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(22, 26, 18, 26),
		s.Gap(16),
		animViewEnter,
	).Children(func() {
		ui.Column().Style(s.Gap(5)).Children(func() {
			ui.Text("曲谱与开源资源").Style(
				s.Font(fontDisplaySerif), s.FontSize(a.fsHero), s.FontWeight(s.Semibold),
				s.LetterSpacing(-0.4), s.TextColor(colTextBase),
			)
			ui.Text("点击下方卡片将调用系统默认浏览器访问，本程序自身保持纯本地运行，零后台联网。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
		})

		ui.Row().Style(resCard).OnClick(func() {
			_ = mygo.Shell.OpenExternal(urlMidiShow)
		}).Children(func() {
			ui.Box().Style(
				s.Width(54), s.Height(54), s.NoShrink(true),
				s.Radius(12), s.Background(colMidiTileBg),
				s.BorderWidth(1), s.BorderColor(colBorderLight),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Image(svgMidiShow).Style(s.Width(38), s.Height(30))
			})

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text("MidiShow 曲谱站").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
					ui.Text("海量 MIDI").Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.Padding(2, 8), s.Radius(999), s.Background(colSubtle), s.TextColor(colTextSec))
				})
				ui.Text("查找流行、游戏、动漫与纯音乐 MIDI 乐谱素材，下载后直接拖入窗口即可自动分析调性入库。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
				ui.Text(urlMidiShow).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
			})

			ui.PrimaryButton("").Label("前往 MidiShow").Style(
				s.Height(kanoControlSM), s.Padding(0, 16), s.Radius(8), s.Gap(6), s.NoShrink(true),
			).OnClick(func() {
				_ = mygo.Shell.OpenExternal(urlMidiShow)
			}).Children(func() {
				ui.Text("前往访问").Style(s.FontSize(a.fsControl), s.FontWeight(s.Medium), s.NoWrap(true))
				ui.Icon(svgExtLink).Style(s.Width(13), s.Height(13))
			})
		})

		ui.Row().Style(resCard).OnClick(func() {
			_ = mygo.Shell.OpenExternal(urlGitHub)
		}).Children(func() {
			ui.Box().Style(
				s.Width(54), s.Height(54), s.NoShrink(true),
				s.Radius(12), s.Background(colGitHubTileBg),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(colWhite),
			).Children(func() {
				ui.Icon(svgGitHub).Style(s.Width(28), s.Height(28))
			})

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text("52KouQing 开源仓库").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
					ui.Text("GitHub").Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.Padding(2, 8), s.Radius(999), s.Background(colSubtle), s.TextColor(colTextSec))
				})
				ui.Text("查看最新便携绿色版发布、完整简谱语法手册，或提交 Issue 反馈问题与建议。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
				ui.Text(urlGitHub).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
			})

			ui.Button("").Label("打开 GitHub").Style(
				s.Height(kanoControlSM), s.Padding(0, 16), s.Radius(8), s.Gap(6), s.NoShrink(true),
			).OnClick(func() {
				_ = mygo.Shell.OpenExternal(urlGitHub)
			}).Children(func() {
				ui.Text("打开仓库").Style(s.FontSize(a.fsControl), s.FontWeight(s.Medium), s.NoWrap(true))
				ui.Icon(svgExtLink).Style(s.Width(13), s.Height(13))
			})
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(16, 18),
			s.Gap(10),
			s.Radius(14),
			s.Background(colSubtle),
			s.BorderWidth(1),
			s.BorderColor(colBorderLight),
		).Children(func() {
			ui.Text("三角洲口琴键位与简谱速查").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
			ui.Row().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
					ui.Text("音阶 1–7 / ^1  →  Z X C V B N M ,").Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec))
					ui.Text("鼠标变调键    →  左键降八度 · 中键升半音 · 右键升八度").Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec))
				})
				ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
					ui.Text("简谱修饰符    →  _低八度  ^高八度  #升半音  0休止").Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec))
					ui.Text("拍数后缀      →  :2 两拍  :1/2 半拍  :1/3 三连音  | 小节线").Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec))
				})
			})
		})
	})
}

func (a *App) buildSettingsView() {
	curHK := a.hotkeysCfg.Peek()
	draftPlay := ui.NewSignal(curHK.PlayPause)
	draftResume := ui.NewSignal(curHK.Resume)
	draftStop := ui.NewSignal(curHK.Stop)
	draftHKEnabled := ui.NewSignal(curHK.Enabled)
	draftCountdown := ui.NewSignal(float64(a.countdownSec.Peek()))
	draftDryRun := ui.NewSignal(a.dryRun.Peek())
	draftFilter := ui.NewSignal(a.windowFilter.Peek())
	isAccent := ui.NewSelector(a.accentPreset)

	applyHotkeysAndGuards := func() {
		cand := core.HotkeyConfig{
			PlayPause: draftPlay.Peek(),
			Resume:    draftResume.Peek(),
			Stop:      draftStop.Peek(),
			Enabled:   draftHKEnabled.Peek(),
		}
		if v := core.ValidateHotkeyConfig(cand); !v.OK {
			a.settingsErr.Set(v.Error)
			return
		}
		a.settingsErr.Set("")
		a.hotkeysCfg.Set(cand)
		a.countdownSec.Set(int(math.Round(draftCountdown.Peek())))
		a.dryRun.Set(draftDryRun.Peek())
		a.windowFilter.Set(strings.TrimSpace(draftFilter.Peek()))
		a.Hotkeys.Reconfigure(cand)
		a.persistSettings()
		a.toast("偏好设置已保存")
	}

	sectionCard := s.Of(
		s.Width(s.Fill),
		s.Padding(18),
		s.Gap(14),
		s.Radius(14),
		s.Background(colWorkspace),
		s.BorderWidth(1),
		s.BorderColor(colBorderLight),
	)

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(22, 26, 24, 26), s.Gap(16), animViewEnter).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(5)).Children(func() {
					ui.Text("偏好设置").Style(
						s.Font(fontDisplaySerif), s.FontSize(a.fsHero), s.FontWeight(s.Semibold),
						s.LetterSpacing(-0.4), s.TextColor(colTextBase),
					)
					ui.Text("自定义外观主题、字号密度、全局非独占热键与前台演奏守卫参数。").Style(s.FontSize(a.fsCaption), s.TextColor(colTextSec))
				})
				ui.Row().Style(s.Gap(8)).Children(func() {
					ui.Button("恢复默认").Style(
						s.Height(kanoControlSM), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium),
					).OnClick(func() {
						def := core.DefaultHotkeyConfig()
						draftPlay.Set(def.PlayPause)
						draftResume.Set(def.Resume)
						draftStop.Set(def.Stop)
						draftHKEnabled.Set(def.Enabled)
						draftCountdown.Set(3)
						draftDryRun.Set(false)
						draftFilter.Set("")
						a.setUIScale(1.0)
						a.setAccent("mono")
						applyHotkeysAndGuards()
					})
					ui.PrimaryButton("保存更改").Style(
						s.Height(kanoControlSM), s.Padding(0, 16), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium),
					).OnClick(applyHotkeysAndGuards)
				})
			})

			ui.Show(func() bool { return a.settingsErr.Get() != "" }, func() {
				ui.Text(a.settingsErr).Style(s.FontSize(a.fsControl), s.TextColor(colDotDanger))
			})

			ui.Column().Style(sectionCard).Children(func() {
				ui.Text("外观与清晰度").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
					ui.Column().Style(s.Gap(3)).Children(func() {
						ui.Text("明暗外观").Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))
						ui.Text("中性 Zinc 分层灰阶表面，默认极简浅色，支持一键切换护眼深色").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
					})
					ui.Button(func() string {
						if a.darkTheme.Get() {
							return "当前：深色模式（点击切换浅色）"
						}
						return "当前：浅色模式（点击切换深色）"
					}).Style(s.Height(kanoControlSM), s.Radius(8), s.FontSize(a.fsControl), s.FontWeight(s.Medium)).OnClick(a.toggleTheme)
				})

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(colBorderLight))

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
					ui.Column().Style(s.Gap(3)).Children(func() {
						ui.Text("强调色风格").Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))
						ui.Text("保留纯灰中性背景，仅改变主按钮与导航激活指示条").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
					})
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						for _, opt := range accentOptions {
							opt := opt
							chipBase := s.Of(
								s.Height(30), s.Padding(0, 11), s.Radius(999), s.Gap(6),
								s.Align(s.Center), s.Background(colSubtle),
								s.BorderWidth(1), s.BorderColor(colBorderLight),
								s.TextColor(colTextSec), s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.Cursor(s.CursorPointer),
								s.Hover(s.BorderColor(colBorderHover), s.TextColor(colTextBase)),
								animMicro,
							)
							chipActive := s.Of(
								s.Background(colSelected), s.BorderColor(colTextBase),
								s.TextColor(colTextBase), s.FontWeight(s.Semibold),
							)
							ui.ButtonBase().
								Label(opt.Name).
								Style(chipBase, s.When(func() bool { return isAccent.Is(opt.ID) }, chipActive)).
								OnClick(func() { a.setAccent(opt.ID) }).
								Children(func() {
									ui.Box().Style(s.Width(9), s.Height(9), s.Radius(999), s.Background(opt.Swatch))
									ui.Text(opt.Name).Style(s.NoWrap(true))
								})
						}
					})
				})

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(colBorderLight))

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
					ui.Column().Style(s.Gap(3)).Children(func() {
						ui.Text("界面缩放 / 字号密度").Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))
						ui.Text("针对 1K / 2K / 4K 屏幕随时微调全局字号与列表行高（默认 100%）").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
					})
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						for _, opt := range uiScaleOptions {
							opt := opt
							chipBase := s.Of(
								s.Height(30), s.Padding(0, 12), s.Radius(999),
								s.Align(s.Center), s.Background(colSubtle),
								s.BorderWidth(1), s.BorderColor(colBorderLight),
								s.TextColor(colTextSec), s.Font(fontMono), s.FontSize(a.fsCaption), s.FontWeight(s.Medium),
								s.Cursor(s.CursorPointer),
								s.Hover(s.BorderColor(colBorderHover), s.TextColor(colTextBase)),
								animMicro,
							)
							chipActive := s.Of(
								s.Background(colSelected), s.BorderColor(colTextBase),
								s.TextColor(colTextBase), s.FontWeight(s.Semibold),
							)
							ui.ButtonBase().
								Label("界面缩放 " + opt.Label).
								Style(chipBase, s.When(func() bool { return math.Abs(a.uiScale.Get()-opt.Value) < 0.01 }, chipActive)).
								OnClick(func() { a.setUIScale(opt.Value) }).
								Children(func() {
									ui.Text(opt.Label).Style(s.NoWrap(true))
								})
						}
					})
				})
			})

			ui.Column().Style(sectionCard).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Column().Style(s.Gap(3)).Children(func() {
						ui.Text("全局热键").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
						ui.Text("采用非独占 GetAsyncKeyState 轮询，不拦截或抢占游戏自身按键").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
					})
					ui.Switch(draftHKEnabled, "").Label("启用全局热键")
				})

				hkNames := core.SupportedHotkeyNames()
				ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					hkCol := func(label string, sig *ui.Signal[string]) {
						ui.Column().Style(s.Grow(1), s.Gap(6)).Children(func() {
							ui.Text(label).Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextSec))
							ui.Select(sig, hkNames).Label(label).Style(s.Width(s.Fill), s.Height(kanoControlSM), s.FontSize(a.fsControl), s.FontWeight(s.Medium))
						})
					}
					hkCol("开始 / 暂停", draftPlay)
					hkCol("断点继续", draftResume)
					hkCol("紧急停止", draftStop)
				})
			})

			ui.Column().Style(sectionCard).Children(func() {
				ui.Text("演奏守卫与安全").Style(s.FontSize(a.fsBody), s.FontWeight(s.Semibold), s.TextColor(colTextBase))

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("按钮启动倒计时（秒）").Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))
					n := ui.NumberInput(draftCountdown, 0, 10, 1).Label("倒计时秒数")
					n.Input().Style(s.Width(64), s.Height(kanoControlXS), s.FontSize(a.fsControl))
				})

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Column().Style(s.Gap(3)).Children(func() {
						ui.Text("演练模式（不发键）").Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))
						ui.Text("仅模拟演奏进度条与守卫流程，不向系统注入任何键盘鼠标事件").Style(s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
					})
					ui.Switch(draftDryRun, "").Label("演练模式")
				})

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
					ui.Text("目标窗口关键词（可选）").Style(s.Width(176), s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))
					ui.TextInput(draftFilter).Placeholder("留空不限，例如：三角洲").Label("目标窗口关键词").Style(s.Grow(1), s.Height(kanoControlSM), s.FontSize(a.fsControl))
				})
			})

			ui.Text("风险提示：自动按键和鼠标输入可能违反游戏规则并导致封禁，请自行承担风险，切勿在对局中使用。仅通过标准 SendInput 发键，不上传内容，也不读写游戏内存。").Style(
				s.FontSize(a.fsCaption),
				s.TextColor(colTextMuted),
				s.LineHeight(1.55),
			)
		})
	})
}

func (a *App) buildPlayerDock(activePlan *ui.Memo[core.RenderResult]) {
	iconBtn := s.Of(
		s.Width(30), s.Height(30), s.Radius(8), s.Padding(0),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.TextColor(colTextSec),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
		s.Pressed(s.Background(colPressed)),
		animMicro,
	)

	pillCtrl := s.Of(
		s.Height(kanoControlSM), s.Padding(0, 12), s.Radius(8), s.Gap(6),
		s.FontSize(a.fsControl), s.FontWeight(s.Medium),
		s.Background(colSubtle), s.BorderWidth(1), s.BorderColor(colBorder),
		s.TextColor(colTextBase), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colHover), s.BorderColor(colBorderHover)),
		animMicro,
	)

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(kanoPlayerBarH),
		s.NoShrink(true),
		s.Padding(0, 22),
		s.Gap(18),
		s.Align(s.Center),
		s.Background(colWorkspace),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(colBorderLight),
	).Children(func() {
		// Left: Minimal track identity + live status
		ui.Row().Style(s.Width(248), s.NoShrink(true), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Box().Style(
				s.Width(40), s.Height(40), s.NoShrink(true),
				s.Radius(10), s.Background(colSubtle),
				s.BorderWidth(1), s.BorderColor(colBorderLight),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(colTextBase),
			).Children(func() {
				ui.Icon(svgNavLibrary).Style(s.Width(18), s.Height(18))
			})

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(func() string {
					if song, ok := a.selectedSong(); ok {
						return song.Title
					}
					return "未选择曲目"
				}).Style(s.SingleLine(true), s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.TextColor(colTextBase))

				ui.Text(func() string {
					if a.auditionID.Get() != "" {
						return "大钢琴试听中…"
					}
					return a.playSnap.Get().StatusMessage
				}).Style(s.SingleLine(true), s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
			})
		})

		// Center: Tactile Monochrome Transport + Clickable Chorus-Breakpoint Scrubber
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.ButtonBase().Label("上一首").Tooltip("上一首").Style(iconBtn).OnClick(func() { a.stepSong(-1) }).Children(func() {
					ui.Icon(svgPrev).Style(s.Width(14), s.Height(14))
				})

				ui.PrimaryButton("").
					Label("开始或暂停演奏").
					Style(s.Height(kanoControlSM), s.Padding(0, 18), s.Radius(999), s.Gap(7), s.FontSize(a.fsControl), s.FontWeight(s.Medium), animMicro).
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
								ui.Text(fmt.Sprintf("暂停 · %s", hk.PlayPause)).Style(s.NoWrap(true))
							case core.StateCountdown:
								ui.Icon(svgStop).Style(s.Width(12), s.Height(12))
								ui.Text(fmt.Sprintf("取消倒计时 %ds", snap.CountdownLeft)).Style(s.NoWrap(true))
							case core.StatePaused:
								ui.Icon(svgPlay).Style(s.Width(13), s.Height(13))
								ui.Text(fmt.Sprintf("续播 · %s", hk.Resume)).Style(s.NoWrap(true))
							default:
								ui.Icon(svgPlay).Style(s.Width(13), s.Height(13))
								if cd > 0 {
									ui.Text(fmt.Sprintf("开始演奏 · %ds", cd)).Style(s.NoWrap(true))
								} else {
									ui.Text("开始演奏").Style(s.NoWrap(true))
								}
							}
						})
					})

				ui.ButtonBase().
					Label("停止演奏").
					Tooltip("紧急停止 (F10)").
					Disabled(func() bool {
						snap := a.playSnap.Get()
						return snap.State == core.StateIdle && !snap.HasBreakpoint
					}).
					Style(iconBtn, s.Disabled(s.Opacity(0.35))).
					OnClick(a.stopPlay).
					Children(func() {
						ui.Icon(svgStop).Style(s.Width(12), s.Height(12))
					})

				ui.ButtonBase().Label("下一首").Tooltip("下一首").Style(iconBtn).OnClick(func() { a.stepSong(1) }).Children(func() {
					ui.Icon(svgNext).Style(s.Width(14), s.Height(14))
				})

				loopOn := s.Of(s.Background(colSelected), s.TextColor(colTextBase))
				ui.ButtonBase().
					Label("单曲循环").
					Tooltip("切换单曲循环").
					Style(iconBtn, s.When(a.loop, loopOn)).
					OnClick(func() { a.loop.Set(!a.loop.Peek()) }).
					Children(func() {
						ui.Icon(svgRepeat).Style(s.Width(14), s.Height(14))
					})
			})

			// Clickable scrubber synced with BOTH Grand Piano audition and playback breakpoint!
			ui.Row().Style(s.Width(s.Fill), s.MaxWidth(440), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text(func() string {
					if a.auditionID.Get() != "" {
						return core.FormatDurationMMSS(a.auditionElapsed.Get())
					}
					spd := a.speed.Get()
					if spd <= 0 {
						spd = 0.75
					}
					return core.FormatDurationMMSS(a.playSnap.Get().ElapsedSec / spd)
				}).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec), s.Width(44), s.TextAlign(s.End))

				var scrubBox ui.Element
				ui.Box().
					Ref(&scrubBox).
					Tooltip("点击进度条任意位置设定断点（可从副歌按 F2 开吹）").
					Style(
						s.Grow(1), s.Height(16), s.Align(s.Center), s.Justify(s.Center),
						s.Position(s.Relative), s.Cursor(s.CursorPointer),
					).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind != ui.PointerPress || ev.Button != 0 {
							return
						}
						b := scrubBox.Bounds()
						if b.W <= 0 {
							return
						}
						frac := float64(ev.X) / float64(b.W)
						if frac < 0 {
							frac = 0
						}
						if frac > 1 {
							frac = 1
						}
						song, ok := a.selectedSongPeek()
						if !ok {
							return
						}
						plan := core.RenderSongPlan(song, keyToTranspose(a.transposeStr.Peek()), a.halfStep.Peek())
						if !plan.OK || plan.TotalDurationSec <= 0 {
							return
						}
						a.stopAudition()
						a.Player.SetBreakpoint(song.ID, frac*plan.TotalDurationSec, plan.TotalDurationSec, a.speed.Peek())
					}).
					Children(func() {
						ui.ProgressBar(func() float64 {
							if a.auditionID.Get() != "" {
								tot := a.auditionTotal.Get()
								if tot <= 0 {
									return 0
								}
								return math.Min(1, math.Max(0, a.auditionElapsed.Get()/tot))
							}
							snap := a.playSnap.Get()
							if snap.TotalSec <= 0 {
								return 0
							}
							return math.Min(1, math.Max(0, snap.ElapsedSec/snap.TotalSec))
						}).Label("演奏与试听进度").Style(s.Width(s.Fill), s.Height(5), s.Radius(999), s.Background(colInset))

						// Amber breakpoint indicator marker when breakpoint is set on active song
						ui.Show(func() bool {
							snap := a.playSnap.Get()
							return a.auditionID.Get() == "" && snap.HasBreakpoint && snap.TotalSec > 0 && snap.SongID == a.selectedID.Get()
						}, func() {
							ui.Box().Style(
								s.Position(s.Absolute),
								s.Top(3),
								s.Left(func() s.Length {
									snap := a.playSnap.Get()
									pct := 0.0
									if snap.TotalSec > 0 {
										pct = math.Min(98, math.Max(0, (snap.BreakpointSec/snap.TotalSec)*100))
									}
									return s.Percent(float32(pct))
								}),
								s.Width(4),
								s.Height(10),
								s.Radius(2),
								s.Background(colDotWarning),
							).PassThrough(true)
						})
					})

				ui.Text(func() string {
					if a.auditionID.Get() != "" {
						return core.FormatDurationMMSS(a.auditionTotal.Get())
					}
					plan := activePlan.Get()
					spd := a.speed.Get()
					if spd <= 0 {
						spd = 0.75
					}
					if !plan.OK {
						return "00:00"
					}
					return core.FormatDurationMMSS(plan.TotalDurationSec / spd)
				}).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec), s.Width(44))
			})
		})

		// Right: Compact Speed Stepper + Piano Audition Pill
		ui.Row().Style(s.Width(226), s.NoShrink(true), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Row().Style(
				s.Height(kanoControlSM), s.Radius(8), s.Align(s.Center),
				s.Background(colSubtle), s.BorderWidth(1), s.BorderColor(colBorder),
				s.Overflow(s.Clip),
			).Children(func() {
				stepBtn := s.Of(
					s.Width(26), s.Height(s.Fill), s.Padding(0),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(colTextSec), s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colHover), s.TextColor(colTextBase)),
					animMicro,
				)
				ui.ButtonBase().Label("减速").Tooltip("降低 0.05× 倍速").Style(stepBtn).OnClick(func() { a.adjustSpeed(-0.05) }).Children(func() {
					ui.Text("−")
				})
				ui.ButtonBase().
					Label("循环切换倍速").
					Tooltip("点击循环切换 0.75× / 1.00× / 1.25× / 0.50×").
					Style(
						s.Height(s.Fill), s.Padding(0, 8),
						s.Align(s.Center), s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colHover)),
						animMicro,
					).
					OnClick(a.cycleSpeed).
					Children(func() {
						ui.Text(func() string {
							return fmt.Sprintf("%.2f×", a.speed.Get())
						}).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextBase), s.NoWrap(true))
					})
				ui.ButtonBase().Label("加速").Tooltip("提高 0.05× 倍速").Style(stepBtn).OnClick(func() { a.adjustSpeed(0.05) }).Children(func() {
					ui.Text("+")
				})
			})

			audOn := s.Of(
				s.Background(s.Palette.Accent),
				s.BorderColor(s.Palette.Accent),
				s.TextColor(s.Palette.AccentText),
				s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover), s.TextColor(s.Palette.AccentText)),
			)
			ui.ButtonBase().
				Label("钢琴试听").
				Style(pillCtrl, s.When(func() bool { return a.auditionID.Get() != "" }, audOn)).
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

func (a *App) buildCommandPalette() {
	ui.Dialog(a.cmdOpen, func(panel ui.Element) {
		panel.Label("快捷命令与曲目搜索").Style(
			s.Width(540),
			s.Padding(14),
			s.Radius(14),
			s.Gap(10),
			s.Background(colWorkspace),
			s.BorderWidth(1),
			s.BorderColor(colBorder),
			animDialogEnter,
		)

		matches := ui.NewMemoFunc(func() []core.Song {
			q := strings.ToLower(strings.TrimSpace(a.cmdQuery.Get()))
			all := a.songs.Get()
			var out []core.Song
			for _, song := range all {
				if q == "" || strings.Contains(strings.ToLower(song.Title), q) {
					out = append(out, song)
				}
				if len(out) >= 6 {
					break
				}
			}
			return out
		}, nil)

		ui.SearchField(a.cmdQuery).
			Placeholder("输入曲名快速切换，或选择下方快捷操作…").
			OnSubmit(func() {
				list := matches.Peek()
				if len(list) > 0 {
					a.selectedID.Set(list[0].ID)
					a.activeTab.Set(TabLibrary)
					a.cmdOpen.Set(false)
				}
			}).
			Label("搜索曲目").
			Style(s.Width(s.Fill), s.Height(38), s.Radius(9), s.FontSize(a.fsControl)).
			Focus()

		itemStyle := s.Of(
			s.Width(s.Fill), s.Height(40), s.Padding(0, 12), s.Radius(8),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(s.Transparent), s.TextColor(colTextBase),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(colHover)),
			animMicro,
		)

		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text("曲库曲目").Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextMuted), s.Padding(4, 12, 2, 12))
			ui.For(matches, func(sng core.Song) string { return sng.ID }, func(sng core.Song) {
				ui.Row().Style(itemStyle).OnClick(func() {
					a.selectedID.Set(sng.ID)
					a.activeTab.Set(TabLibrary)
					a.cmdOpen.Set(false)
				}).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(9), s.MinWidth(0), s.Grow(1)).Children(func() {
						ui.Icon(svgNavLibrary).Style(s.Width(15), s.Height(15), s.TextColor(colTextMuted), s.NoShrink(true))
						ui.Text(sng.Title).Style(s.FontSize(a.fsBody), s.FontWeight(s.Medium), s.SingleLine(true))
					})
					ui.Text(fmt.Sprintf("%s%d · %d BPM", sng.Tonic, sng.Octave, sng.BPM)).Style(
						s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextSec), s.NoWrap(true),
					)
				})
			})
		})

		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(colBorderLight))

		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text("快捷操作").Style(s.FontSize(a.fsCaption), s.FontWeight(s.Medium), s.TextColor(colTextMuted), s.Padding(2, 12, 2, 12))
			cmdRow := func(icon *ui.SVG, label, hint string, fn func()) {
				ui.Row().Style(itemStyle).OnClick(func() {
					a.cmdOpen.Set(false)
					fn()
				}).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
						ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(colTextMuted))
						ui.Text(label).Style(s.FontSize(a.fsControl), s.FontWeight(s.Medium))
					})
					ui.Text(hint).Style(s.Font(fontMono), s.FontSize(a.fsCaption), s.TextColor(colTextMuted))
				})
			}
			cmdRow(svgNavImport, "导入本地 MIDI / 简谱文件", "Import", func() { a.importFilesDialog(false) })
			cmdRow(svgCommand, "为当前曲目推荐最顺手移调", "Auto-Key", func() {
				if song, ok := a.selectedSongPeek(); ok {
					a.applyRecommendedTranspose(song)
				}
			})
			cmdRow(svgSun, "切换浅色 / 深色外观", "Theme", a.toggleTheme)
			cmdRow(svgNavDiag, "前往环境诊断与环回自检", "Diag", func() {
				a.diagReport.Set(core.RunDiagnostics())
				a.activeTab.Set(TabDiag)
			})
			cmdRow(svgExtLink, "在浏览器中访问 MidiShow 曲谱站", "midishow.com", func() {
				_ = mygo.Shell.OpenExternal(urlMidiShow)
			})
		})
	})
}

func (a *App) buildRenameDialog() {
	ui.Dialog(a.renameOpen, func(panel ui.Element) {
		panel.Label("重命名曲目").Style(
			s.Width(420),
			s.Padding(18),
			s.Radius(14),
			s.Gap(12),
			s.Background(colWorkspace),
			s.BorderWidth(1),
			s.BorderColor(colBorder),
			animDialogEnter,
		)

		commit := func() {
			id := a.renameID.Peek()
			title := strings.TrimSpace(a.renameDraft.Peek())
			if title == "" {
				return
			}
			if a.Store.RenameSong(id, title) {
				a.songs.Set(append([]core.Song(nil), a.Store.Songs...))
				a.toast("已重命名为「" + title + "」")
			}
			a.renameOpen.Set(false)
		}

		ui.Text("重命名曲目").Style(s.FontSize(a.fsTitle), s.FontWeight(s.Semibold), s.TextColor(colTextBase))
		ui.TextInput(a.renameDraft).
			Placeholder("输入新的曲目名称…").
			OnSubmit(commit).
			Label("曲目名称").
			Style(s.Width(s.Fill), s.Height(36), s.Radius(8), s.FontSize(a.fsControl)).
			Focus()

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("取消").Style(s.Height(kanoControlSM), s.FontSize(a.fsControl)).OnClick(func() {
				a.renameOpen.Set(false)
			})
			ui.PrimaryButton("保存名称").Style(s.Height(kanoControlSM), s.Padding(0, 16), s.FontSize(a.fsControl), s.FontWeight(s.Medium)).OnClick(commit)
		})
	})
}
