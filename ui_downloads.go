package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"zy-nsgo/internal/aria2"
)

func downloadsView(c *ui.Context, app *AppState, s AppSnapshot) {
	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(12).Children(func() {
		// Count finished tasks for the clear-finished button.
		finishedCount := 0
		for _, t := range s.DownloadTasks {
			if t.Status == "complete" || t.Status == "error" || t.Status == "removed" {
				finishedCount++
			}
		}

		subtitle := fmt.Sprintf("RPC: %s · 共 %d 个任务", s.Aria2RPCURL, len(s.DownloadTasks))
		pageHeader(c, "下载管理", subtitle, func() {
			if finishedCount > 0 {
				clearBtn := action.Button(c, fmt.Sprintf("清理已完成 (%d)", finishedCount), action.ButtonProps{
					Variant: action.Default,
					Size:    theme.Small,
				})
				if clearBtn.Clicked() {
					for _, t := range s.DownloadTasks {
						if t.Status == "complete" || t.Status == "error" || t.Status == "removed" {
							app.removeDownloadTask(t.GID)
						}
					}
				}
			}
			refreshLabel := "刷新列表"
			if s.DownloadsBusy {
				refreshLabel = "刷新中..."
			}
			refreshBtn := action.Button(c, refreshLabel, action.ButtonProps{
				Variant: action.Primary,
				Size:    theme.Small,
			})
			if refreshBtn.Clicked() && !s.DownloadsBusy {
				app.refreshDownloadTasks()
			}
		})

		if s.DownloadsErr != "" {
			feedback.Alert(c, s.DownloadsErr, feedback.AlertProps{
				Type:    feedback.Error,
				Variant: feedback.Soft,
			}).FillWidth()
		}

		if len(s.DownloadTasks) == 0 {
			emptyState(c, lucide.Download(), "暂无下载任务", "在播放页点击「下载当前集」或「批量下载」即可推送至 Aria2", func() {
				btn := action.Button(c, "立即刷新", action.ButtonProps{
					Variant: action.Default,
					Size:    theme.Middle,
				})
				if btn.Clicked() {
					app.refreshDownloadTasks()
				}
			})
			return
		}

		layout.ScrollArea(c, layout.ScrollAreaProps{
			Direction: layout.Vertical,
		}, func() {
			ui.Column(c).FillWidth().Gap(10).Padding(4).Children(func() {
				for _, task := range s.DownloadTasks {
					t := task
					downloadTaskCard(c, app, t)
				}
			})
		}).Grow(1).FillWidth()
	})
}

func downloadTaskCard(c *ui.Context, app *AppState, t aria2.Task) {
	tok := theme.TokensOf(c)
	pct := float32(t.Progress() * 100)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}

	statusLabel, tagColor, progStatus := downloadStatusMeta(t.Status)
	title := t.FileName
	if title == "" {
		title = t.GID
	}

	layout.Block(c, layout.BlockProps{
		Variant: layout.BlockOutlined,
	}).FillWidth().Padding(14).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			// Header row: filename + status tag + action icons
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Grow(1).Gap(8).AlignItems(ui.Center).Children(func() {
					display.Text(c, title, display.TextProps{
						Strong:   true,
						FontSize: 14,
						Rows:     1,
					}).Grow(1)
					display.Tag(c, statusLabel, display.TagProps{
						Variant: display.TagFilled,
						Color:   tagColor,
						Size:    theme.Small,
					})
				})

				var items []action.ActionGroupItem
				switch t.Status {
				case "active", "waiting":
					items = append(items, action.ActionGroupItem{
						Key:   "pause",
						Icon:  lucide.Pause(),
						Label: "暂停",
					})
				case "paused":
					items = append(items, action.ActionGroupItem{
						Key:   "resume",
						Icon:  lucide.Play(),
						Label: "继续",
					})
				}
				items = append(items, action.ActionGroupItem{
					Key:    "remove",
					Icon:   lucide.Trash2(),
					Label:  "删除",
					Danger: true,
				})

				clicked := action.ActionIconGroup(c, action.ActionIconGroupProps{
					Items:   items,
					Variant: action.GroupOutlined,
					Size:    theme.Small,
				})
				switch clicked {
				case "pause":
					app.pauseDownloadTask(t.GID)
				case "resume":
					app.unpauseDownloadTask(t.GID)
				case "remove":
					app.removeDownloadTask(t.GID)
				}
			})

			// Progress bar
			feedback.Progress(c, pct, feedback.ProgressProps{
				Type:     feedback.ProgressLine,
				Variant:  feedback.ProgressBar,
				Status:   progStatus,
				Size:     theme.Small,
				ShowInfo: true,
			}).FillWidth()

			// Metadata footer
			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
				sizeInfo := fmt.Sprintf("%s / %s", aria2.FormatBytes(t.CompletedLength), aria2.FormatBytes(t.TotalLength))
				display.Text(c, sizeInfo, display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 12,
				})
				if t.DownloadSpeed > 0 {
					display.Text(c, aria2.FormatBytes(t.DownloadSpeed)+"/s", display.TextProps{
						Type:     display.TextSuccess,
						FontSize: 12,
					})
				}
				if t.ErrorMessage != "" {
					display.Text(c, "错误: "+t.ErrorMessage, display.TextProps{
						Type:     display.TextDanger,
						FontSize: 12,
						Rows:     1,
					}).Grow(1)
				}
			})
		})
	})
}

func downloadStatusMeta(status string) (string, display.TagColor, feedback.ProgressStatus) {
	switch status {
	case "active":
		return "下载中", display.TagProcessing, feedback.ProgressActive
	case "waiting":
		return "等待中", display.TagInfo, feedback.ProgressNormal
	case "paused":
		return "已暂停", display.TagWarning, feedback.ProgressNormal
	case "complete":
		return "已完成", display.TagSuccess, feedback.ProgressSuccess
	case "error":
		return "失败", display.TagError, feedback.ProgressException
	case "removed":
		return "已移除", display.TagGray, feedback.ProgressNormal
	default:
		return status, display.TagGray, feedback.ProgressNormal
	}
}
