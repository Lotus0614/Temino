package store

import (
	"os"
	"path/filepath"
	"testing"

	"temino/internal/models"
)

const legacySample = `[
  {
    "id": "4f4d2396-af3f-4614-981c-498234adfb7e",
    "name": "AI工具",
    "script": "pnpm run start",
    "workingDir": "D:\\.all-project\\ai-drawer",
    "files": ["a.yaml"],
    "enableLogging": false,
    "host": "localhost",
    "port": "30432",
    "launchMode": "shell",
    "executable": "",
    "args": [],
    "env": {"FOO": "bar"},
    "shell": "auto"
  },
  {
    "id": "9efea9b3-8862-48c4-bd89-3ff7b5b42b5f",
    "name": "ps",
    "script": "Write-Host hi",
    "workingDir": "",
    "files": [],
    "enableLogging": true,
    "host": "",
    "port": "",
    "launchMode": "shell",
    "executable": "",
    "args": [],
    "env": {},
    "shell": "powerShell"
  },
  {
    "id": "cmd",
    "name": "structured",
    "script": "",
    "workingDir": "",
    "files": [],
    "enableLogging": true,
    "host": "0.0.0.0",
    "port": "8188",
    "launchMode": "command",
    "executable": "python",
    "args": ["app.py"],
    "env": {},
    "shell": "auto"
  }
]`

func TestImportLegacy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apps.json")
	if err := os.WriteFile(path, []byte(legacySample), 0o644); err != nil {
		t.Fatal(err)
	}
	apps, err := ImportLegacy(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 3 {
		t.Fatalf("imported %d apps, want 3", len(apps))
	}
	first := apps[0]
	if first.Name != "AI工具" || first.Web.Port != 30432 || first.Logging {
		t.Errorf("first = %#v", first)
	}
	if first.Env["FOO"] != "bar" || len(first.Files) != 1 {
		t.Errorf("env/files lost: %#v", first)
	}
	if apps[1].Launch.Shell != models.ShellPowerShell || apps[1].Web.Host != "localhost" {
		t.Errorf("shell/defaults = %#v", apps[1])
	}
	third := apps[2]
	if third.Launch.Mode != models.LaunchCommand || third.Launch.Executable != "python" || len(third.Launch.Args) != 1 {
		t.Errorf("command app = %#v", third)
	}
	if third.Validate() != nil {
		t.Errorf("imported app does not validate: %v", third.Validate())
	}
}

func TestDetectLegacy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apps.json")
	if _, ok := DetectLegacy(path); ok {
		t.Error("missing file detected")
	}
	if err := os.WriteFile(path, []byte(legacySample), 0o644); err != nil {
		t.Fatal(err)
	}
	count, ok := DetectLegacy(path)
	if !ok || count != 3 {
		t.Fatalf("detect = %d, %v", count, ok)
	}
	if err := os.WriteFile(path, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := DetectLegacy(path); ok {
		t.Error("empty legacy file should not offer an import")
	}
}
