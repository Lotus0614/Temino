//go:build windows

package proc

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"temino/internal/models"
	"temino/internal/store"
)

func testManager(t *testing.T) (*Manager, store.Paths) {
	t.Helper()
	dir := t.TempDir()
	paths := store.Paths{
		Root:    dir,
		Config:  filepath.Join(dir, "config.json"),
		Runtime: filepath.Join(dir, "runtime.json"),
		Logs:    filepath.Join(dir, "logs"),
	}
	runtime, err := store.LoadRuntime(paths.Runtime)
	if err != nil {
		t.Fatal(err)
	}
	return New(paths.Logs, runtime), paths
}

func waitFor(t *testing.T, timeout time.Duration, check func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if check() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func TestStartCapturesOutputAndExits(t *testing.T) {
	manager, paths := testManager(t)
	app := models.AppConfig{
		ID:   "echo",
		Name: "echo",
		Launch: models.LaunchConfig{
			Mode:   models.LaunchShell,
			Shell:  models.ShellAuto,
			Script: "echo hello-temino",
		},
		Logging: true,
	}
	state, err := manager.Start(app)
	if err != nil {
		t.Fatal(err)
	}
	if state.Status != models.StatusRunning || state.PID == 0 {
		t.Fatalf("state after start = %#v", state)
	}

	if !waitFor(t, 10*time.Second, func() bool {
		return manager.State(app.ID).Status == models.StatusExited
	}) {
		t.Fatalf("app did not exit: %#v", manager.State(app.ID))
	}

	logs := manager.Logs(app.ID)
	var text strings.Builder
	for _, entry := range logs {
		text.WriteString(entry.Text)
		text.WriteByte('\n')
	}
	if !strings.Contains(text.String(), "hello-temino") {
		t.Errorf("output %q does not contain the echoed text", text.String())
	}
	if !strings.Contains(text.String(), "进程退出，代码: 0") {
		t.Errorf("output %q has no exit line", text.String())
	}

	files, err := filepath.Glob(filepath.Join(paths.Logs, safeSegment(app.ID), "*.log"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("log files = %v", files)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "hello-temino") {
		t.Errorf("log file %q has no output", data)
	}
}

func TestStopTerminatesARunningApp(t *testing.T) {
	manager, _ := testManager(t)
	app := models.AppConfig{
		ID:   "sleep",
		Name: "sleep",
		Launch: models.LaunchConfig{
			Mode:   models.LaunchShell,
			Shell:  models.ShellAuto,
			Script: "ping -n 60 127.0.0.1",
		},
	}
	if _, err := manager.Start(app); err != nil {
		t.Fatal(err)
	}
	if !manager.Running(app.ID) {
		t.Fatal("app is not running")
	}
	start := time.Now()
	if err := manager.Stop(app.ID); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("stop took %v", elapsed)
	}
	if !waitFor(t, 5*time.Second, func() bool {
		state := manager.State(app.ID)
		return state.Status == models.StatusExited || state.Status == models.StatusFailed
	}) {
		t.Fatalf("state after stop = %#v", manager.State(app.ID))
	}
	if manager.Running(app.ID) {
		t.Error("app is still marked running")
	}
}

func TestKillPortEndsTheListener(t *testing.T) {
	manager, _ := testManager(t)

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()

	script := fmt.Sprintf(
		`$l=[System.Net.Sockets.TcpListener]::new([System.Net.IPAddress]::Loopback,%d); $l.Start(); Start-Sleep -Seconds 60`,
		port)
	listener := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	listener.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := listener.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = listener.Process.Kill()
		_, _ = listener.Process.Wait()
	}()

	if !waitFor(t, 15*time.Second, func() bool { return isPortOpen("127.0.0.1", port) }) {
		t.Fatal("listener never started")
	}

	result, err := manager.KillPort(port)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success || len(result.PIDs) == 0 {
		t.Fatalf("kill port result = %#v", result)
	}
	if !waitFor(t, 10*time.Second, func() bool { return !isPortOpen("127.0.0.1", port) }) {
		t.Errorf("port %d still accepts connections", port)
	}
}

func TestStartRejectsMissingWorkingDirectory(t *testing.T) {
	manager, _ := testManager(t)
	app := models.AppConfig{
		ID:   "bad",
		Name: "bad",
		Launch: models.LaunchConfig{
			Mode:   models.LaunchShell,
			Shell:  models.ShellAuto,
			Script: "echo hi",
		},
		WorkingDir: filepath.Join(t.TempDir(), "missing"),
	}
	if _, err := manager.Start(app); err == nil {
		t.Fatal("start with a missing working directory succeeded")
	}
	if state := manager.State(app.ID); state.Status != models.StatusFailed {
		t.Errorf("state = %#v", state)
	}
}
