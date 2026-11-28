package app

import "github.com/egoist/mygo/ui"

// palette holds Temino's colors, tuned for a dark window like the previous
// build's.
var (
	colorBackground = ui.Hex("#090b12")
	colorSurface    = ui.Hex("#121521")
	colorHover      = ui.Hex("#1b2030")
	colorPressed    = ui.Hex("#242a3d")
	colorBorder     = ui.Hex("#2a3042")
	colorText       = ui.Hex("#e6e8f2")
	colorMuted      = ui.Hex("#8b90a8")
	colorAccent     = ui.Hex("#8b7cf6")
	colorSuccess    = ui.Hex("#55d6a2")
	colorWarning    = ui.Hex("#ffb86b")
	colorDanger     = ui.Hex("#ff6b81")
	colorInfo       = ui.Hex("#4dd0e1")
)

const monoFont = "monospace"

func newTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = colorBackground
	t.Surface = colorSurface
	t.SurfaceHover = colorHover
	t.SurfacePressed = colorPressed
	t.Border = colorBorder
	t.Text = colorText
	t.TextMuted = colorMuted
	t.Accent = colorAccent
	t.AccentHover = ui.Hex("#9c8ff8")
	t.AccentPressed = ui.Hex("#7a69e8")
	t.AccentText = ui.Hex("#ffffff")
	t.InactiveAccent = colorAccent
	t.Danger = colorDanger
	t.Warning = colorWarning
	t.Success = colorSuccess
	t.Selection = ui.RGBA(139, 124, 246, 0.35)
	t.Focus = colorAccent
	t.Radius = 10
	t.Spacing = 4
	t.FontSize = 13
	t.Font = "Segoe UI, Microsoft YaHei UI, PingFang SC, Inter"
	return t
}

func statusColor(t *ui.Theme, status string) ui.Color {
	switch status {
	case "running":
		return colorSuccess
	case "starting":
		return colorInfo
	case "stopping":
		return colorWarning
	case "failed":
		return colorDanger
	case "external":
		return colorWarning
	case "exited":
		return t.TextMuted
	default:
		return t.TextMuted
	}
}
