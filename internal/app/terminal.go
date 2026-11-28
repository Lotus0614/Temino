package app

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"temino/internal/models"
)

func (a *App) terminal(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	width, _ := c.Size()
	available := width - a.sidebarWidth - 40
	compact := available < 700
	searchWidth := float32(260)
	if compact {
		searchWidth = 180
	}

	ui.Column(c).Grow(1).Basis(0).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			search := field.SearchBar(c, &a.search, field.SearchBarProps{
				Placeholder: "搜索终端输出",
				ShortKey:    "mod+f",
				Size:        theme.Small,
			}).Width(searchWidth)
			if search.Changed() {
				a.searchChanged()
			}
			if a.search != "" {
				display.Text(c, strconv.Itoa(len(a.visible))+" 条匹配", display.TextProps{
					Type: display.TextSecondary, FontSize: 12,
				})
			}

			ui.Box(c).Grow(1)

			if len(a.rows) > 0 && !a.logList.AtEnd() {
				if compact {
					action.ActionIcon(c, lucide.ArrowDown(), action.ActionIconProps{
						Size: theme.Small, Title: "跳到最新",
					}).OnClick(func() {
						a.autoScroll = true
						a.logList.ScrollToEnd()
					})
				} else {
					action.Button(c, "跳到最新", action.ButtonProps{Variant: action.Text, Size: theme.Small}).
						OnClick(func() {
							a.autoScroll = true
							a.logList.ScrollToEnd()
						})
				}
			}

			action.ActionIcon(c, lucide.Copy(), action.ActionIconProps{
				Size: theme.Small, Title: "复制全部",
			}).Disabled(len(a.rows) == 0).OnClick(a.copyLogs)
			action.ActionIcon(c, lucide.Eraser(), action.ActionIconProps{
				Size: theme.Small, Title: "清屏",
			}).Disabled(len(a.rows) == 0).OnClick(func() { a.clearLogs(app.ID) })

			auto := a.autoScroll
			if compact {
				if action.ActionIcon(c, lucide.ArrowDownToLine(), action.ActionIconProps{
					Size: theme.Small, Title: "自动滚动", Active: a.autoScroll,
				}).Clicked() {
					a.autoScroll = !a.autoScroll
				}
			} else {
				choice.Switch(c, &auto, choice.SwitchProps{Size: theme.Small}).Tooltip("自动滚动")
				a.autoScroll = auto
				display.Text(c, "自动滚动", display.TextProps{Type: display.TextSecondary, FontSize: 12})
			}

			logging := app.Logging
			if compact {
				if action.ActionIcon(c, lucide.Save(), action.ActionIconProps{
					Size: theme.Small, Title: "保存日志", Active: app.Logging,
				}).Clicked() {
					a.setLogging(app, !app.Logging)
				}
			} else {
				saveLogs := choice.Switch(c, &logging, choice.SwitchProps{Size: theme.Small}).Tooltip("保存日志")
				if saveLogs.Changed() && logging != app.Logging {
					a.setLogging(app, logging)
				}
				display.Text(c, "保存日志", display.TextProps{Type: display.TextSecondary, FontSize: 12})
			}
		})

		a.logView(c, state)
	})
}

func (a *App) logView(c *ui.Context, state models.ProcessState) {
	tk := theme.TokensOf(c)

	box := ui.Box(c).
		Grow(1).
		Basis(0).
		FillWidth().
		Background(tk.BgBase).
		Border(1, tk.FillBorder()).
		Radius(tk.BorderRadiusLG).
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
				ui.Column(c).Fill().Center().Padding(24).Children(func() {
					display.Empty(c, display.EmptyProps{
						Icon:        lucide.Terminal(),
						Title:       a.emptyLogText(state),
						Description: "启动应用后，输出会实时显示在这里。",
					})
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
	tk := theme.TokensOf(c)

	background := ui.Transparent
	if row.Hovered() {
		background = tk.FillQuaternary
	}

	ui.Row(c).FillWidth().Padding(3, 10).Gap(10).Background(background).Children(func() {
		if line.clock != "" {
			ui.Text(c, line.clock).Font(monoFont).FontSize(11).TextColor(tk.TextTertiary).Width(58)
		}
		if line.level != "" {
			ui.Text(c, line.level).Font(monoFont).FontSize(11).FontWeight(600).
				TextColor(levelColor(line, tk)).Width(50)
		}
		ui.Text(c, line.text).
			Font(monoFont).
			FontSize(12).
			LineHeight(1.35).
			TextColor(logTextColor(line, tk)).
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

func logTextColor(line logRow, tk *theme.Tokens) ui.Color {
	switch line.stream {
	case models.StreamStderr:
		return tk.Error
	case models.StreamSystem:
		return tk.Warning
	default:
		return tk.Text
	}
}

func levelColor(line logRow, tk *theme.Tokens) ui.Color {
	if line.stream == models.StreamStderr || line.level == "ERROR" || line.level == "FATAL" {
		return tk.Error
	}
	switch line.level {
	case "WARN", "WARNING":
		return tk.Warning
	case "OK", "DONE":
		return tk.Success
	case "INFO":
		return tk.Info
	case "":
		return tk.Text
	default:
		return tk.TextTertiary
	}
}
