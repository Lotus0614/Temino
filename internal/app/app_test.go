package app

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"

	"temino/internal/models"
	"temino/internal/proc"
	"temino/internal/store"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	paths := store.Paths{
		Root:    dir,
		Config:  filepath.Join(dir, "config.json"),
		Runtime: filepath.Join(dir, "runtime.json"),
		Logs:    filepath.Join(dir, "logs"),
	}
	config, err := store.Load(paths.Config)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := store.LoadRuntime(paths.Runtime)
	if err != nil {
		t.Fatal(err)
	}
	manager := proc.New(paths.Logs, runtime)
	return New(paths, config, manager)
}

func demoApp() models.AppConfig {
	return models.AppConfig{
		ID:   "demo",
		Name: "ComfyUI",
		Launch: models.LaunchConfig{
			Mode:   models.LaunchShell,
			Shell:  models.ShellAuto,
			Script: "run_nvidia_gpu.bat",
		},
		Web:     models.WebConfig{Host: "localhost", Port: 8188},
		Logging: true,
	}
}

func TestEmptyStateAndEditor(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.View, 1200, 800)

	if !tt.HasText("暂无应用") {
		t.Errorf("empty sidebar missing: %q", tt.Texts())
	}
	if !tt.HasText("选择或创建一个应用开始") {
		t.Errorf("empty detail missing: %q", tt.Texts())
	}

	if err := tt.Click("新建应用"); err != nil {
		t.Fatal(err)
	}
	if !a.editing {
		t.Fatal("editor did not open")
	}
	if !tt.HasText("取消") || !tt.HasText("保存") {
		t.Errorf("editor buttons missing: %q", tt.Texts())
	}

	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if a.editing {
		t.Error("editor did not close")
	}
}

func TestDetailShowsConfiguredApp(t *testing.T) {
	a := newTestApp(t)
	app := demoApp()
	a.apps = []models.AppConfig{app}
	a.states = a.mgr.States(a.apps)
	a.selectApp(app.ID, true)

	tt := ui.NewTester(a.View, 1200, 800)
	for _, want := range []string{"ComfyUI", "$ run_nvidia_gpu.bat", "localhost:8188", "已停止"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestLogMergeReplacesProgressLines(t *testing.T) {
	a := newTestApp(t)
	a.appendLogs([]models.LogEntry{
		{Sequence: 1, Stream: models.StreamStdout, Text: "0%"},
	})
	a.appendLogs([]models.LogEntry{
		{Sequence: 2, Stream: models.StreamStdout, Text: "50%", ReplaceLast: true},
	})
	a.appendLogs([]models.LogEntry{
		{Sequence: 3, Stream: models.StreamStderr, Text: "warn", ReplaceLast: false},
	})
	a.appendLogs([]models.LogEntry{
		{Sequence: 4, Stream: models.StreamStdout, Text: "100%", ReplaceLast: true},
	})

	if len(a.rows) != 2 {
		t.Fatalf("rows = %#v", a.rows)
	}
	if a.rows[0].text != "100%" || a.rows[1].text != "warn" {
		t.Fatalf("rows = %#v", a.rows)
	}
	if a.lastSeq != 4 {
		t.Errorf("lastSeq = %d", a.lastSeq)
	}
}

func TestSearchFiltersRows(t *testing.T) {
	a := newTestApp(t)
	a.appendLogs([]models.LogEntry{
		{Sequence: 1, Stream: models.StreamStdout, Text: "10:00:00 INFO starting"},
		{Sequence: 2, Stream: models.StreamStderr, Text: "10:00:01 ERROR boom"},
		{Sequence: 3, Stream: models.StreamStdout, Text: "10:00:02 INFO done"},
	})
	if len(a.visible) != 3 {
		t.Fatalf("visible = %d", len(a.visible))
	}
	a.search = "error"
	a.searchChanged()
	if len(a.visible) != 1 || a.rows[a.visible[0]].text != "boom" {
		t.Fatalf("filtered = %#v", a.visible)
	}
	a.search = ""
	a.searchChanged()
	if len(a.visible) != 3 {
		t.Fatalf("cleared = %d", len(a.visible))
	}
}

func TestComposeDraft(t *testing.T) {
	a := newTestApp(t)
	a.openNew()
	a.draft.Name = "  Demo  "
	a.draft.Launch.Script = "  echo hi  "
	a.draft.Web.Host = "  "
	a.draftPort = "8188"
	a.draftEnv = "A=1\nB=two"
	a.draftFiles = "a.yaml\n\nb.json"

	app, err := a.composeDraft()
	if err != nil {
		t.Fatal(err)
	}
	if app.Name != "Demo" || app.Launch.Script != "echo hi" {
		t.Errorf("trimming = %#v", app)
	}
	if app.Web.Host != "localhost" || app.Web.Port != 8188 {
		t.Errorf("web = %#v", app.Web)
	}
	if app.Env["A"] != "1" || app.Env["B"] != "two" {
		t.Errorf("env = %#v", app.Env)
	}
	if len(app.Files) != 2 {
		t.Errorf("files = %#v", app.Files)
	}
}

func TestComposeDraftRejectsBadInput(t *testing.T) {
	a := newTestApp(t)
	a.openNew()
	a.draft.Name = ""
	if _, err := a.composeDraft(); err == nil {
		t.Error("empty name accepted")
	}

	a.draft.Name = "Demo"
	a.draft.Launch.Script = "echo hi"
	a.draftPort = "99999"
	if _, err := a.composeDraft(); err == nil {
		t.Error("bad port accepted")
	}

	a.draftPort = ""
	a.draftEnv = "NO_EQUALS"
	if _, err := a.composeDraft(); err == nil {
		t.Error("bad env accepted")
	}
}

func TestManyLogsStayBoundedAndRender(t *testing.T) {
	a := newTestApp(t)
	app := demoApp()
	a.apps = []models.AppConfig{app}
	a.states = a.mgr.States(a.apps)
	a.selectApp(app.ID, true)

	for i := 0; i < maxLogRows+250; i++ {
		a.appendLogs([]models.LogEntry{{
			Sequence: uint64(i + 1),
			Stream:   models.StreamStdout,
			Text:     "12:00:00 INFO line " + strconv.Itoa(i),
		}})
	}
	if len(a.rows) != maxLogRows {
		t.Fatalf("rows = %d, want %d", len(a.rows), maxLogRows)
	}
	if len(a.visible) != maxLogRows {
		t.Fatalf("visible = %d", len(a.visible))
	}
	// Rendering builds only the rows in view, so 10k lines stay cheap.
	tt := ui.NewTester(a.View, 1200, 800)
	if !tt.HasText("line 10249") {
		t.Errorf("last line is not in view")
	}
}

func TestStatusLabels(t *testing.T) {
	code := 3
	pid := 42
	cases := []struct {
		state models.ProcessState
		want  string
	}{
		{models.ProcessState{Status: models.StatusStopped}, "已停止"},
		{models.ProcessState{Status: models.StatusStarting}, "启动中"},
		{models.ProcessState{Status: models.StatusRunning, PID: pid}, "运行中 · PID 42"},
		{models.ProcessState{Status: models.StatusStopping}, "停止中"},
		{models.ProcessState{Status: models.StatusExited, ExitCode: &code}, "已退出 (3)"},
		{models.ProcessState{Status: models.StatusFailed}, "启动失败"},
		{models.ProcessState{Status: models.StatusExternal}, "外部运行"},
	}
	for _, c := range cases {
		if got := statusLabel(c.state); got != c.want {
			t.Errorf("statusLabel(%s) = %q, want %q", c.state.Status, got, c.want)
		}
	}
}
