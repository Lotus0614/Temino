package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscover(t *testing.T) {
	dir := t.TempDir()
	paths, err := Discover(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "config.json")
	if paths.Root != dir || paths.Config != want || paths.Logs != filepath.Join(dir, "logs") {
		t.Fatalf("paths = %#v", paths)
	}
}

func TestDefaultRootFromEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TEMINO_DATA_DIR", dir)
	got, err := DefaultRoot()
	if err != nil {
		t.Fatal(err)
	}
	if got != dir {
		t.Fatalf("DefaultRoot = %q, want %q", got, dir)
	}
}

func TestMigrateCopiesConfigAndLogs(t *testing.T) {
	from := t.TempDir()
	to := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(filepath.Join(from, "config.json"), []byte(`{"version":2,"apps":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "legacy-import.done"), []byte("done"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(from, "logs", "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "logs", "app", "run.log"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Migrate(from, to); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.json", "legacy-import.done", filepath.Join("logs", "app", "run.log")} {
		if _, err := os.Stat(filepath.Join(to, name)); err != nil {
			t.Errorf("%s was not migrated: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(from, "config.json")); err != nil {
		t.Error("the old config should be kept as a backup")
	}
}

func TestMigrateDoesNotOverwrite(t *testing.T) {
	from := t.TempDir()
	to := t.TempDir()
	if err := os.WriteFile(filepath.Join(from, "config.json"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(to, "config.json"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(from, to); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(to, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new" {
		t.Fatalf("target config = %q, want it untouched", data)
	}
}

func TestMigrateSamePath(t *testing.T) {
	dir := t.TempDir()
	if err := Migrate(dir, dir); err != nil {
		t.Fatalf("migrating onto itself failed: %v", err)
	}
}
