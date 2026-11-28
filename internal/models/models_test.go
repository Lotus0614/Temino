package models

import (
	"strings"
	"testing"
)

func validApp() AppConfig {
	return AppConfig{
		ID:   "demo",
		Name: "Demo",
		Launch: LaunchConfig{
			Mode:   LaunchShell,
			Shell:  ShellAuto,
			Script: "python app.py",
		},
		Web: WebConfig{Host: "localhost", Port: 7860},
	}
}

func TestValidate(t *testing.T) {
	app := validApp()
	if err := app.Validate(); err != nil {
		t.Fatalf("valid app rejected: %v", err)
	}

	cases := map[string]func(*AppConfig){
		"empty id":     func(a *AppConfig) { a.ID = "" },
		"empty name":   func(a *AppConfig) { a.Name = "  " },
		"empty script": func(a *AppConfig) { a.Launch.Script = "" },
		"bad port":     func(a *AppConfig) { a.Web.Port = 70000 },
		"bad shell":    func(a *AppConfig) { a.Launch.Shell = "fish" },
		"bad mode":     func(a *AppConfig) { a.Launch.Mode = "magic" },
		"empty env key": func(a *AppConfig) {
			a.Env = map[string]string{"": "x"}
		},
	}
	for name, mutate := range cases {
		app := validApp()
		mutate(&app)
		if err := app.Validate(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestCommandValidation(t *testing.T) {
	app := validApp()
	app.Launch.Mode = LaunchCommand
	app.Launch.Executable = ""
	if err := app.Validate(); err == nil {
		t.Error("command mode without an executable should fail")
	}
	app.Launch.Executable = "python"
	if err := app.Validate(); err != nil {
		t.Errorf("command mode rejected: %v", err)
	}
}

func TestNormalize(t *testing.T) {
	app := AppConfig{Name: "  Demo  ", Launch: LaunchConfig{Script: "  echo hi  "}}
	app.Normalize()
	if app.ID == "" || app.Web.Host != "localhost" || app.Launch.Mode != LaunchShell || app.Launch.Shell != ShellAuto {
		t.Errorf("defaults = %#v", app)
	}
	if app.Name != "Demo" || app.Launch.Script != "echo hi" {
		t.Errorf("trimming = %q / %q", app.Name, app.Launch.Script)
	}
	if app.Env == nil || app.Files == nil || app.Launch.Args == nil {
		t.Error("collections are nil")
	}
}

func TestURL(t *testing.T) {
	cases := []struct {
		host string
		port int
		want string
	}{
		{"localhost", 5173, "http://localhost:5173"},
		{"0.0.0.0", 8188, "http://localhost:8188"},
		{"::", 8188, "http://localhost:8188"},
		{"::1", 8188, "http://[::1]:8188"},
		{"127.0.0.1", 80, "http://127.0.0.1:80"},
		{"localhost", 0, ""},
	}
	for _, c := range cases {
		app := AppConfig{Web: WebConfig{Host: c.host, Port: c.port}}
		if got := app.URL(); got != c.want {
			t.Errorf("URL(%q, %d) = %q, want %q", c.host, c.port, got, c.want)
		}
	}
	if !strings.HasPrefix(validApp().WebAddress(), "localhost:7860") {
		t.Errorf("WebAddress = %q", validApp().WebAddress())
	}
}

func TestNewID(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id := NewID()
		if len(id) != 36 || id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
			t.Fatalf("bad uuid %q", id)
		}
		if seen[id] {
			t.Fatalf("duplicate uuid %q", id)
		}
		seen[id] = true
	}
}

func TestCloneIsDeep(t *testing.T) {
	app := validApp()
	app.Env = map[string]string{"A": "1"}
	app.Launch.Args = []string{"x"}
	app.Files = []string{"f"}
	clone := app.Clone()
	clone.Env["A"] = "2"
	clone.Launch.Args[0] = "y"
	clone.Files[0] = "g"
	if app.Env["A"] != "1" || app.Launch.Args[0] != "x" || app.Files[0] != "f" {
		t.Errorf("clone shares data: %#v", app)
	}
}
