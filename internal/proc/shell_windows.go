//go:build windows

package proc

import (
	"fmt"
	"os/exec"

	"temino/internal/models"
)

// buildCommand turns an app's launch settings into a command for Windows.
func buildCommand(app models.AppConfig) (*exec.Cmd, error) {
	switch app.Launch.Mode {
	case models.LaunchCommand:
		return exec.Command(app.Launch.Executable, app.Launch.Args...), nil
	case models.LaunchShell, "":
		switch app.Launch.Shell {
		case models.ShellAuto, models.ShellCmd, "":
			return exec.Command("cmd.exe", "/D", "/S", "/C", app.Launch.Script), nil
		case models.ShellPowerShell:
			return exec.Command("powershell.exe",
				"-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", app.Launch.Script), nil
		default:
			return nil, fmt.Errorf("Windows 不支持所选的 Shell: %s", app.Launch.Shell)
		}
	}
	return nil, fmt.Errorf("未知的启动模式: %s", app.Launch.Mode)
}
