package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"zy-nsgo/internal/aria2"
)

func downloadsView(cx *core.Scope, app *AppState) core.Node {
	colors := ui.ColorsOf(cx)
	tints := ui.TintsOf(cx)

	header := pageHeader(
		cx,
		"下载管理",
		func() string {
			return fmt.Sprintf("Aria2 任务队列 · 共 %d 项", len(app.downloadTasks.Get()))
		},
		core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
			Children: []core.Node{
				core.Dynamic(func(cx *core.Scope) core.Node {
					busy := app.downloadsBusy.Get()
					text := "刷新"
					if busy {
						text = "刷新中..."
					}
					return ui.Button{
						Text:     text,
						Icon:     lucide.RotateCw,
						Size:     ui.SizeSmall,
						Variant:  ui.ButtonSecondary,
						Disabled: func() bool { return busy },
						OnPress:  app.refreshDownloadTasks,
					}
				}),
			},
		},
	)

	statusBadge := func(status string) ui.Badge {
		switch status {
		case "active":
			return ui.Badge{Text: "下载中", Variant: ui.BadgeAccent}
		case "waiting":
			return ui.Badge{Text: "等待中", Variant: ui.BadgeNeutral}
		case "paused":
			return ui.Badge{Text: "已暂停", Variant: ui.BadgeOutline}
		case "complete":
			return ui.Badge{Text: "已完成", Variant: ui.BadgeUp}
		case "error":
			return ui.Badge{Text: "失败", Variant: ui.BadgeDown}
		default:
			return ui.Badge{Text: status, Variant: ui.BadgeNeutral}
		}
	}

	body := core.View{
		Style: core.Style{
			Width:      core.Pct(100),
			MaxWidth:   core.Pt(860),
			AutoMargin: core.SidesHorizontal,
			Gap:        12,
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return app.downloadsErr.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:    core.Row,
							AlignItems:   core.AlignCenter,
							Gap:          8,
							Padding:      core.Symmetric(10, 14),
							CornerRadius: 10,
						},
						StyleFunc: func() core.Style { return core.Style{Background: tints.Danger()} },
						Children: []core.Node{
							ui.Icon(lucide.Info, 15, colors.Danger),
							ui.Textf(app.downloadsErr.Get, 12.5, ui.Medium, colors.Danger),
						},
					}
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				tasks := app.downloadTasks.Get()
				if len(tasks) == 0 {
					return core.View{
						Style: core.Style{
							Padding:      core.Symmetric(48, 24),
							AlignItems:   core.AlignCenter,
							CornerRadius: 12,
							BorderWidth:  1,
							Gap:          10,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: colors.Surface(), BorderColor: colors.Line()}
						},
						Children: []core.Node{
							ui.Icon(lucide.Download, 28, colors.Faint),
							ui.Text("暂无 Aria2 下载任务", 14.5, ui.Semibold, colors.Text),
							ui.Text("在播放页点击「下载」或「下载全集」即可将剧集推送至 Aria2。", 12.5, ui.Regular, colors.Muted),
						},
					}
				}

				rows := make([]core.Node, 0, len(tasks))
				for _, t := range tasks {
					task := t
					pct := task.Progress()
					meta := fmt.Sprintf("%.1f%% · %s / %s", pct, aria2.FormatBytes(task.CompletedLength), aria2.FormatBytes(task.TotalLength))
					if task.DownloadSpeed > 0 {
						meta += " · " + aria2.FormatBytes(task.DownloadSpeed) + "/s"
					}
					if task.ErrorMessage != "" {
						meta += " · " + task.ErrorMessage
					}

					var actions []core.Node
					if task.Status == "active" || task.Status == "waiting" {
						actions = append(actions, ui.IconButton{
							Icon:    lucide.Pause,
							Label:   "暂停任务",
							Size:    28,
							OnPress: func() { app.pauseDownloadTask(task.GID) },
						})
					} else if task.Status == "paused" {
						actions = append(actions, ui.IconButton{
							Icon:    lucide.Play,
							Label:   "恢复任务",
							Size:    28,
							OnPress: func() { app.unpauseDownloadTask(task.GID) },
						})
					}
					actions = append(actions, ui.IconButton{
						Icon:    lucide.Trash,
						Label:   "移除任务",
						Size:    28,
						OnPress: func() { app.removeDownloadTask(task.GID) },
					})

					rows = append(rows, core.View{
						Style: core.Style{
							Padding:      core.Symmetric(12, 14),
							CornerRadius: 10,
							BorderWidth:  1,
							Gap:          8,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: colors.Surface(), BorderColor: colors.Line()}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 12},
								Children: []core.Node{
									core.View{
										Style: core.Style{Gap: 4, FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0)},
										Children: []core.Node{
											core.View{
												Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
												Children: []core.Node{
													core.Text{
														Content:   task.FileName,
														MaxLines:  1,
														Style:     core.Style{FontSize: 13.5, FontWeight: ui.Semibold, FlexShrink: 1},
														StyleFunc: ui.Colored(colors.Text),
													},
													statusBadge(task.Status),
												},
											},
											ui.Text(meta, 11.5, ui.Regular, colors.Muted),
										},
									},
									core.View{
										Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: 0},
										Children: actions,
									},
								},
							},
							// Progress bar
							core.View{
								Style: core.Style{
									Width:        core.Pct(100),
									Height:       core.Pt(4),
									CornerRadius: 999,
								},
								StyleFunc: ui.Filled(colors.Inset),
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Width:        core.Pct(float32(pct)),
											Height:       core.Pt(4),
											CornerRadius: 999,
										},
										StyleFunc: ui.Filled(colors.Accent),
									},
								},
							},
						},
					})
				}

				return core.View{
					Style:    core.Style{Gap: 10},
					Children: rows,
				}
			}),
		},
	}

	return core.View{
		Style: ui.FillRest,
		Children: []core.Node{
			header,
			ui.ScrollView{
				Style:        ui.FillRest,
				ContentStyle: core.Style{Padding: core.Edges{Top: 4, Left: 24, Right: 24, Bottom: 32}},
				Children:     []core.Node{body},
			},
		},
	}
}
