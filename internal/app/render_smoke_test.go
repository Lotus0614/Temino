package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"temino/internal/models"
)

// TestRenderScreenshot writes a PNG of the window when TEMINO_SHOT is set,
// as a quick way to inspect the layout without a display.
func TestRenderScreenshot(t *testing.T) {
	target := os.Getenv("TEMINO_SHOT")
	if target == "" {
		t.Skip("set TEMINO_SHOT to a path to render a screenshot")
	}
	a := newTestApp(t)
	a.apps = []models.AppConfig{
		{
			ID: "comfy", Name: "ComfyUI",
			Launch:     models.LaunchConfig{Mode: models.LaunchShell, Shell: models.ShellAuto, Script: "run_nvidia_gpu.bat"},
			WorkingDir: `F:\sd\ComfyUI_windows_portable`,
			Web:        models.WebConfig{Host: "localhost", Port: 8188},
			Logging:    true,
		},
		{
			ID: "astr", Name: "astrbot",
			Launch: models.LaunchConfig{Mode: models.LaunchShell, Shell: models.ShellAuto, Script: "astrbot run"},
			Web:    models.WebConfig{Host: "localhost", Port: 6185},
		},
		{
			ID: "moss", Name: "moss-manga",
			Launch: models.LaunchConfig{Mode: models.LaunchShell, Shell: models.ShellAuto, Script: "node server.mjs"},
			Web:    models.WebConfig{Host: "localhost", Port: 5123},
			Files:  []string{`F:\projects\moss-manga-editor\package.json`},
		},
	}
	a.states = a.mgr.States(a.apps)
	running := a.states["astr"]
	running.Status = models.StatusRunning
	running.PID = 12345
	a.states["astr"] = running
	external := a.states["moss"]
	external.Status = models.StatusExternal
	a.states["moss"] = external
	a.selectApp("comfy", true)

	a.appendLogs([]models.LogEntry{
		{Sequence: 1, Stream: models.StreamSystem, Text: "启动: run_nvidia_gpu.bat"},
		{Sequence: 2, Stream: models.StreamStdout, Text: "12:04:01 INFO  ComfyUI v0.3.40"},
		{Sequence: 3, Stream: models.StreamStdout, Text: "12:04:02 INFO  Total VRAM 24564 MB, total RAM 65356 MB"},
		{Sequence: 4, Stream: models.StreamStdout, Text: "12:04:03 WARN  xformers not available, using pytorch attention"},
		{Sequence: 5, Stream: models.StreamStdout, Text: "12:04:05 INFO  Starting server"},
		{Sequence: 6, Stream: models.StreamStdout, Text: "12:04:06 INFO  To see the GUI go to: http://127.0.0.1:8188"},
		{Sequence: 7, Stream: models.StreamStderr, Text: "12:04:07 ERROR websocket connection reset by peer"},
		{Sequence: 8, Stream: models.StreamStdout, Text: "Progress: 45%", ReplaceLast: false},
	})

	tt := ui.NewTester(a.View, 1200, 800)
	tt.Advance(500 * time.Millisecond)
	img := tt.Image()
	file, err := os.Create(target)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}

	hoverPath := filepath.Join(filepath.Dir(target), "screen-hover.png")
	if rect, ok := tt.Find("astrbot"); ok {
		tt.Move(rect.X+rect.W/2, rect.Y+rect.H/2)
		tt.Frame()
		hoverFile, err := os.Create(hoverPath)
		if err != nil {
			t.Fatal(err)
		}
		defer hoverFile.Close()
		if err := png.Encode(hoverFile, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	a.openEdit(a.apps[0])
	tt2 := ui.NewTester(a.View, 1200, 800)
	tt2.Advance(500 * time.Millisecond)
	modalPath := filepath.Join(filepath.Dir(target), "screen-modal.png")
	modalFile, err := os.Create(modalPath)
	if err != nil {
		t.Fatal(err)
	}
	defer modalFile.Close()
	if err := png.Encode(modalFile, tt2.Image()); err != nil {
		t.Fatal(err)
	}

	a.closeEditor()
	tt3 := ui.NewTester(a.View, 900, 600)
	tt3.Advance(500 * time.Millisecond)
	narrowPath := filepath.Join(filepath.Dir(target), "screen-narrow.png")
	narrowFile, err := os.Create(narrowPath)
	if err != nil {
		t.Fatal(err)
	}
	defer narrowFile.Close()
	if err := png.Encode(narrowFile, tt3.Image()); err != nil {
		t.Fatal(err)
	}

	tt4 := ui.NewTester(a.View, 1200, 800)
	tt4.SetDark(true)
	tt4.Advance(500 * time.Millisecond)
	darkPath := filepath.Join(filepath.Dir(target), "screen-dark.png")
	darkFile, err := os.Create(darkPath)
	if err != nil {
		t.Fatal(err)
	}
	defer darkFile.Close()
	if err := png.Encode(darkFile, tt4.Image()); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s, %s, %s, %s and %s", target, hoverPath, modalPath, narrowPath, darkPath)
}
