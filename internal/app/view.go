package app

import (
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"temino/internal/models"
)

// View builds the whole window for one frame.
func (a *App) View(c *ui.Context) {
	theme.Apply(c)
	tk := theme.TokensOf(c)

	for _, toast := range a.toasts {
		feedback.ShowToast(c, toast)
	}
	a.toasts = nil

	page := ui.Column(c).Fill()
	if !c.Vibrancy() {
		page.Background(tk.BgLayout)
	}
	page.Children(func() {
		a.titleBar(c)
		ui.Row(c).Grow(1).Basis(0).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			layout.DraggablePanel(c, &a.sidebarWidth, &a.sidebarOpen, layout.DraggablePanelProps{
				Placement: layout.Left,
				MinSize:   240,
				MaxSize:   400,
				NoBorder:  true,
				NoToggle:  true,
			}, func() { a.sidebar(c) })
			a.content(c)
		})
		feedback.ToastHost(c, feedback.ToastHostProps{Placement: feedback.ToastBottomRight})
	})

	a.editorModal(c)
	a.deleteModal(c)
	a.legacyModal(c)
}

func (a *App) titleBar(c *ui.Context) {
	tk := theme.TokensOf(c)

	toggle := lucide.PanelLeftClose()
	if !a.sidebarOpen {
		toggle = lucide.PanelLeftOpen()
	}

	ui.Row(c).Height(38).Shrink(0).Padding(0, 8).Gap(4).AlignItems(ui.Center).Children(func() {
		if action.ActionIcon(c, toggle, action.ActionIconProps{
			Size:  theme.Small,
			Title: "显示 / 隐藏侧栏",
		}).Clicked() {
			a.sidebarOpen = !a.sidebarOpen
		}

		ui.Row(c).Height(38).Grow(1).Basis(0).AlignItems(ui.Center).Gap(8).Padding(0, 4).DragWindow().Children(func() {
			ui.Text(c, "Temino").FontSize(13).FontWeight(600).TextColor(tk.Text)
			if version := mygo.App.Version(); version != "" {
				display.Tag(c, "v"+version, display.TagProps{
					Variant: display.TagBorderless,
					Color:   display.TagGray,
					Size:    theme.Small,
				})
			}
		})

		on := a.autostart
		toggleAutostart := choice.Switch(c, &on, choice.SwitchProps{Size: theme.Small}).Disabled(a.autostartBusy)
		if toggleAutostart.Changed() && on != a.autostart {
			a.setAutostart(on)
		}
		display.Text(c, "开机自启", display.TextProps{Type: display.TextSecondary, FontSize: 12}).
			Tooltip("登录系统后静默启动到托盘")

		action.ActionIcon(c, lucide.Minus(), action.ActionIconProps{Size: theme.Small, Title: "最小化"}).
			OnClick(func() {
				if a.win != nil {
					a.win.Minimize()
				}
			})
		action.ActionIcon(c, lucide.Square(), action.ActionIconProps{Size: theme.Small, Title: "最大化 / 还原"}).
			OnClick(func() {
				if a.win == nil {
					return
				}
				if a.win.IsMaximized() {
					a.win.Unmaximize()
				} else {
					a.win.Maximize()
				}
			})
		action.ActionIcon(c, lucide.X(), action.ActionIconProps{Size: theme.Small, Title: "隐藏到托盘", Danger: true}).
			OnClick(func() {
				if a.win != nil {
					a.win.Hide()
				}
			})
	})
}

