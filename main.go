package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/hengxin007/52KouQing/internal/app"
	"github.com/hengxin007/52KouQing/internal/core"
)

func main() {
	// Runtime Per-Monitor V2 DPI safeguard (in addition to embedded app.manifest)
	core.EnsurePerMonitorV2DPI()

	mygo.App.SetName("52KouQing")
	mygo.App.SetVersion("1.0.0")

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	// Portable data directory right beside 52KouQing.exe -> .\data\
	store := core.NewLibraryStore(core.DefaultDataDir())
	warn := store.LoadAll()

	if store.Settings.DarkTheme {
		mygo.Theme.SetSource(mygo.ThemeDark)
	} else {
		mygo.Theme.SetSource(mygo.ThemeLight)
	}

	application := app.New(store, warn)
	var mainWin *mygo.Window

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if mainWin != nil {
			mainWin.Restore()
			mainWin.Focus()
		}
	})

	mygo.App.OnWindowAllClosed(func() {
		application.Shutdown()
		mygo.App.Quit()
	})

	mygo.App.OnQuit(func() {
		application.Shutdown()
	})

	mygo.App.WhenReady(func() {
		mainWin = mygo.NewWindow(mygo.WindowOptions{
			Title:             "52KouQing",
			Width:             1060,
			Height:            720,
			MinWidth:          880,
			MinHeight:         580,
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			Content:           ui.View(application.View),
		})
		application.SetWindow(mainWin)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
