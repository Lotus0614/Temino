package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"temino/internal/models"
)

// monoFont is the log and command font, as Lobe UI uses for code.
const monoFont = "monospace"

func statusColor(tk *theme.Tokens, status models.Status) ui.Color {
	switch status {
	case models.StatusRunning:
		return tk.Success
	case models.StatusStarting:
		return tk.Info
	case models.StatusStopping:
		return tk.Warning
	case models.StatusFailed:
		return tk.Error
	case models.StatusExternal:
		return tk.Warning
	case models.StatusExited:
		return tk.TextTertiary
	default:
		return tk.TextQuaternary
	}
}

func statusTagColor(status models.Status) display.TagColor {
	switch status {
	case models.StatusRunning:
		return display.TagSuccess
	case models.StatusStarting:
		return display.TagProcessing
	case models.StatusStopping:
		return display.TagWarning
	case models.StatusFailed:
		return display.TagError
	case models.StatusExternal:
		return display.TagWarning
	default:
		return display.TagGray
	}
}

// listStatus is the line under an app's name: its state and port, without
// the PID that the detail header already shows.
func listStatus(state models.ProcessState, app models.AppConfig) string {
	text := statusLabel(state)
	if i := strings.Index(text, " · PID "); i >= 0 {
		text = text[:i]
	}
	if app.Web.Port > 0 {
		text += " · :" + strconv.Itoa(app.Web.Port)
	}
	return text
}

func statusLabel(state models.ProcessState) string {
	switch state.Status {
	case models.StatusStarting:
		return "启动中"
	case models.StatusRunning:
		if state.PID > 0 {
			return "运行中 · PID " + strconv.Itoa(state.PID)
		}
		return "运行中"
	case models.StatusStopping:
		return "停止中"
	case models.StatusExited:
		if state.ExitCode != nil {
			return "已退出 (" + strconv.Itoa(*state.ExitCode) + ")"
		}
		return "已退出"
	case models.StatusFailed:
		return "启动失败"
	case models.StatusExternal:
		return "外部运行"
	default:
		return "已停止"
	}
}
