package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"temino/internal/models"
)

func TestSaveAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	app := models.AppConfig{
		Name: "测试 & <演示>",
		Launch: models.LaunchConfig{
			Mode:   models.LaunchShell,
			Script: "pnpm run dev",
		},
		Web: models.WebConfig{Host: "localhost", Port: 5173},
	}
	saved, err := s.Save(app)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" {
		t.Fatal("saved app has no id")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"version": 2`) {
		t.Errorf("config has no version envelope:\n%s", raw)
	}
	if !strings.Contains(string(raw), "测试 & <演示>") {
		t.Errorf("name was altered or escaped:\n%s", raw)
	}
	if !strings.Contains(string(raw), `"port": 5173`) {
		t.Errorf("port is not a number:\n%s", raw)
	}

	again, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	list := again.List()
	if len(list) != 1 || list[0].Name != "测试 & <演示>" || list[0].Web.Port != 5173 {
		t.Fatalf("reloaded %#v", list)
	}
}

func TestSaveUpdatesExisting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	s, _ := Load(path)
	first, err := s.Save(models.AppConfig{Name: "A", Launch: models.LaunchConfig{Mode: models.LaunchShell, Script: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	first.Name = "B"
	if _, err := s.Save(first); err != nil {
		t.Fatal(err)
	}
	list := s.List()
	if len(list) != 1 || list[0].Name != "B" {
		t.Fatalf("list = %#v", list)
	}
	if !list[0].CreatedAt.Equal(first.CreatedAt) {
		t.Errorf("createdAt changed: %v -> %v", first.CreatedAt, list[0].CreatedAt)
	}
}

func TestDeleteAndSetLogging(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	s, _ := Load(path)
	app, err := s.Save(models.AppConfig{Name: "A", Logging: true,
		Launch: models.LaunchConfig{Mode: models.LaunchShell, Script: "a"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetLogging(app.ID, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(app.ID); got.Logging {
		t.Error("logging stayed on")
	}
	if err := s.Delete(app.ID); err != nil {
		t.Fatal(err)
	}
	if s.Len() != 0 {
		t.Error("app was not deleted")
	}
	if err := s.Delete(app.ID); err == nil {
		t.Error("deleting a missing app should fail")
	}
}

func TestCorruptConfigIsBackedUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Len() != 0 {
		t.Error("corrupt config should load empty")
	}
	matches, err := filepath.Glob(filepath.Join(dir, "config.corrupt-*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("backup files = %v", matches)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("corrupt config still at %s", path)
	}
}

func TestRuntimeRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.json")
	r, err := LoadRuntime(path)
	if err != nil {
		t.Fatal(err)
	}
	entry := models.RuntimeEntry{AppID: "a", PID: 42, CommandHash: "abc"}
	if err := r.Upsert(entry); err != nil {
		t.Fatal(err)
	}
	again, err := LoadRuntime(path)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := again.Get("a")
	if !ok || got.PID != 42 {
		t.Fatalf("get = %#v, %v", got, ok)
	}
	if err := again.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if _, ok := again.Get("a"); ok {
		t.Error("entry was not removed")
	}
}
