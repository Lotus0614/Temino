package app

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/feedback"

	"temino/internal/models"
	"temino/internal/proc"
	"temino/internal/store"
)

// App is Temino's state and the actions its view calls.
type App struct {
	win   *mygo.Window
	paths store.Paths
	store *store.Store
	mgr   *proc.Manager

	apps   []models.AppConfig
	states map[string]models.ProcessState

	selectedID   string
	selectedRow  int
	sidebarWidth float32
	sidebarOpen  bool
	list         ui.ListState

	search      string
	rows        []logRow
	visible     []int
	lastSeq     uint64
	logList     ui.ListState
	autoScroll  bool
	scrollToEnd bool

	editing    bool
	draft      models.AppConfig
	draftArgs  string
	draftEnv   string
	draftFiles string
	draftPort  string
	draftErr   string
	saving     bool

	confirmDelete bool
	deleteID      string

	legacyOpen     bool
	legacyAnswered bool
	legacyPath     string
	legacyCount    int

	toasts        []feedback.ToastProps
	autostart     bool
	autostartBusy bool

	dirty    atomic.Bool
	quitting atomic.Bool
	stopTick chan struct{}
	stopOnce sync.Once
}

// New wires the UI to the store and the process manager.
func New(paths store.Paths, st *store.Store, mgr *proc.Manager) *App {
	a := &App{
		paths:        paths,
		store:        st,
		mgr:          mgr,
		states:       map[string]models.ProcessState{},
		selectedRow:  -1,
		sidebarWidth: 300,
		sidebarOpen:  true,
		autoScroll:   true,
		stopTick:     make(chan struct{}),
	}
	mgr.SetOnChange(func() { a.dirty.Store(true) })
	return a
}

// Attach gives the app its window and makes closing it hide it.
func (a *App) Attach(win *mygo.Window) {
	a.win = win
	a.autostart = mygo.App.OpenAtLogin()
	win.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting.Load() {
			return
		}
		e.PreventDefault()
		win.Hide()
	})
}

// StartTicker coalesces process events into at most one rebuild every 32 ms.
func (a *App) StartTicker() {
	go func() {
		ticker := time.NewTicker(32 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-a.stopTick:
				return
			case <-ticker.C:
				if a.dirty.Swap(false) && a.win != nil {
					a.win.Update(a.syncFromManager)
				}
			}
		}
	}()
}

// StopTicker ends the periodic synchronization.
func (a *App) StopTicker() {
	a.stopOnce.Do(func() { close(a.stopTick) })
}

// Load reads the configured apps and marks ports already in use as external.
func (a *App) Load() {
	apps := a.store.List()
	if a.win != nil {
		a.win.Update(func() {
			a.setApps(apps)
			a.detectLegacy()
		})
	}
	go a.mgr.RecoverExternal(apps)
}

// Quitting reports whether Temino is on its way out.
func (a *App) Quitting() bool { return a.quitting.Load() }

// BeginQuit lets the window close and stops the ticker, for a quit the
// system started (a shutdown, or the app's Quit).
func (a *App) BeginQuit() {
	a.quitting.Store(true)
	a.StopTicker()
}

// Quit stops every managed process and then quits.
func (a *App) Quit() {
	if a.quitting.Swap(true) {
		return
	}
	a.StopTicker()
	go func() {
		a.mgr.StopAllWithin(6 * time.Second)
		mygo.RunOnMain(func() { mygo.App.Quit() })
	}()
}

// InstallTray adds the notification area icon and its menu.
func (a *App) InstallTray(icon []byte) error {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示 Temino", Click: func(*mygo.MenuItem, *mygo.Window) { a.Show() }},
		{Label: "停止全部应用", Click: func(*mygo.MenuItem, *mygo.Window) {
			go func() {
				a.mgr.StopAll()
				if a.win != nil {
					a.win.Update(func() { a.states = a.mgr.States(a.apps) })
				}
			}()
		}},
		mygo.Separator(),
		{Label: "停止全部并退出", Click: func(*mygo.MenuItem, *mygo.Window) { a.Quit() }},
	})
	_, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "temino",
		Icon:    icon,
		ToolTip: "Temino",
		Menu:    menu,
	})
	return err
}

