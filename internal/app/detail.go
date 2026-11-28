package app

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"temino/internal/models"
)

func (a *App) detail(c *ui.Context) {
	t := c.Theme()
	app, ok := a.selectedApp()
	if !ok {
		ui.Column(c).Fill().Center().Children(func() {
			ui.Text(c, "选择或创建一个应用开始").FontSize(13).TextColor(t.TextMuted)
		})
		return
	}
	state := a.stateOf(app.ID)

	ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
		a.detailHeader(c, app, state)
		if state.Status == models.StatusExternal {
			a.notice(c, state.Error, colorWarning, func() { a.killPort(app) })
		} else if state.Status == models.StatusFailed && state.Error != "" {
			a.notice(c, state.Error, colorDanger, nil)
		}
		a.infoCard(c, app)
		ui.Divider(c)
		a.terminal(c, app, state)
	})
}

func (a *App) detailHeader(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	t := c.Theme()
	running := state.Status.Running()
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, app.Name).FontSize(22).Bold().MaxLines(1)

		fg := statusColor(t, string(state.Status))
		statusPill(c, statusLabel(state), fg, fg.Alpha(0.15))

		if state.PID > 0 {
			statusPill(c, "PID "+strconv.Itoa(state.PID), t.TextMuted, ui.RGBA(255, 255, 255, 0.05))
		}

		ui.Box(c).Grow(1)

		if running {
			ui.Button(c, "").
				TextColor(colorDanger).
				Disabled(state.Status == models.StatusStopping).
				OnClick(func() { a.stopApp(app.ID) }).
				Children(func() {
					ui.Icon(c, iconStop).Width(13).Height(13).TextColor(colorDanger)
					ui.Text(c, "停止").FontSize(12).TextColor(colorDanger)
				})
		} else {
			ui.PrimaryButton(c, "").
				Disabled(state.Status == models.StatusExternal).
				OnClick(func() { a.startApp(app.ID) }).
				Children(func() {
					ui.Icon(c, iconPlay).Width(13).Height(13)
					ui.Text(c, "启动").FontSize(12)
				})
		}
		ui.Button(c, "").OnClick(func() { a.openEdit(app) }).Children(func() {
			ui.Icon(c, iconEdit).Width(13).Height(13)
			ui.Text(c, "编辑").FontSize(12)
		})
	})
}

func (a *App) notice(c *ui.Context, text string, color ui.Color, action func()) {
	if text == "" {
		return
	}
	ui.Row(c).
		FillWidth().
		Padding(10, 12).
		Gap(10).
		AlignItems(ui.Center).
		Radius(10).
		Background(color.Alpha(0.10)).
		Border(1, color.Alpha(0.30)).Children(func() {
		ui.Text(c, text).FontSize(12).TextColor(color).Grow(1)
		if action != nil {
			ui.Button(c, "Kill Port").TextColor(color).OnClick(action)
		}
	})
}

func (a *App) infoCard(c *ui.Context, app models.AppConfig) {
	t := c.Theme()
	ui.Column(c).
		FillWidth().
		Padding(12).
		Gap(8).
		Radius(10).
		Background(ui.RGBA(139, 124, 246, 0.06)).
		Border(1, ui.RGBA(139, 124, 246, 0.18)).
		Children(func() {
			ui.Text(c, "$ "+app.CommandLine()).
				Font(monoFont).
				FontSize(12).
				TextColor(ui.Hex("#c9c2ff")).
				Selectable().
				MaxLines(3)

			ui.Row(c).Gap(8).Wrap().Children(func() {
				infoPill(c, "模式", launchModeText(app), nil)
				if strings.TrimSpace(app.WorkingDir) != "" {
					dir := app.WorkingDir
					infoPill(c, "目录", dir, &pillAction{
						icon:  iconFolder,
						label: "打开工作目录",
						run:   func() { a.openFolder(app) },
					})
				}
				if app.Web.Port > 0 {
					address := app.WebAddress()
					infoPill(c, "地址", address, &pillAction{
						icon:  iconGlobe,
						label: "打开地址",
						run:   func() { a.openURL(app) },
					})
				}
			})

			if len(app.Files) > 0 {
				ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "关联文件").FontSize(10).TextColor(t.TextMuted)
					for _, file := range app.Files {
						path := file
						infoPill(c, "文件", filepath.Base(path), &pillAction{
							icon:  iconFile,
							label: path,
							run:   func() { a.openFile(path) },
						})
					}
				})
			}
		})
}

type pillAction struct {
	icon  *ui.SVG
	label string
	run   func()
}

func infoPill(c *ui.Context, label, value string, action *pillAction) {
	t := c.Theme()
	ui.Box(c).
		Padding(3, 8).
		Radius(8).
		Border(1, colorBorder).
		Background(ui.RGBA(255, 255, 255, 0.03)).
		Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
				ui.Text(c, value).FontSize(11).MaxLines(1).MaxWidth(340).TextColor(t.Text)
				if action != nil {
					smallIconButton(c, action.icon, action.label, action.run)
				}
			})
		})
}

func smallIconButton(c *ui.Context, icon *ui.SVG, label string, run func()) {
	ui.Button(c, "").Label(label).Tooltip(label).
		Width(20).Height(20).Padding(0).
		Background(ui.Transparent).
		OnClick(run).
		Children(func() { ui.Icon(c, icon).Width(12).Height(12) })
}

func launchModeText(app models.AppConfig) string {
	if app.Launch.Mode == models.LaunchCommand {
		return "Command"
	}
	if app.Launch.Shell == "" || app.Launch.Shell == models.ShellAuto {
		return "Shell (自动)"
	}
	return "Shell (" + string(app.Launch.Shell) + ")"
}
