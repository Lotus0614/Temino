package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"temino/internal/models"
)

// legacyApp is the shape the Tauri build wrote to ~/.temino/apps.json. It is
// read only, for the one-time import; Temino never writes it again.
type legacyApp struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Script        string            `json:"script"`
	WorkingDir    string            `json:"workingDir"`
	Files         []string          `json:"files"`
	EnableLogging *bool             `json:"enableLogging"`
	Host          string            `json:"host"`
	Port          string            `json:"port"`
	LaunchMode    string            `json:"launchMode"`
	Executable    string            `json:"executable"`
	Args          []string          `json:"args"`
	Env           map[string]string `json:"env"`
	Shell         string            `json:"shell"`
}

// DetectLegacy reports how many apps the previous build's config holds, and
// whether such a file exists at all.
func DetectLegacy(path string) (int, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	var apps []legacyApp
	if err := json.Unmarshal(data, &apps); err != nil {
		return 0, false
	}
	if len(apps) == 0 {
		return 0, false
	}
	return len(apps), true
}

// ImportLegacy converts the previous build's apps to the current format.
func ImportLegacy(path string) ([]models.AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("无法读取旧配置: %w", err)
	}
	var legacy []legacyApp
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, fmt.Errorf("旧配置格式无法识别: %w", err)
	}
	out := make([]models.AppConfig, 0, len(legacy))
	for _, old := range legacy {
		app := models.AppConfig{
			ID:         strings.TrimSpace(old.ID),
			Name:       strings.TrimSpace(old.Name),
			WorkingDir: strings.TrimSpace(old.WorkingDir),
			Env:        old.Env,
			Files:      append([]string(nil), old.Files...),
			Logging:    old.EnableLogging == nil || *old.EnableLogging,
			Launch: models.LaunchConfig{
				Mode:       models.LaunchShell,
				Shell:      legacyShell(old.Shell),
				Script:     strings.TrimSpace(old.Script),
				Executable: strings.TrimSpace(old.Executable),
				Args:       append([]string(nil), old.Args...),
			},
			Web: models.WebConfig{
				Host: strings.TrimSpace(old.Host),
				Port: legacyPort(old.Port),
			},
		}
		if old.LaunchMode == "command" {
			app.Launch.Mode = models.LaunchCommand
			app.Launch.Shell = ""
		}
		app.Normalize()
		if err := app.Validate(); err != nil {
			continue
		}
		out = append(out, app)
	}
	if len(out) == 0 {
		return nil, errors.New("旧配置中没有可导入的应用")
	}
	return out, nil
}

func legacyPort(value string) int {
	port, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || port < 1 || port > 65535 {
		return 0
	}
	return port
}

func legacyShell(value string) models.ShellKind {
	switch value {
	case "cmd":
		return models.ShellCmd
	case "powerShell", "powershell":
		return models.ShellPowerShell
	case "sh":
		return models.ShellSh
	case "bash":
		return models.ShellBash
	case "zsh":
		return models.ShellZsh
	default:
		return models.ShellAuto
	}
}