// Show brings the window back from the tray.
func (a *App) Show() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
}

func (a *App) syncFromManager() {
	a.states = a.mgr.States(a.apps)
	if a.selectedID == "" {
		return
	}
	if entries := a.mgr.LogsSince(a.selectedID, a.lastSeq); len(entries) > 0 {
		a.appendLogs(entries)
	}
}

func (a *App) setApps(apps []models.AppConfig) {
	a.apps = apps
	a.states = a.mgr.States(apps)
	if len(apps) == 0 {
		a.selectedID = ""
		a.selectedRow = -1
		a.rows = nil
		a.visible = nil
		a.lastSeq = 0
		return
	}
	if a.indexOf(a.selectedID) < 0 {
		a.selectApp(apps[0].ID, true)
		return
	}
	a.selectedRow = a.indexOf(a.selectedID)
}

func (a *App) indexOf(id string) int {
	for i := range a.apps {
		if a.apps[i].ID == id {
			return i
		}
	}
	return -1
}

func (a *App) selectApp(id string, reset bool) {
	changed := a.selectedID != id
	a.selectedID = id
	a.selectedRow = a.indexOf(id)
	if !reset && !changed {
		return
	}
	a.search = ""
	a.rows = nil
	a.visible = nil
	a.lastSeq = 0
	a.logList = ui.ListState{}
	a.appendLogs(a.mgr.Logs(id))
	a.scrollToEnd = true
}

func (a *App) selectedApp() (models.AppConfig, bool) {
	if a.selectedID == "" {
		return models.AppConfig{}, false
	}
	for i := range a.apps {
		if a.apps[i].ID == a.selectedID {
			return a.apps[i], true
		}
	}
	return models.AppConfig{}, false
}

func (a *App) stateOf(id string) models.ProcessState {
	if state, ok := a.states[id]; ok {
		return state
	}
	return models.ProcessState{ID: id, Status: models.StatusStopped}
}

// toast shows a message. It must run on the UI thread.
func (a *App) toast(kind, message string) {
	toast := feedback.ToastProps{Title: message}
	switch kind {
	case "success":
		toast.Type = feedback.ToastSuccess
	case "error":
		toast.Type = feedback.ToastError
	case "warning":
		toast.Type = feedback.ToastWarning
	default:
		toast.Type = feedback.ToastInfo
	}
	a.toasts = append(a.toasts, toast)
	if a.win != nil {
		// Called from a click handler inside the view: ask for the frame
		// that consumes the toast.
		a.win.Invalidate()
	}
}

func (a *App) startApp(id string) {
	app, ok := a.store.Get(id)
	if !ok {
		return
	}
	go func() {
		if _, err := a.mgr.Start(app); err != nil && a.win != nil {
			a.win.Update(func() { a.toast("error", err.Error()) })
		}
	}()
}

func (a *App) stopApp(id string) {
	go func() {
		if err := a.mgr.Stop(id); err != nil && a.win != nil {
			a.win.Update(func() { a.toast("error", err.Error()) })
		}
	}()
}

func (a *App) toggleLogging(id string, enabled bool) {
	go func() {
		updated, err := a.store.SetLogging(id, enabled)
		a.mgr.SetLogging(id, enabled)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if err != nil {
				a.toast("error", err.Error())
				if current, ok := a.store.Get(id); ok {
					for i := range a.apps {
						if a.apps[i].ID == id {
							a.apps[i] = current
							break
						}
					}
				}
				return
			}
			for i := range a.apps {
				if a.apps[i].ID == updated.ID {
					a.apps[i] = updated
					break
				}
			}
		})
	}()
}

// setLogging updates the switch at once, then persists the change.
func (a *App) setLogging(app models.AppConfig, enabled bool) {
	for i := range a.apps {
		if a.apps[i].ID == app.ID {
			a.apps[i].Logging = enabled
			break
		}
	}
	a.toggleLogging(app.ID, enabled)
}

