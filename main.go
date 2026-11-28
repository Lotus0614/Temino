package main

import (
	_ "embed"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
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

	root, err := resolveDataDir(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	paths, err := store.Discover(root)
	if err != nil {
		log.Fatal(err)
	}
	if err := paths.Ensure(); err != nil {
		log.Fatal(err)
	}
	// A data directory beside the app is new: bring the apps configured in
	// the old AppData folder along, leaving the old files as a backup.
	if legacy, legacyErr := store.LegacyRoot(); legacyErr == nil {
		if err := store.Migrate(legacy, paths.Root); err != nil {
			log.Println("迁移旧配置失败:", err)
		}
	}
	// Window positions live beside the configuration, not in AppData.
	mygo.App.SetPath(mygo.PathUserData, paths.Root)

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
			Vibrancy:          mygo.VibrancySidebar,
			BackgroundColor:   "light-dark(#f8f8f8, #000000)",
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

// resolveDataDir reads --data-dir, then TEMINO_DATA_DIR, then the layout
// beside the executable (see store.DefaultRoot).
func resolveDataDir(args []string) (string, error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--data-dir" || arg == "-data-dir":
			if i+1 >= len(args) {
				return "", errors.New("--data-dir 需要一个目录")
			}
			return filepath.Abs(args[i+1])
		case strings.HasPrefix(arg, "--data-dir="):
			return filepath.Abs(strings.TrimPrefix(arg, "--data-dir="))
		case strings.HasPrefix(arg, "-data-dir="):
			return filepath.Abs(strings.TrimPrefix(arg, "-data-dir="))
		}
	}
	return store.DefaultRoot()
}
