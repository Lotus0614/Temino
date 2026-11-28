package main

import (
	_ "embed"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"temino/internal/app"
	"temino/internal/proc"
	"temino/internal/store"
)

//go:embed resources/tray.png
var trayIcon []byte

//go:embed resources/icon.png
var appIcon []byte

func main() {
	// One instance owns config.json and the tray icon.
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.SetName("Temino")
	mygo.App.SetVersion("0.1.0")

	paths, err := store.Discover()
	if err != nil {
		log.Fatal(err)
	}
	if err := paths.Ensure(); err != nil {
		log.Fatal(err)
	}
	config, err := store.Load(paths.Config)
	if err != nil {
		log.Fatal(err)
	}
	runtime, err := store.LoadRuntime(paths.Runtime)
	if err != nil {
		log.Fatal(err)
	}
	manager := proc.New(paths.Logs, runtime)
	temino := app.New(paths, config, manager)

	hidden := mygo.App.WasOpenedAtLogin()
	for _, arg := range os.Args[1:] {
		if arg == "--hidden" {
			hidden = true
		}
	}

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Temino",
			Width:             1200,
			Height:            800,
			MinWidth:          900,
			MinHeight:         600,
			StateKey:          "main",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			BackgroundColor:   "#090b12",
			Hidden:            hidden,
			Content:           ui.View(temino.View),
		})
		if win == nil {
			log.Fatal("无法创建主窗口")
		}
		if len(appIcon) > 0 {
			_ = win.SetIcon(appIcon)
		}
		temino.Attach(win)
		if err := temino.InstallTray(trayIcon); err != nil {
			log.Println("托盘图标不可用:", err)
		}
		temino.StartTicker()
		temino.Load()
	})

	mygo.App.OnSecondInstance(func([]string, string) {
		temino.Show()
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		temino.BeginQuit()
		manager.StopAllWithin(5 * time.Second)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