func (a *App) clearLogs(id string) {
	a.mgr.ClearLogs(id)
	if a.selectedID == id {
		a.rows = nil
		a.visible = nil
		a.lastSeq = 0
		a.scrollToEnd = true
	}
}

func (a *App) copyLogs() {
	lines := make([]string, len(a.rows))
	for i := range a.rows {
		lines[i] = a.rows[i].plain
	}
	mygo.Clipboard.WriteText(strings.Join(lines, "\n"))
}

func (a *App) killPort(app models.AppConfig) {
	port := app.Web.Port
	go func() {
		result, err := a.mgr.KillPort(port)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			if result.Success {
				for _, item := range a.apps {
					if item.Web.Port == port {
						a.mgr.ClearExternal(item.ID)
					}
				}
				a.toast("success", result.Message)
			} else {
				a.toast("warning", result.Message)
			}
			a.states = a.mgr.States(a.apps)
		})
	}()
}

func (a *App) openFolder(app models.AppConfig) {
	if strings.TrimSpace(app.WorkingDir) == "" {
		a.toast("warning", "没有设置工作目录")
		return
	}
	info, err := os.Stat(app.WorkingDir)
	if err != nil || !info.IsDir() {
		a.toast("error", "工作目录不存在: "+app.WorkingDir)
		return
	}
	go func() {
		if err := mygo.Shell.OpenPath(app.WorkingDir); err != nil && a.win != nil {
			a.win.Update(func() { a.toast("error", "无法打开工作目录: "+err.Error()) })
		}
	}()
}

func (a *App) openURL(app models.AppConfig) {
	url := app.URL()
	if url == "" {
		a.toast("warning", "没有设置端口")
		return
	}
	go func() {
		if err := mygo.Shell.OpenExternal(url); err != nil && a.win != nil {
			a.win.Update(func() { a.toast("error", "无法打开浏览器: "+err.Error()) })
		}
	}()
}

func (a *App) openFile(path string) {
	go func() {
		if err := mygo.Shell.OpenPath(path); err != nil && a.win != nil {
			a.win.Update(func() { a.toast("error", "无法打开文件: "+err.Error()) })
		}
	}()
}

func (a *App) askDelete(id string) {
	a.deleteID = id
	a.confirmDelete = true
}

func (a *App) deleteConfirmed() {
	id := a.deleteID
	a.confirmDelete = false
	if id == "" {
		return
	}
	go func() {
		if a.mgr.Running(id) {
			_ = a.mgr.Stop(id)
		}
		err := a.store.Delete(id)
		a.mgr.Forget(id)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.setApps(a.store.List())
			a.toast("success", "应用已删除")
		})
	}()
}

func (a *App) openNew() {
	a.draft = models.AppConfig{
		ID:      models.NewID(),
		Launch:  models.LaunchConfig{Mode: models.LaunchShell, Shell: models.ShellAuto},
		Web:     models.WebConfig{Host: "localhost"},
		Logging: true,
		Env:     map[string]string{},
		Files:   []string{},
	}
	a.draftArgs = ""
	a.draftEnv = ""
	a.draftFiles = ""
	a.draftPort = ""
	a.draftErr = ""
	a.saving = false
	a.editing = true
}

func (a *App) openEdit(app models.AppConfig) {
	a.draft = app.Clone()
	a.draftArgs = strings.Join(app.Launch.Args, "\n")
	a.draftEnv = joinEnv(app.Env)
	a.draftFiles = strings.Join(app.Files, "\n")
	a.draftPort = ""
	if app.Web.Port > 0 {
		a.draftPort = strconv.Itoa(app.Web.Port)
	}
	a.draftErr = ""
	a.saving = false
	a.editing = true
}

func (a *App) closeEditor() {
	a.editing = false
	a.draftErr = ""
	a.saving = false
}

