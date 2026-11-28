package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"temino/internal/models"
)

var modeOptions = []string{"Shell 脚本", "结构化命令"}

var shellOptions = []string{"自动", "Command Prompt", "PowerShell", "sh", "bash", "zsh"}

func (a *App) editorModal(c *ui.Context) {
	if !a.editing {
		return
	}
	title := "新建应用"
	if a.indexOf(a.draft.ID) >= 0 {
		title = "编辑应用"
	}
	_, height := c.Size()
	maxFormHeight := height - 230
	if maxFormHeight < 240 {
		maxFormHeight = 240
	}

	ui.Modal(c, &a.editing, func() {
		ui.Column(c).
			Width(620).
			Padding(20).
			Gap(12).
			Background(colorSurface).
			Radius(14).
			Border(1, colorBorder).
			Children(func() {
				ui.Text(c, title).FontSize(18).Bold()

				if a.draftErr != "" {
					a.errorBox(c, a.draftErr)
				}

				ui.Scroll(c).MaxHeight(maxFormHeight).Children(func() {
					ui.Column(c).Gap(12).Children(func() {
						a.editorFields(c)
					})
				})

				ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
					if ui.Button(c, "取消").Clicked() {
						a.closeEditor()
					}
					label := "保存"
					if a.saving {
						label = "保存中…"
					}
					if ui.PrimaryButton(c, label).Disabled(a.saving).Clicked() {
						a.saveDraft()
					}
				})
			})
	})
}

func (a *App) editorFields(c *ui.Context) {
	ui.Field(c, "应用名称", func() {
		ui.TextInput(c, &a.draft.Name).Placeholder("例如 ComfyUI")
	})

	ui.Row(c).Gap(12).Children(func() {
		mode := modeLabel(a.draft.Launch.Mode)
		ui.Field(c, "启动模式", func() {
			ui.Select(c, &mode, modeOptions)
		}).Grow(1)
		a.draft.Launch.Mode = parseMode(mode)

		if a.draft.Launch.Mode == models.LaunchShell {
			shell := shellLabel(a.draft.Launch.Shell)
			ui.Field(c, "Shell", func() {
				ui.Select(c, &shell, shellOptions)
			}).Grow(1)
			a.draft.Launch.Shell = parseShell(shell)
		}
	})

	if a.draft.Launch.Mode == models.LaunchShell {
		ui.Field(c, "启动脚本", func() {
			ui.TextArea(c, &a.draft.Launch.Script).
				Lines(3, 5).
				Placeholder("python app.py --port 7860")
		})
		ui.Text(c, "Shell 模式会执行本地代码，请只保存你信任的脚本。").
			FontSize(11).
			TextColor(colorWarning)
	} else {
		ui.Field(c, "可执行程序", func() {
			ui.TextInput(c, &a.draft.Launch.Executable).
				Placeholder("python / node / 完整路径")
		})
		ui.Field(c, "参数（每行一个）", func() {
			ui.TextArea(c, &a.draftArgs).
				Lines(2, 4).
				Placeholder("app.py\n--port\n7860")
		})
	}

	ui.Field(c, "工作目录", func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c, &a.draft.WorkingDir).Grow(1)
			iconButton(c, iconFolder, "选择目录", "选择目录", false, a.chooseWorkingDir)
		})
	})

	ui.Row(c).Gap(12).Children(func() {
		ui.Field(c, "主机", func() {
			ui.TextInput(c, &a.draft.Web.Host)
		}).Grow(1)
		ui.Field(c, "端口", func() {
			port := ui.TextInput(c, &a.draftPort).
				Placeholder("例如 7860").
				MaxLength(5)
			if port.Changed() {
				a.draftPort = digitsOnly(a.draftPort)
			}
		}).Grow(1)
	})

	ui.Row(c).Gap(12).Children(func() {
		ui.Field(c, "环境变量（每行 KEY=VALUE）", func() {
			ui.TextArea(c, &a.draftEnv).
				Lines(3, 4).
				Placeholder("PYTHONUTF8=1")
		}).Grow(1)
		ui.Field(c, "关联文件（每行一个路径）", func() {
			ui.TextArea(c, &a.draftFiles).
				Lines(3, 4)
		}).Grow(1)
	})
}

func (a *App) errorBox(c *ui.Context, message string) {
	ui.Box(c).
		FillWidth().
		Padding(8, 10).
		Radius(8).
		Background(colorDanger.Alpha(0.12)).
		Border(1, colorDanger.Alpha(0.30)).
		Children(func() {
			ui.Text(c, message).FontSize(12).TextColor(colorDanger)
		})
}

func (a *App) deleteAlert(c *ui.Context) {
	switch ui.AlertDialog(c, &a.confirmDelete, "确认删除",
		"删除配置会停止当前会话启动的进程，并移除这个应用。", "取消", "删除") {
	case 1:
		a.deleteConfirmed()
	}
}

func (a *App) legacyAlert(c *ui.Context) {
	if !a.legacyOpen {
		return
	}
	message := fmt.Sprintf("检测到旧版 Temino 的 %d 个应用（~/.temino）。是否导入到新的配置格式？", a.legacyCount)
	switch ui.AlertDialog(c, &a.legacyOpen, "发现旧版配置", message, "稍后", "导入") {
	case 1:
		a.importLegacy()
	case 0, ui.AlertDismissed:
		a.skipLegacy()
	}
}

func modeLabel(mode models.LaunchMode) string {
	if mode == models.LaunchCommand {
		return modeOptions[1]
	}
	return modeOptions[0]
}

func parseMode(label string) models.LaunchMode {
	if label == modeOptions[1] {
		return models.LaunchCommand
	}
	return models.LaunchShell
}

func shellLabel(shell models.ShellKind) string {
	switch shell {
	case models.ShellCmd:
		return shellOptions[1]
	case models.ShellPowerShell:
		return shellOptions[2]
	case models.ShellSh:
		return shellOptions[3]
	case models.ShellBash:
		return shellOptions[4]
	case models.ShellZsh:
		return shellOptions[5]
	default:
		return shellOptions[0]
	}
}

func parseShell(label string) models.ShellKind {
	switch label {
	case shellOptions[1]:
		return models.ShellCmd
	case shellOptions[2]:
		return models.ShellPowerShell
	case shellOptions[3]:
		return models.ShellSh
	case shellOptions[4]:
		return models.ShellBash
	case shellOptions[5]:
		return models.ShellZsh
	default:
		return models.ShellAuto
	}
}

func digitsOnly(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
