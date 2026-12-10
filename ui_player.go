package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"

	"zy-nsgo/internal/cms"
	"zy-nsgo/internal/player"
)

var (
	playerPanelWidth float32 = 320
	htmlTagRe                = regexp.MustCompile(`<[^>]+>`)
)

func detailPlayerView(c *ui.Context, app *AppState, standalone bool) {
	if standalone {
		app.SetPlayerInvalidate(c.Services().Invalidate)
	}
	s := app.Snap()
	tok := applyLobeTheme(c, s.Appearance)

	app.Player().SyncFrame()
	ps := app.Player().Snapshot()

	ui.Column(c).FillWidth().FillHeight().Background(tok.BgLayout).Padding(12).Gap(10).Children(func() {
		if s.DetailLoading {
			ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(12).Children(func() {
				display.Text(c, "正在加载影片详情...", display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 14,
					Shiny:    true,
				})
			})
			return
		}

		if s.Detail == nil {
			emptyState(c, lucide.Film(), "暂未选择影片", "从浏览、搜索、收藏或历史记录中点击影片即可开始播放", func() {
				if !standalone {
					btn := action.Button(c, "返回浏览", action.ButtonProps{
						Variant: action.Primary,
						Size:    theme.Middle,
					})
					if btn.Clicked() {
						app.closeDetail()
					}
				}
			})
			return
		}

		det := s.Detail
		_, curEp, hasEp := app.currentEpisode()

		// Top bar
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			if !standalone {
				backBtn := action.ActionIcon(c, lucide.ArrowLeft(), action.ActionIconProps{
					Variant: action.ActionIconOutlined,
					Size:    theme.Small,
					Title:   "返回",
				})
				if backBtn.Clicked() {
					app.closeDetail()
				}
			}

			display.Text(c, det.Name, display.TextProps{
				Heading: 5,
				Strong:  true,
				Rows:    1,
			})
			if hasEp && curEp.Name != "" {
				display.Tag(c, curEp.Name, display.TagProps{
					Variant: display.TagFilled,
					Color:   display.TagProcessing,
					Size:    theme.Small,
				})
			}
			if s.DetailSite.Name != "" {
				display.Tag(c, s.DetailSite.Name, display.TagProps{
					Variant: display.TagOutlined,
					Size:    theme.Small,
				})
			}

			ui.Box(c).Grow(1)

			// Right action buttons
			favIcon := lucide.Heart()
			favBtn := action.ActionIcon(c, favIcon, action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Active:  s.IsFav,
				Danger:  s.IsFav,
				Title:   ternaryStr(s.IsFav, "取消收藏", "收藏影片"),
			})
			if favBtn.Clicked() {
				app.toggleFavorite()
			}

			dlBtn := action.ActionIcon(c, lucide.Download(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Title:   "下载当前集至 Aria2",
			})
			if dlBtn.Clicked() {
				app.downloadCurrentEpisode()
			}

			extBtn := action.ActionIcon(c, lucide.ExternalLink(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Title:   "使用外部播放器打开",
			})
			if extBtn.Clicked() {
				app.openInExternalPlayer()
			}

			pinBtn := action.ActionIcon(c, lucide.Pin(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Active:  s.PlayerAlwaysOnTop,
				Title:   ternaryStr(s.PlayerAlwaysOnTop, "取消置顶", "窗口置顶"),
			})
			if pinBtn.Clicked() {
				app.togglePlayerAlwaysOnTop()
			}

			fsBtn := action.ActionIcon(c, lucide.Maximize2(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Active:  s.FullScreenMode == fsWindow,
				Title:   "窗口全屏",
			})
			if fsBtn.Clicked() {
				app.toggleWindowFullScreen()
			}

			panelBtn := action.ActionIcon(c, lucide.PanelRight(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Active:  s.PlayerPanelOpen,
				Title:   ternaryStr(s.PlayerPanelOpen, "收起侧栏", "展开侧栏"),
			})
			if panelBtn.Clicked() {
				app.togglePlayerPanel()
			}
		})

		// Notices / Errors
		if ps.Error != "" {
			feedback.Alert(c, "播放出错: "+ps.Error, feedback.AlertProps{
				Type:    feedback.Error,
				Variant: feedback.Soft,
			}).FillWidth()
		}
		if s.DownloadMsg != "" {
			feedback.Alert(c, s.DownloadMsg, feedback.AlertProps{
				Type:    feedback.Info,
				Variant: feedback.Soft,
			}).FillWidth()
		}

		// Main body: Video + Controls on left, DraggablePanel on right
		ui.Row(c).Grow(1).FillWidth().FillHeight().Gap(10).Children(func() {
			// Video & controls column
			ui.Column(c).Grow(1).FillHeight().Gap(10).Children(func() {
				// Video canvas
				ui.Box(c).Grow(1).FillWidth().Background(ui.RGB(10, 10, 14)).Radius(tok.BorderRadiusLG).Children(func() {
					if vp := app.Player().Player(); vp != nil {
						ui.Video(c, vp).FillWidth().FillHeight()
					} else {
						ui.Column(c).FillWidth().FillHeight().AlignItems(ui.Center).Justify(ui.Center).Gap(8).Children(func() {
							display.Icon(c, lucide.Play(), display.IconProps{
								Size: display.IconLarge,
							})
							display.Text(c, "选择右侧剧集开始播放", display.TextProps{
								Type:     display.TextSecondary,
								FontSize: 13,
							})
						})
					}
				})

				// Control bar
				playerControlBar(c, app, ps)
			})

			// Collapsible right panel
			expanded := s.PlayerPanelOpen
			layout.DraggablePanel(c, &playerPanelWidth, &expanded, layout.DraggablePanelProps{
				Placement: layout.Right,
				MinSize:   240,
				MaxSize:   480,
			}, func() {
				playerSidePanel(c, app, s, det)
			})
			if expanded != s.PlayerPanelOpen {
				app.togglePlayerPanel()
			}
		})
	})
}

