package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/aria2"
)

func downloadsView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Header
		ui.Row().Style(s.Width(s.Fill), s.Padding(16, 24), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("下载管理").Style(s.FontSize(20), s.FontWeight(s.Bold))
				ui.Text(func() string {
					return fmt.Sprintf("Aria2 任务队列 · 共 %d 项", len(app.downloadTasks.Get()))
				}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			})
			ui.Button(func() string {
				if app.downloadsBusy.Get() {
					return "刷新中..."
				}
				return "刷新"
			}).OnClick(func() { app.refreshDownloadTasks() })
		})

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
				ui.Show(func() bool { return app.downloadsErr.Get() != "" }, func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Radius(8), s.Background(s.Hex("#3a1518"))).Children(func() {
						ui.Text(app.downloadsErr).Style(s.FontSize(12.5), s.TextColor(s.Hex("#ff8080")))
					})
				})

				ui.Dynamic(func() {
					tasks := app.downloadTasks.Get()
					if len(tasks) == 0 {
						ui.Column().Style(s.Width(s.Fill), s.Padding(40), s.Align(s.Center), s.Gap(6), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
							ui.Text("暂无 Aria2 下载任务").Style(s.FontSize(15), s.FontWeight(s.Bold))
							ui.Text("在播放页点击「下载」或「下载全集」即可将剧集推送至 Aria2。").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
						})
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

						ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(8), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
								ui.Column().Style(s.Gap(3), s.Grow(1)).Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
										ui.Text(task.FileName).Style(s.FontSize(13.5), s.FontWeight(s.Bold))
										ui.Badge(task.Status)
									})
									ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
								})
								ui.Row().Style(s.Gap(6)).Children(func() {
									if task.Status == "active" || task.Status == "waiting" {
										ui.Button("暂停").OnClick(func() { app.pauseDownloadTask(task.GID) })
									} else if task.Status == "paused" {
										ui.Button("恢复").OnClick(func() { app.unpauseDownloadTask(task.GID) })
									}
									ui.Button("移除").OnClick(func() { app.removeDownloadTask(task.GID) })
								})
							})
						})
					}
				})
			})
		})
	})
}
