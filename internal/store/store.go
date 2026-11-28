package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"temino/internal/models"
)

// FileVersion is the version of the configuration format Temino writes.
const FileVersion = 2

type configFile struct {
	Version int                `json:"version"`
	Apps    []models.AppConfig `json:"apps"`
}

// Store keeps the app configurations and writes them atomically.
type Store struct {
	mu   sync.Mutex
	path string
	apps []models.AppConfig
}

// Load reads the configuration at path. A missing file is an empty store; a
// corrupt one is renamed to config.corrupt-<time>.json and replaced by an
// empty store, so a broken file never blocks the app from starting.
func Load(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("无法读取配置: %w", err)
	}
	var file configFile
	if err := json.Unmarshal(data, &file); err != nil {
		if backupErr := backupCorrupt(path); backupErr != nil {
			return nil, fmt.Errorf("配置损坏且无法备份: %w", backupErr)
		}
		return s, nil
	}
	for i := range file.Apps {
		file.Apps[i].Normalize()
	}
	s.apps = file.Apps
	return s, nil
}

// List returns a copy of the configured apps, in the order they are shown.
func (s *Store) List() []models.AppConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.AppConfig, len(s.apps))
	for i := range s.apps {
		out[i] = s.apps[i].Clone()
	}
	return out
}

// Len returns how many apps are configured.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.apps)
}

// Get returns one app by its ID.
func (s *Store) Get(id string) (models.AppConfig, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.apps {
		if s.apps[i].ID == id {
			return s.apps[i].Clone(), true
		}
	}
	return models.AppConfig{}, false
}

// Save validates app, adds or replaces it, and persists the configuration.
func (s *Store) Save(app models.AppConfig) (models.AppConfig, error) {
	app.Normalize()
	if err := app.Validate(); err != nil {
		return models.AppConfig{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	replaced := false
	for i := range s.apps {
		if s.apps[i].ID == app.ID {
			if app.CreatedAt.IsZero() {
				app.CreatedAt = s.apps[i].CreatedAt
			}
			s.apps[i] = app
			replaced = true
			break
		}
	}
	if !replaced {
		s.apps = append(s.apps, app)
	}
	if err := s.persistLocked(); err != nil {
		return models.AppConfig{}, err
	}
	return app.Clone(), nil
}

// SaveMany adds apps that are not configured yet, in one write. It is used
// by the legacy importer.
func (s *Store) SaveMany(apps []models.AppConfig) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	known := make(map[string]bool, len(s.apps))
	for _, app := range s.apps {
		known[app.ID] = true
	}
	added := 0
	for _, app := range apps {
		app.Normalize()
		if err := app.Validate(); err != nil {
			continue
		}
		if known[app.ID] {
			continue
		}
		known[app.ID] = true
		s.apps = append(s.apps, app)
		added++
	}
	if added == 0 {
		return 0, nil
	}
	if err := s.persistLocked(); err != nil {
		return 0, err
	}
	return added, nil
}

// Delete removes an app and persists the configuration.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.apps[:0]
	found := false
	for _, app := range s.apps {
		if app.ID == id {
			found = true
			continue
		}
		next = append(next, app)
	}
	if !found {
		return fmt.Errorf("应用 %s 不存在", id)
	}
	s.apps = next
	return s.persistLocked()
}

// SetLogging turns saving an app's output on or off.
func (s *Store) SetLogging(id string, enabled bool) (models.AppConfig, error) {
	app, ok := s.Get(id)
	if !ok {
		return models.AppConfig{}, fmt.Errorf("应用 %s 不存在", id)
	}
	app.Logging = enabled
	return s.Save(app)
}

// Move reorders apps, as the UI may let the user do later.
func (s *Store) Move(from, to int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if from < 0 || from >= len(s.apps) || to < 0 || to > len(s.apps) {
		return errors.New("无效的排序位置")
	}
	app := s.apps[from]
	rest := append(append([]models.AppConfig{}, s.apps[:from]...), s.apps[from+1:]...)
	if to > from {
		to--
	}
	rest = append(rest[:to], append([]models.AppConfig{app}, rest[to:]...)...)
	s.apps = rest
	return s.persistLocked()
}

func (s *Store) persistLocked() error {
	file := configFile{Version: FileVersion, Apps: s.apps}
	if file.Apps == nil {
		file.Apps = []models.AppConfig{}
	}
	return writeJSONAtomic(s.path, file)
}

func writeJSONAtomic(path string, value any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("无法创建配置目录: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("无法写入配置: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	encoder := json.NewEncoder(tmp)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		tmp.Close()
		return fmt.Errorf("无法编码配置: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("无法写入配置: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("无法写入配置: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("无法保存配置: %w", err)
	}
	return nil
}

func backupCorrupt(path string) error {
	stamp := time.Now().Format("20060102-150405")
	backup := filepath.Join(filepath.Dir(path), "config.corrupt-"+stamp+".json")
	if err := os.Rename(path, backup); err != nil {
		return err
	}
	return nil
}