func (a *App) sidebar(c *ui.Context) {
	tk := theme.TokensOf(c)

	ui.Column(c).Fill().Padding(8).Gap(8).Children(func() {
		ui.Row(c).Height(28).Padding(0, 4).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			display.Text(c, "应用", display.TextProps{Type: display.TextSecondary, FontSize: 12, Strong: true})
			display.Tag(c, strconv.Itoa(len(a.apps)), display.TagProps{
				Variant: display.TagFilled,
				Color:   display.TagGray,
				Size:    theme.Small,
				Round:   true,
			})
		})

		create := action.Button(c, "", action.ButtonProps{Variant: action.Primary}).FillWidth()
		create.Children(func() {
			ui.Icon(c, lucide.Plus()).FontSize(14)
			ui.Text(c, "新建应用")
		})
		if create.Clicked() {
			a.openNew()
		}

		if len(a.apps) == 0 {
			display.Empty(c, display.EmptyProps{
				Icon:        lucide.Terminal(),
				Title:       "暂无应用",
				Description: "新建一个 WebUI 应用开始管理",
			}).Margin(0, 8)
			return
		}

		items := make([]display.ListItem, 0, len(a.apps))
		for i := range a.apps {
			app := a.apps[i]
			state := a.stateOf(app.ID)
			extra := ""
			if app.Web.Port > 0 {
				extra = ":" + strconv.Itoa(app.Web.Port)
			}
			items = append(items, display.ListItem{
				Key:         app.ID,
				Label:       app.Name,
				Description: statusLabel(state),
				Extra:       extra,
				Avatar: func() {
					ui.Box(c).Size(8, 8).Radius(4).Background(statusColor(tk, state.Status))
				},
				Actions: func() { a.rowActions(c, app, state) },
			})
		}
		chosen := ""
		layout.ScrollArea(c, layout.ScrollAreaProps{Direction: layout.Vertical}, func() {
			chosen = display.List(c, display.ListProps{
				Items:   items,
				Active:  a.selectedID,
				Variant: display.ListBorderless,
			})
		}).Grow(1).Basis(0)
		if chosen != "" {
			a.selectApp(chosen, true)
		}
	})
}

func (a *App) rowActions(c *ui.Context, app models.AppConfig, state models.ProcessState) {
	if state.Status.Running() {
		if action.ActionIcon(c, lucide.Square(), action.ActionIconProps{
			Size: theme.Small, Title: "停止",
		}).Clicked() {
			a.stopApp(app.ID)
		}
	} else if action.ActionIcon(c, lucide.Play(), action.ActionIconProps{
		Size: theme.Small, Title: "启动",
	}).Disabled(state.Status == models.StatusExternal).Clicked() {
		a.startApp(app.ID)
	}

	if action.ActionIcon(c, lucide.Pencil(), action.ActionIconProps{
		Size: theme.Small, Title: "编辑",
	}).Clicked() {
		a.openEdit(app)
	}

	if action.ActionIcon(c, lucide.Trash2(), action.ActionIconProps{
		Size: theme.Small, Title: "删除", Danger: true,
	}).Clicked() {
		a.askDelete(app.ID)
	}
}

func (a *App) content(c *ui.Context) {
	tk := theme.TokensOf(c)
	inset := float32(0)
	if !a.sidebarOpen {
		inset = 8
	}
	edge := tk.Border
	if tk.Dark {
		edge = tk.BorderSecondary
	}

	card := ui.Column(c).Grow(1).Basis(0).MinWidth(0).
		Margin(0, 8, 8, inset).
		Radius(tk.BorderRadiusLG).
		Background(tk.BgContainer).
		Border(1, edge).
		Clip()
	card.Children(func() {
		app, ok := a.selectedApp()
		if !ok {
			a.emptyDetail(c)
			return
		}
		state := a.stateOf(app.ID)
		a.detailHeader(c, app, state)
		layout.Divider(c, layout.DividerProps{})
		ui.Column(c).Grow(1).Basis(0).Padding(16).Gap(12).Children(func() {
			a.detailNotices(c, app, state)
			a.infoCard(c, app)
			a.terminal(c, app, state)
		})
	})
}

func (a *App) emptyDetail(c *ui.Context) {
	ui.Column(c).Fill().Center().Padding(24).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        lucide.Terminal(),
			Title:       "还没有选择应用",
			Description: "从左侧选择一个应用，或新建一个来管理它的启动和日志。",
			Page:        true,
			Action: func() {
				if action.Button(c, "新建应用", action.ButtonProps{Variant: action.Primary}).Clicked() {
					a.openNew()
				}
			},
		})
	})
}
