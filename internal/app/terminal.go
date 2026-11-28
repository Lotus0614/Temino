package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"temino/internal/models"
)

func (a *App) terminal(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	t := c.Theme()
	width, _ := c.Size()
	available := width - a.sidebarWidth - 41
	compact := available < 720
	searchWidth := float32(300)
	if compact {
		searchWidth = 220
	}

	ui.Column(c).Grow(1).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.SearchField(c, &a.search).
				Width(searchWidth).
				Label("搜索终端输出").
				Placeholder("搜索终端输出").
				Changed() {
				a.searchChanged()
			}
			if a.search != "" {
				ui.Text(c, strconv.Itoa(len(a.visible))+" 条匹配").FontSize(11).TextColor(t.TextMuted)
			}

			ui.Box(c).Grow(1)

			if len(a.rows) > 0 && !a.logList.AtEnd() {
				ui.Button(c, "跳到最新").OnClick(func() {
					a.autoScroll = true
					a.logList.ScrollToEnd()
				})
			}
			iconButton(c, iconCopy, "复制全部", "复制全部", len(a.rows) == 0, a.copyLogs)
			iconButton(c, iconBan, "清屏", "清屏", len(a.rows) == 0, func() {
				a.clearLogs(app.ID)
			})

			auto := a.autoScroll
			ui.Switch(c, &auto).Tooltip("自动滚动")
			a.autoScroll = auto
			if !compact {
				ui.Text(c, "自动滚动").FontSize(11).TextColor(t.TextMuted)
			}

			logging := app.Logging
			saveLogs := ui.Switch(c, &logging).Tooltip("保存日志")
			if saveLogs.Changed() && logging != app.Logging {
				for i := range a.apps {
					if a.apps[i].ID == app.ID {
						a.apps[i].Logging = logging
						break
					}
				}
				a.toggleLogging(app.ID, logging)
			}
			if !compact {
				ui.Text(c, "保存日志").FontSize(11).TextColor(t.TextMuted)
			}
		})

		a.logView(c, state)
	})
}

func (a *App) logView(c *ui.Context, state models.ProcessState) {
	t := c.Theme()
	box := ui.Box(c).
		Grow(1).
		FillWidth().
		Background(ui.Hex("#070910")).
		Border(1, t.Border).
		Radius(8).
		Clip()
	box.Children(func() {
		a.logList.Key = func(i int) any {
			if i < 0 || i >= len(a.visible) {
				return i
			}
			return a.rows[a.visible[i]].seq
		}
		a.logList.Label = func(i int) string {
			if i < 0 || i >= len(a.visible) {
				return ""
			}
			return a.rows[a.visible[i]].plain
		}
		a.logList.FollowEnd = a.autoScroll

		list := ui.List(c, &a.logList, len(a.visible)).Fill()
		list.Rows(func(row ui.ListRow) { a.logRowView(row) })
		list.Children(func() {
			if len(a.visible) == 0 {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, a.emptyLogText(state)).FontSize(12).TextColor(t.TextMuted)
				})
			}
		})
	})
	if a.scrollToEnd {
		a.logList.ScrollToEnd()
		a.scrollToEnd = false
	}
}

func (a *App) logRowView(row ui.ListRow) {
	if row.Index < 0 || row.Index >= len(a.visible) {
		return
	}
	line := a.rows[a.visible[row.Index]]
	c := row.Context
	t := c.Theme()

	background := ui.Transparent
	if row.Hovered() {
		background = ui.RGBA(255, 255, 255, 0.04)
	}

	ui.Row(c).FillWidth().Padding(3, 10).Gap(10).Background(background).Children(func() {
		if line.clock != "" {
			ui.Text(c, line.clock).Font(monoFont).FontSize(11).TextColor(t.TextMuted).Width(58)
		}
		if line.level != "" {
			ui.Text(c, line.level).Font(monoFont).FontSize(11).Bold().
				TextColor(levelColor(line, t)).Width(50)
		}
		ui.Text(c, line.text).
			Font(monoFont).
			FontSize(12).
			LineHeight(1.35).
			TextColor(logTextColor(line, t)).
			Grow(1).
			Selectable()
	})
}

func (a *App) emptyLogText(state models.ProcessState) string {
	if a.search != "" {
		return "没有匹配的行"
	}
	if state.Status.Running() {
		return "等待输出…"
	}
	return "终端输出将在此显示"
}

func logTextColor(line logRow, t *ui.Theme) ui.Color {
	switch line.stream {
	case models.StreamStderr:
		return colorDanger
	case models.StreamSystem:
		return colorWarning
	default:
		return t.Text
	}
}

func levelColor(line logRow, t *ui.Theme) ui.Color {
	if line.stream == models.StreamStderr || line.level == "ERROR" || line.level == "FATAL" {
		return colorDanger
	}
	switch line.level {
	case "WARN", "WARNING":
		return colorWarning
	case "OK", "DONE":
		return colorSuccess
	case "INFO":
		return colorInfo
	case "":
		return t.Text
	default:
		return t.TextMuted
	}
}
