package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"temino/internal/models"
)

// View builds the whole window for one frame.
func (a *App) View(c *ui.Context) {
	c.SetTheme(a.theme)
	for _, toast := range a.toasts {
		c.AddToast(toast)
	}
	a.toasts = nil

	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		a.titleBar(c)
		ui.Split(c, &a.sidebarWidth, func() { a.sidebar(c) }, func() { a.detail(c) }).
			Grow(1).
			SplitReset(300)
	})

	a.editorModal(c)
	a.deleteAlert(c)
	a.legacyAlert(c)
}

func (a *App) titleBar(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).
		Height(36).
		FillWidth().
		AlignItems(ui.Center).
		Background(colorSurface).
		Children(func() {
			ui.Row(c).Height(36).Grow(1).AlignItems(ui.Center).Padding(0, 12).DragWindow().Children(func() {
				ui.Text(c, "Temino").Bold().FontSize(13).TextColor(t.TextMuted)
			})

			ui.Row(c).Height(36).Gap(6).AlignItems(ui.Center).Padding(0, 8).Children(func() {
				on := a.autostart
				toggle := ui.Switch(c, &on).Disabled(a.autostartBusy)
				if toggle.Changed() && on != a.autostart {
					a.setAutostart(on)
				}
				ui.Text(c, "开机自启").FontSize(11).TextColor(t.TextMuted).
					Tooltip("登录系统后静默启动到托盘")
			})

			ui.Row(c).Height(36).AlignItems(ui.Center).Children(func() {
				iconButton(c, iconMin, "最小化", "最小化", false, func() {
					if a.win != nil {
						a.win.Minimize()
					}
				})
				iconButton(c, iconMax, "最大化", "最大化 / 还原", false, func() {
					if a.win == nil {
						return
					}
					if a.win.IsMaximized() {
						a.win.Unmaximize()
					} else {
						a.win.Maximize()
					}
				})
				iconButton(c, iconClose, "关闭", "隐藏到托盘", false, func() {
					if a.win != nil {
						a.win.Hide()
					}
				})
			})
		})
}

func (a *App) sidebar(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).
		FillHeight().
		Padding(10).
		Gap(10).
		Background(colorSurface).
		Children(func() {
			ui.PrimaryButton(c, "新建应用").OnClick(a.openNew)

			a.list.Key = func(i int) any { return a.apps[i].ID }
			a.list.Selected = &a.selectedRow
			a.list.Label = func(i int) string { return a.apps[i].Name }

			// A list paints its chosen row in the theme's accent; a softer
			// accent here keeps the sidebar calm, as the old window's did.
			inner := *a.theme
			inner.Accent = colorAccent.Alpha(0.22)
			inner.AccentText = a.theme.Text
			inner.InactiveAccent = colorAccent.Alpha(0.22)

			var list ui.Element
			ui.Themed(c, &inner).Grow(1).Children(func() {
				list = ui.List(c, &a.list, len(a.apps)).Fill()
				list.Rows(func(row ui.ListRow) { a.appRow(row) })
				list.Children(func() {
					if len(a.apps) == 0 {
						ui.Text(c, "暂无应用").FontSize(12).TextColor(t.TextMuted).Center().FillWidth().Padding(24, 0)
					}
				})
			})
			if list.Changed() && a.selectedRow >= 0 && a.selectedRow < len(a.apps) {
				a.selectApp(a.apps[a.selectedRow].ID, true)
			}
		})
}

func (a *App) appRow(row ui.ListRow) {
	app := a.apps[row.Index]
	state := a.stateOf(app.ID)
	c := row.Context
	t := c.Theme()

	background := ui.Transparent
	if row.Hovered() && !row.Selected() {
		background = t.SurfaceHover
	}

	ui.Row(c).
		FillWidth().
		Padding(8, 10).
		Gap(8).
		Radius(8).
		AlignItems(ui.Center).
		Background(background).
		Children(func() {
			ui.Box(c).Width(8).Height(8).Radius(4).Background(statusColor(t, string(state.Status)))

			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, app.Name).Bold().FontSize(13).MaxLines(1)
				ui.Text(c, statusLabel(state)).FontSize(10).TextColor(t.TextMuted).MaxLines(1)
			})

			if state.Status == models.StatusExternal {
				statusPill(c, "外部", colorWarning, ui.RGBA(255, 184, 107, 0.15))
			}

			if row.Hovered() || row.Selected() {
				a.rowActions(c, app, state)
			}
		})
}

func (a *App) rowActions(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
		if state.Status.Running() {
			iconButton(c, iconStop, "停止", "停止", state.Status == models.StatusStopping, func() {
				a.stopApp(app.ID)
			})
		} else {
			iconButton(c, iconPlay, "启动", "启动", state.Status == models.StatusExternal, func() {
				a.startApp(app.ID)
			})
		}
		iconButton(c, iconEdit, "编辑", "编辑", false, func() { a.openEdit(app) })
		iconButton(c, iconTrash, "删除", "删除", false, func() { a.askDelete(app.ID) })
	})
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

// statusPill draws a small colored label.
func statusPill(c *ui.Context, text string, fg, bg ui.Color) {
	ui.Box(c).Padding(2, 8).Radius(999).Background(bg).Children(func() {
		ui.Text(c, text).FontSize(10).Bold().TextColor(fg)
	})
}