func playerControlBar(c *ui.Context, app *AppState, ps player.StateSnapshot) {
	tok := theme.TokensOf(c)

	layout.Block(c, layout.BlockProps{
		Variant: layout.BlockFilled,
	}).FillWidth().Padding(10).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			// Seek slider row
			durSec := ps.Duration.Seconds()
			posSec := ps.Position.Seconds()
			if durSec < 1 {
				durSec = 1
			}
			if posSec < 0 {
				posSec = 0
			}
			if posSec > durSec {
				posSec = durSec
			}

			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				display.Text(c, formatDuration(ps.Position), display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 12,
					Code:     true,
				})

				sliderVal := posSec
				choice.Slider(c, &sliderVal, choice.SliderProps{
					Min:      0,
					Max:      durSec,
					Step:     1,
					Disabled: !ps.HasPlayer || ps.Duration <= 0,
				}).Grow(1)
				if math.Abs(sliderVal-posSec) >= 1.5 && ps.HasPlayer && ps.Duration > 0 {
					app.Player().Seek(time.Duration(sliderVal * float64(time.Second)))
				}

				display.Text(c, formatDuration(ps.Duration), display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 12,
					Code:     true,
				})
			})

			// Buttons row
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				// Play / Pause button (fixed: playing -> show Pause; paused -> show Play)
				isPlaying := ps.HasPlayer && !ps.Paused
				ppIcon := lucide.Play()
				ppTitle := "播放"
				if isPlaying {
					ppIcon = lucide.Pause()
					ppTitle = "暂停"
				}
				ppBtn := action.ActionIcon(c, ppIcon, action.ActionIconProps{
					Variant: action.ActionIconFilled,
					Size:    theme.Middle,
					Active:  isPlaying,
					Title:   ppTitle,
				})
				if ppBtn.Clicked() {
					app.Player().TogglePause()
				}

				// Seek -10s / +10s
				back10 := action.ActionIcon(c, lucide.SkipBack(), action.ActionIconProps{
					Variant: action.ActionIconBorderless,
					Size:    theme.Small,
					Title:   "快退 10 秒",
				})
				if back10.Clicked() {
					app.Player().SeekRelative(-10 * time.Second)
				}

				fwd10 := action.ActionIcon(c, lucide.SkipForward(), action.ActionIconProps{
					Variant: action.ActionIconBorderless,
					Size:    theme.Small,
					Title:   "快进 10 秒",
				})
				if fwd10.Clicked() {
					app.Player().SeekRelative(10 * time.Second)
				}

				// Mute + Volume slider
				volIcon := lucide.Volume2()
				if ps.Muted || ps.Volume <= 0.001 {
					volIcon = lucide.VolumeX()
				}
				muteBtn := action.ActionIcon(c, volIcon, action.ActionIconProps{
					Variant: action.ActionIconBorderless,
					Size:    theme.Small,
					Title:   ternaryStr(ps.Muted, "取消静音", "静音"),
				})
				if muteBtn.Clicked() {
					app.Player().ToggleMute()
				}

				volPct := float64(ps.Volume * 100)
				if ps.Muted {
					volPct = 0
				}
				origVol := volPct
				choice.Slider(c, &volPct, choice.SliderProps{
					Min:  0,
					Max:  100,
					Step: 1,
				}).Width(90)
				if math.Abs(volPct-origVol) >= 1 {
					app.Player().SetMuted(false)
					app.Player().SetVolume(float32(volPct / 100.0))
				}

				if ps.Buffering {
					display.Tag(c, "缓冲中...", display.TagProps{
						Variant: display.TagFilled,
						Color:   display.TagWarning,
						Size:    theme.Small,
					})
				}

				ui.Box(c).Grow(1)

				// Playback rate selector
				rateVal := fmt.Sprintf("%.2gx", ps.Rate)
				if ps.Rate <= 0 {
					rateVal = "1x"
				}
				selectedRate := rateVal
				field.Select(c, &selectedRate, field.SelectProps{
					Options: []field.SelectOption{
						{Value: "0.5x", Label: "0.5x"},
						{Value: "0.75x", Label: "0.75x"},
						{Value: "1x", Label: "1.0x"},
						{Value: "1.25x", Label: "1.25x"},
						{Value: "1.5x", Label: "1.5x"},
						{Value: "2x", Label: "2.0x"},
					},
					Size:    theme.Small,
					Variant: field.InputOutlined,
				}).Width(82)
				if selectedRate != rateVal {
					if r, err := strconv.ParseFloat(strings.TrimSuffix(selectedRate, "x"), 32); err == nil && r > 0 {
						app.Player().SetRate(float32(r))
					}
				}
			})
		})
	})
}

