package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/aria2"
)

func downloadsView(app *AppState) {
	statusTag := func(status string) {
		switch status {
		case "active":
			lobeTag("下载中", tagAccent)
		case "waiting":
			lobeTag("等待中", tagNeutral)
		case "paused":
			lobeTag("已暂停", tagWarning)
		case "complete":
			lobeTag("已完成", tagSuccess)
		case "error":
			lobeTag("失败", tagDanger)
		default:
			lobeTag(status, tagNeutral)
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		lobePageHeader(
			"下载管理",
			func() string {
				return fmt.Sprintf("Aria2 任务队列 · 共 %d 项", len(app.downloadTasks.Get()))
			},
			func() {
				lobeBtnDyn(
					icRefresh,
					func() string {
						if app.downloadsBusy.Get() {
							return "刷新中..."
						}
						return "刷新任务"
					},
					func() btnVariant { return btnOutline },
					func() { app.refreshDownloadTasks() },
				)
			},
		)

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(880),
				s.MarginX(s.AutoMargin),
				s.Padding(20, 24, 32, 24),
				s.Gap(12),
			).Children(func() {
				ui.Show(func() bool { return app.downloadsErr.Get() != "" }, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 14),
						s.Radius(10),
						s.Background(colDangerSoft),
						s.Align(s.Center),
						s.Gap(8),
					).Children(func() {
						svgIcon(icInfo, 15, s.Palette.Danger)
						ui.Text(app.downloadsErr).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Danger))
					})
				})

				ui.Dynamic(func() {
					tasks := app.downloadTasks.Get()
					if len(tasks) == 0 {
						lobeEmptyState(icDownload, "暂无 Aria2 下载任务", "在播放页点击「下载」或「下载全集」即可将剧集推送至 Aria2。", nil)
						return
					}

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

						ui.Column().Style(
							s.Width(s.Fill),
							s.Padding(14, 16),
							s.Gap(10),
							s.Radius(12),
							s.Background(s.Palette.Surface),
							s.BorderWidth(1),
							s.BorderColor(colLine),
							s.Shadow(shadowCard),
						).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
								ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
										ui.Text(task.FileName).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.MaxLines(1), s.Ellipsis("…"))
										statusTag(task.Status)
									})
									ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
								})
								ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
									if task.Status == "active" || task.Status == "waiting" {
										lobeIconBtn(icPause, "暂停任务", 30, false, func() { app.pauseDownloadTask(task.GID) })
									} else if task.Status == "paused" {
										lobeIconBtn(icPlay, "恢复任务", 30, false, func() { app.unpauseDownloadTask(task.GID) })
									}
									lobeIconBtn(icTrash, "移除任务", 30, false, func() { app.removeDownloadTask(task.GID) })
								})
							})

							ui.ProgressBar(pct/100.0).Style(
								s.Width(s.Fill),
								s.Height(5),
								s.Radius(999),
								s.Background(colInsetBg),
							)
						})
					}
				})
			})
		})
	})
}
