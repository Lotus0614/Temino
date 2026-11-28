package store

import (
	"fmt"
	"os"
	"path/filepath"
)

// Paths are the files Temino keeps for the user.
type Paths struct {
	Root    string
	Config  string
	Runtime string
	Logs    string
}

// Discover finds Temino's directory under the user's configuration
// directory: %AppData%\Temino on Windows, ~/Library/Application Support on
// macOS and $XDG_CONFIG_HOME or ~/.config on Linux.
func Discover() (Paths, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, fmt.Errorf("无法确定用户配置目录: %w", err)
	}
	root := filepath.Join(dir, "Temino")
	return Paths{
		Root:    root,
		Config:  filepath.Join(root, "config.json"),
		Runtime: filepath.Join(root, "runtime.json"),
		Logs:    filepath.Join(root, "logs"),
	}, nil
}

// Ensure creates the directories Temino writes to.
func (p Paths) Ensure() error {
	if err := os.MkdirAll(p.Logs, 0o755); err != nil {
		return fmt.Errorf("无法创建日志目录: %w", err)
	}
	return nil
}

// LegacyConfig is the configuration file of the previous Tauri build.
func (p Paths) LegacyConfig() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	path := filepath.Join(home, ".temino", "apps.json")
	_, err = os.Stat(path)
	return path, err == nil
}

// ImportMarker records that the user answered the legacy import prompt.
func (p Paths) ImportMarker() string {
	return filepath.Join(p.Root, "legacy-import.done")
}