func playerSidePanel(c *ui.Context, app *AppState, s AppSnapshot, det *cms.VodDetail) {
	ui.Column(c).FillWidth().FillHeight().Padding(10).Gap(10).Children(func() {
		sideIdx := 0
		if s.PlayerSideTab == "info" {
			sideIdx = 1
		}
		origIdx := sideIdx
		nav.Tabs(c, &sideIdx, nav.TabsProps{
			Items: []nav.TabItem{
				{Label: "选集", Icon: lucide.List()},
				{Label: "简介", Icon: lucide.Info()},
			},
			Variant: nav.TabsRounded,
			Size:    theme.Small,
		}, func(i int) {
			if i == 0 {
				playerEpisodesTab(c, app, s, det)
			} else {
				playerInfoTab(c, app, det)
			}
		}).Grow(1).FillWidth()

		if sideIdx != origIdx {
			if sideIdx == 0 {
				app.setPlayerSideTab("episodes")
			} else {
				app.setPlayerSideTab("info")
			}
		}
	})
}

func playerEpisodesTab(c *ui.Context, app *AppState, s AppSnapshot, det *cms.VodDetail) {
	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(10).Padding(8, 0, 0, 0).Children(func() {
		if len(det.Sources) == 0 {
			emptyState(c, lucide.Film(), "暂无播放线路", "该片源未提供可播放地址", nil)
			return
		}

		// Source / line switcher
		if len(det.Sources) > 1 {
			lineNames := make([]string, len(det.Sources))
			for i, src := range det.Sources {
				name := strings.TrimSpace(src.Name)
				if name == "" {
					name = fmt.Sprintf("线路 %d", i+1)
				}
				lineNames[i] = name
			}
			lineIdx := s.ActiveLineIdx
			if lineIdx < 0 || lineIdx >= len(det.Sources) {
				lineIdx = 0
			}
			origLine := lineIdx
			action.Segmented(c, &lineIdx, lineNames, action.SegmentedProps{
				Variant: action.SegmentedFilled,
				Size:    theme.Small,
				Block:   true,
			}).FillWidth()
			if lineIdx != origLine {
				app.selectSource(lineIdx)
			}
		}

		// Active line episodes
		activeLine := s.ActiveLineIdx
		if activeLine < 0 || activeLine >= len(det.Sources) {
			activeLine = 0
		}
		eps := det.Sources[activeLine].Episodes

		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			display.Text(c, fmt.Sprintf("共 %d 集", len(eps)), display.TextProps{
				Type:     display.TextSecondary,
				FontSize: 12,
			}).Grow(1)

			dlAllBtn := action.Button(c, "批量下载", action.ButtonProps{
				Variant: action.Text,
				Size:    theme.Small,
			})
			if dlAllBtn.Clicked() {
				app.downloadAllEpisodes()
			}
		})

		layout.ScrollArea(c, layout.ScrollAreaProps{
			Direction: layout.Vertical,
		}, func() {
			layout.Grid(c, layout.GridProps{
				MaxItemWidth: 74,
				MaxColumns:   4,
				Gap:          6,
			}).FillWidth().Children(func() {
				for idx, ep := range eps {
					i := idx
					name := strings.TrimSpace(ep.Name)
					if name == "" {
						name = fmt.Sprintf("第%d集", i+1)
					}
					variant := action.Default
					if i == s.ActiveEpIdx {
						variant = action.Primary
					}
					btn := action.Button(c, name, action.ButtonProps{
						Variant: variant,
						Size:    theme.Small,
					}).FillWidth()
					if btn.Clicked() {
						app.selectEpisode(activeLine, i)
					}
				}
			})
		}).Grow(1).FillWidth()
	})
}

