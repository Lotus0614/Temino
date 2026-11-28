//go:build !windows

package proc

import (
	"fmt"
	"os/exec"

	"temino/internal/models"
)

// buildCommand turns an app's launch settings into a command for macOS and
// Linux. The shells are the platform's own; a Windows shell is an error.
func buildCommand(app models.AppConfig) (*exec.Cmd, error) {
	switch app.Launch.Mode {
	case models.LaunchCommand:
		return exec.Command(app.Launch.Executable, app.Launch.Args...), nil
	case models.LaunchShell, "":
		switch app.Launch.Shell {
		case models.ShellAuto, models.ShellSh, "":
			return exec.Command("/bin/sh", "-lc", app.Launch.Script), nil
		case models.ShellBash:
			return exec.Command("/bin/bash", "-lc", app.Launch.Script), nil
		case models.ShellZsh:
			return exec.Command("/bin/zsh", "-lc", app.Launch.Script), nil
		default:
			return nil, fmt.Errorf("当前系统不支持所选的 Shell: %s", app.Launch.Shell)
		}
	}
	return nil, fmt.Errorf("未知的启动模式: %s", app.Launch.Mode)
}
