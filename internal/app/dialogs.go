package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"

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

	if feedback.Modal(c, &a.editing, feedback.ModalProps{
		Title:      title,
		Width:      640,
		OkText:     "保存",
		CancelText: "取消",
	}, func() {
		a.editorFields(c)
	}) {
		a.saveDraft()
	}
}

func (a *App) editorFields(c *ui.Context) {
	ui.Column(c).Gap(10).Children(func() {
		if a.draftErr != "" {
			feedback.Alert(c, "无法保存", feedback.AlertProps{
				Type:        feedback.Error,
				Variant:     feedback.Soft,
				Description: a.draftErr,
				Selectable:  true,
			})
		}

		fieldLabel(c, "应用名称")
		field.Input(c, &a.draft.Name, field.InputProps{Placeholder: "例如 ComfyUI", Size: theme.Middle})

		ui.Row(c).Gap(10).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
				fieldLabel(c, "启动模式")
				mode := modeLabel(a.draft.Launch.Mode)
				field.Select(c, &mode, field.SelectProps{
					Options: selectOptions(modeOptions),
					Size:    theme.Middle,
				})
				a.draft.Launch.Mode = parseMode(mode)
			})
			if a.draft.Launch.Mode == models.LaunchShell {
				ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
					fieldLabel(c, "Shell")
					shell := shellLabel(a.draft.Launch.Shell)
					field.Select(c, &shell, field.SelectProps{
						Options: selectOptions(shellOptions),
						Size:    theme.Middle,
					})
					a.draft.Launch.Shell = parseShell(shell)
				})
			}
		})

		if a.draft.Launch.Mode == models.LaunchShell {
			fieldLabel(c, "启动脚本")
			field.TextArea(c, &a.draft.Launch.Script, field.TextAreaProps{
				Placeholder: "python app.py --port 7860",
				MinRows:     3,
				MaxRows:     6,
			})
			display.Text(c, "Shell 模式会执行本地代码，请只保存你信任的脚本。", display.TextProps{
				Type: display.TextWarning, FontSize: 12,
			})
		} else {
			fieldLabel(c, "可执行程序")
			field.Input(c, &a.draft.Launch.Executable, field.InputProps{
				Placeholder: "python / node / 完整路径",
				Size:        theme.Middle,
			})
			fieldLabel(c, "参数（每行一个）")
			field.TextArea(c, &a.draftArgs, field.TextAreaProps{
				Placeholder: "app.py\n--port\n7860",
				MinRows:     2,
				MaxRows:     5,
			})
		}

		fieldLabel(c, "工作目录")
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.End).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Children(func() {
				field.Input(c, &a.draft.WorkingDir, field.InputProps{
					Placeholder: "留空则使用程序当前目录",
					Size:        theme.Middle,
				})
			})
			choose := action.Button(c, "", action.ButtonProps{})
			choose.Children(func() {
				ui.Icon(c, lucide.FolderOpen()).FontSize(13)
				ui.Text(c, "选择")
			})
			choose.OnClick(a.chooseWorkingDir)
		})

		ui.Row(c).Gap(10).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
				fieldLabel(c, "主机")
				field.Input(c, &a.draft.Web.Host, field.InputProps{
					Placeholder: "localhost",
					Size:        theme.Middle,
				})
			})
			ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
				fieldLabel(c, "端口")
				port := field.Input(c, &a.draftPort, field.InputProps{
					Placeholder: "例如 7860",
					Size:        theme.Middle,
				}).MaxLength(5)
				if port.Changed() {
					a.draftPort = digitsOnly(a.draftPort)
				}
			})
		})

		fieldLabel(c, "环境变量（每行 KEY=VALUE）")
		field.TextArea(c, &a.draftEnv, field.TextAreaProps{
			Placeholder: "PYTHONUTF8=1",
			MinRows:     2,
			MaxRows:     5,
		})

		fieldLabel(c, "关联文件（每行一个路径）")
		field.TextArea(c, &a.draftFiles, field.TextAreaProps{
			MinRows: 2,
			MaxRows: 4,
		})
	})
}

func (a *App) deleteModal(c *ui.Context) {
	if !a.confirmDelete {
		return
	}
	if feedback.Modal(c, &a.confirmDelete, feedback.ModalProps{
		Title:      "确认删除",
		Width:      440,
		OkText:     "删除",
		CancelText: "取消",
	}, func() {
		display.Text(c, "删除配置会停止当前会话启动的进程，并移除这个应用。", display.TextProps{
			Type: display.TextSecondary,
		})
	}) {
		a.deleteConfirmed()
	}
}

func (a *App) legacyModal(c *ui.Context) {
	if !a.legacyOpen {
		return
	}
	message := fmt.Sprintf("检测到旧版 Temino 的 %d 个应用（~/.temino）。是否导入到新的配置格式？", a.legacyCount)
	if feedback.Modal(c, &a.legacyOpen, feedback.ModalProps{
		Title:      "发现旧版配置",
		Width:      460,
		OkText:     "导入",
		CancelText: "稍后",
	}, func() {
		display.Text(c, message, display.TextProps{Type: display.TextSecondary})
	}) {
		a.importLegacy()
		return
	}
	if !a.legacyOpen && !a.legacyAnswered {
		a.skipLegacy()
	}
}

func fieldLabel(c *ui.Context, text string) {
	display.Text(c, text, display.TextProps{
		Type:     display.TextSecondary,
		FontSize: 12,
		Strong:   true,
	})
}

func selectOptions(labels []string) []field.SelectOption {
	options := make([]field.SelectOption, len(labels))
	for i, label := range labels {
		options[i] = field.SelectOption{Value: label, Label: label}
	}
	return options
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