func playerInfoTab(c *ui.Context, app *AppState, det *cms.VodDetail) {
	tok := theme.TokensOf(c)
	layout.ScrollArea(c, layout.ScrollAreaProps{
		Direction: layout.Vertical,
	}, func() {
		ui.Column(c).FillWidth().Gap(10).Padding(8, 0, 0, 0).Children(func() {
			if src, st := globalPosterCache.get(det.Pic, app.requestRedraw); st == posterReady && src != nil {
				ui.Image(c, src).Width(140).Height(196).Radius(tok.BorderRadiusLG)
			}

			display.Text(c, det.Name, display.TextProps{Heading: 5, Strong: true})

			ui.Row(c).Gap(6).Wrap().Children(func() {
				if det.Year != "" {
					display.Tag(c, det.Year, display.TagProps{Size: theme.Small})
				}
				if det.Area != "" {
					display.Tag(c, det.Area, display.TagProps{Size: theme.Small})
				}
				if det.TypeName != "" {
					display.Tag(c, det.TypeName, display.TagProps{Size: theme.Small, Color: display.TagInfo})
				}
				if det.Remarks != "" {
					display.Tag(c, det.Remarks, display.TagProps{Size: theme.Small, Color: display.TagSuccess})
				}
			})

			if det.Director != "" {
				display.Text(c, "导演："+det.Director, display.TextProps{Type: display.TextSecondary, FontSize: 12})
			}
			if det.Actor != "" {
				display.Text(c, "主演："+det.Actor, display.TextProps{Type: display.TextSecondary, FontSize: 12})
			}

			layout.Divider(c, layout.DividerProps{})

			desc := strings.TrimSpace(htmlTagRe.ReplaceAllString(det.Content, ""))
			if desc == "" {
				desc = "暂无剧情简介"
			}
			display.Text(c, desc, display.TextProps{
				Type:     display.TextSecondary,
				FontSize: 13,
			})
		})
	}).Grow(1).FillWidth()
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	sec := total % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", m, sec)
}

func ternaryStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
