package app

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"temino/internal/models"
)

func (a *App) detailHeader(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	tk := theme.TokensOf(c)
	running := state.Status.Running()

	ui.Row(c).Height(56).Shrink(0).Padding(10, 16).Gap(8).AlignItems(ui.Center).Children(func() {
		display.Text(c, app.Name, display.TextProps{Heading: 4, Rows: 1})

		display.Tag(c, statusLabel(state), display.TagProps{
			Variant: display.TagFilled,
			Color:   statusTagColor(state.Status),
			Size:    theme.Small,
			Round:   true,
		})
		if state.PID > 0 {
			display.Tag(c, "PID "+strconv.Itoa(state.PID), display.TagProps{
				Variant: display.TagBorderless,
				Color:   display.TagGray,
				Size:    theme.Small,
			})
		}

		ui.Box(c).Grow(1)

		if running {
			stop := action.Button(c, "", action.ButtonProps{Variant: action.Filled}).
				TextColor(tk.Error).
				Disabled(state.Status == models.StatusStopping)
			stop.Children(func() {
				ui.Icon(c, lucide.Square()).FontSize(13)
				ui.Text(c, "停止")
			})
			stop.OnClick(func() { a.stopApp(app.ID) })
		} else {
			start := action.Button(c, "", action.ButtonProps{Variant: action.Primary}).
				Disabled(state.Status == models.StatusExternal)
			start.Children(func() {
				ui.Icon(c, lucide.Play()).FontSize(13)
				ui.Text(c, "启动")
			})
			start.OnClick(func() { a.startApp(app.ID) })
		}

		edit := action.Button(c, "", action.ButtonProps{})
		edit.Children(func() {
			ui.Icon(c, lucide.Pencil()).FontSize(13)
			ui.Text(c, "编辑")
		})
		edit.OnClick(func() { a.openEdit(app) })
	})
}

func (a *App) detailNotices(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	switch {
	case state.Status == models.StatusExternal:
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			feedback.Alert(c, "端口已被外部进程占用", feedback.AlertProps{
				Type:        feedback.Warning,
				Variant:     feedback.Soft,
				Description: state.Error,
			}).Grow(1)
			action.Button(c, "Kill Port", action.ButtonProps{}).
				OnClick(func() { a.killPort(app) })
		})
	case state.Status == models.StatusFailed && state.Error != "":
		feedback.Alert(c, "进程启动失败", feedback.AlertProps{
			Type:        feedback.Error,
			Variant:     feedback.Soft,
			Description: state.Error,
			Selectable:  true,
		})
	}
}

func (a *App) infoCard(c *ui.Context, app models.AppConfig) {
	block := layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).
		FillWidth().
		Padding(12).
		Gap(8)
	block.Children(func() {
		display.Text(c, "$ "+app.CommandLine(), display.TextProps{
			Code:     true,
			FontSize: 12,
			Type:     display.TextSecondary,
			Rows:     2,
		})

		ui.Row(c).Gap(8).Wrap().Children(func() {
			display.Tag(c, launchModeText(app), display.TagProps{
				Variant: display.TagOutlined,
				Color:   display.TagGray,
				Size:    theme.Small,
				Icon:    lucide.Terminal(),
			})
			if strings.TrimSpace(app.WorkingDir) != "" {
				a.infoTag(c, "目录", app.WorkingDir, lucide.FolderOpen(), func() { a.openFolder(app) })
			}
			if app.Web.Port > 0 {
				a.infoTag(c, "地址", app.WebAddress(), lucide.Globe(), func() { a.openURL(app) })
			}
		})

		if len(app.Files) > 0 {
			ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
				display.Text(c, "关联文件", display.TextProps{Type: display.TextSecondary, FontSize: 12})
				for _, file := range app.Files {
					path := file
					a.infoTag(c, "文件", path, lucide.FileText(), func() { a.openFile(path) })
				}
			})
		}
	})
}

func (a *App) infoTag(c *ui.Context, label, value string, icon *ui.SVG, run func()) {
	ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
		display.Tag(c, label+" · "+value, display.TagProps{
			Variant: display.TagOutlined,
			Color:   display.TagGray,
			Size:    theme.Small,
		}).MaxWidth(420).MaxLines(1)
		action.ActionIcon(c, icon, action.ActionIconProps{
			Size:  theme.Small,
			Title: "打开" + label,
		}).OnClick(run)
	})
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