func (a *App) composeDraft() (models.AppConfig, error) {
	app := a.draft.Clone()
	app.Launch.Args = splitLines(a.draftArgs)
	app.Files = splitLines(a.draftFiles)
	env, err := parseEnv(a.draftEnv)
	if err != nil {
		return models.AppConfig{}, err
	}
	app.Env = env
	app.Web.Port = 0
	if port := strings.TrimSpace(a.draftPort); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 {
			return models.AppConfig{}, fmt.Errorf("端口必须是 1 到 65535 之间的整数")
		}
		app.Web.Port = value
	}
	app.Normalize()
	if err := app.Validate(); err != nil {
		return models.AppConfig{}, err
	}
	return app, nil
}

func (a *App) saveDraft() {
	if a.saving {
		return
	}
	app, err := a.composeDraft()
	if err != nil {
		a.draftErr = err.Error()
		return
	}
	isNew := true
	for i := range a.apps {
		if a.apps[i].ID == app.ID {
			isNew = false
			break
		}
	}
	a.saving = true
	a.draftErr = ""
	go func() {
		saved, err := a.store.Save(app)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			a.saving = false
			if err != nil {
				a.draftErr = err.Error()
				return
			}
			a.editing = false
			a.apps = a.store.List()
			a.states = a.mgr.States(a.apps)
			if isNew {
				a.selectApp(saved.ID, true)
			} else {
				a.selectedID = saved.ID
				a.selectedRow = a.indexOf(saved.ID)
			}
			a.toast("success", "应用配置已保存")
		})
	}()
}

func (a *App) chooseWorkingDir() {
	win := a.win
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    win,
			Title:     "选择工作目录",
			Directory: true,
		})
		if err != nil || len(paths) == 0 || a.win == nil {
			return
		}
		a.win.Update(func() { a.draft.WorkingDir = paths[0] })
	}()
}

func (a *App) setAutostart(on bool) {
	if a.autostartBusy {
		return
	}
	a.autostartBusy = true
	go func() {
		err := mygo.App.SetOpenAtLogin(on)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			a.autostartBusy = false
			if err != nil {
				a.toast("error", "设置开机自启失败: "+err.Error())
				return
			}
			a.autostart = mygo.App.OpenAtLogin()
			if a.autostart {
				a.toast("success", "已开启开机自启，登录后静默启动到托盘")
			} else {
				a.toast("success", "已关闭开机自启")
			}
		})
	}()
}

func (a *App) detectLegacy() {
	if a.store.Len() != 0 || a.legacyOpen {
		return
	}
	if _, err := os.Stat(a.paths.ImportMarker()); err == nil {
		return
	}
	path, ok := a.paths.LegacyConfig()
	if !ok {
		return
	}
	count, ok := store.DetectLegacy(path)
	if !ok {
		return
	}
	a.legacyPath = path
	a.legacyCount = count
	a.legacyOpen = true
}

func (a *App) importLegacy() {
	path := a.legacyPath
	a.legacyOpen = false
	a.legacyAnswered = true
	go func() {
		apps, err := store.ImportLegacy(path)
		added := 0
		if err == nil {
			added, err = a.store.SaveMany(apps)
		}
		_ = os.WriteFile(a.paths.ImportMarker(), []byte(time.Now().Format(time.RFC3339)), 0o644)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if err != nil {
				a.toast("error", err.Error())
				return
			}
			a.setApps(a.store.List())
			a.toast("success", fmt.Sprintf("已导入 %d 个应用", added))
		})
	}()
}

func (a *App) skipLegacy() {
	a.legacyOpen = false
	a.legacyAnswered = true
	_ = os.WriteFile(a.paths.ImportMarker(), []byte(time.Now().Format(time.RFC3339)), 0o644)
}

func joinEnv(env map[string]string) string {
	if len(env) == 0 {
		return ""
	}
	keys := make([]string, 0, len(env))
	for key := range env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, key := range keys {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(env[key])
	}
	return b.String()
}

func parseEnv(text string) (map[string]string, error) {
	env := map[string]string{}
	for _, line := range splitLines(text) {
		key, value, found := strings.Cut(line, "=")
		if !found || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("环境变量格式错误：%s", line)
		}
		env[strings.TrimSpace(key)] = value
	}
	return env, nil
}

func splitLines(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
