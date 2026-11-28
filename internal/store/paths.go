package store

import (
	"fmt"
	"io"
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

// Discover returns the paths under root. An empty root means the user's
// configuration directory with Temino under it.
func Discover(root string) (Paths, error) {
	if root == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return Paths{}, fmt.Errorf("无法确定用户配置目录: %w", err)
		}
		root = filepath.Join(dir, "Temino")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return Paths{}, fmt.Errorf("无效的数据目录 %s: %w", root, err)
	}
	return Paths{
		Root:    abs,
		Config:  filepath.Join(abs, "config.json"),
		Runtime: filepath.Join(abs, "runtime.json"),
		Logs:    filepath.Join(abs, "logs"),
	}, nil
}

// LegacyRoot is where versions before the portable layout kept their data:
// the user's configuration directory with Temino under it.
func LegacyRoot() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Temino"), nil
}

// DefaultRoot picks where a launched executable keeps its data:
//
//  1. TEMINO_DATA_DIR, when set;
//  2. <executable>\data, when it exists;
//  3. <executable>\..\TeminoData, the data an uninstall preserved;
//  4. <executable>\data, when the installer left a "portable" marker
//     beside the executable;
//  5. the user's configuration directory.
//
// Development builds have no marker, so `mygo dev` keeps using the
// configuration directory instead of a temporary build folder.
func DefaultRoot() (string, error) {
	if dir := os.Getenv("TEMINO_DATA_DIR"); dir != "" {
		return absDir(dir)
	}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
		if err == nil {
			dir := filepath.Dir(exe)
			if isDir(filepath.Join(dir, "data")) {
				return absDir(filepath.Join(dir, "data"))
			}
			if isDir(filepath.Join(dir, "..", "TeminoData")) {
				return absDir(filepath.Join(dir, "..", "TeminoData"))
			}
			if _, err := os.Stat(filepath.Join(dir, "portable")); err == nil {
				return absDir(filepath.Join(dir, "data"))
			}
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法确定用户配置目录: %w", err)
	}
	return filepath.Join(dir, "Temino"), nil
}

func absDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("无效的数据目录 %s: %w", dir, err)
	}
	return abs, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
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

// Migrate copies the configuration and logs from a previous data directory
// to a new one, when the new one has no configuration yet. The old files
// are left in place as a backup.
func Migrate(from, to string) error {
	if samePath(from, to) {
		return nil
	}
	if _, err := os.Stat(filepath.Join(to, "config.json")); err == nil {
		return nil
	}
	if _, err := os.Stat(filepath.Join(from, "config.json")); err != nil {
		return nil
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		return fmt.Errorf("无法创建数据目录: %w", err)
	}
	for _, name := range []string{"config.json", "legacy-import.done", "window-state.json"} {
		if err := copyFile(filepath.Join(from, name), filepath.Join(to, name)); err != nil {
			return err
		}
	}
	if err := copyDir(filepath.Join(from, "logs"), filepath.Join(to, "logs")); err != nil {
		return err
	}
	return nil
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return false
	}
	return filepath.Clean(absA) == filepath.Clean(absB)
}

func copyFile(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer src.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	dst, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return err
	}
	return dst.Close()
}

func copyDir(from, to string) error {
	entries, err := os.ReadDir(from)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		src := filepath.Join(from, entry.Name())
		dst := filepath.Join(to, entry.Name())
		if entry.IsDir() {
			if err := copyDir(src, dst); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(src, dst); err != nil {
			return err
		}
	}
	return nil
}
