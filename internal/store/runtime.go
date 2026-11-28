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

type runtimeFile struct {
	Version int                   `json:"version"`
	Entries []models.RuntimeEntry `json:"entries"`
}

// RuntimeStore records the processes Temino started, so that a restart can
// tell its own processes from ones started elsewhere.
type RuntimeStore struct {
	mu      sync.Mutex
	path    string
	entries map[string]models.RuntimeEntry
}

// LoadRuntime reads runtime.json. A missing or corrupt file starts empty.
func LoadRuntime(path string) (*RuntimeStore, error) {
	r := &RuntimeStore{path: path, entries: map[string]models.RuntimeEntry{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return nil, fmt.Errorf("无法读取运行时状态: %w", err)
	}
	var file runtimeFile
	if err := json.Unmarshal(data, &file); err != nil {
		stamp := time.Now().Format("20060102-150405")
		backup := filepath.Join(filepath.Dir(path), "runtime.corrupt-"+stamp+".json")
		if renameErr := os.Rename(path, backup); renameErr != nil {
			return nil, fmt.Errorf("运行时状态损坏且无法备份: %w", renameErr)
		}
		return r, nil
	}
	for _, entry := range file.Entries {
		if entry.AppID != "" && entry.PID > 0 {
			r.entries[entry.AppID] = entry
		}
	}
	return r, nil
}

// List returns the recorded entries.
func (r *RuntimeStore) List() []models.RuntimeEntry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]models.RuntimeEntry, 0, len(r.entries))
	for _, entry := range r.entries {
		out = append(out, entry)
	}
	return out
}

// Get returns the entry recorded for an app.
func (r *RuntimeStore) Get(appID string) (models.RuntimeEntry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, ok := r.entries[appID]
	return entry, ok
}

// Upsert records the process of an app.
func (r *RuntimeStore) Upsert(entry models.RuntimeEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries[entry.AppID] = entry
	return r.persistLocked()
}

// Remove forgets an app's process.
func (r *RuntimeStore) Remove(appID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.entries[appID]; !ok {
		return nil
	}
	delete(r.entries, appID)
	return r.persistLocked()
}

func (r *RuntimeStore) persistLocked() error {
	file := runtimeFile{Version: FileVersion, Entries: make([]models.RuntimeEntry, 0, len(r.entries))}
	for _, entry := range r.entries {
		file.Entries = append(file.Entries, entry)
	}
	return writeJSONAtomic(r.path, file)
}
