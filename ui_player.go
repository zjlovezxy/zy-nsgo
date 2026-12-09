package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds())
	h := sec / 3600
	m := (sec % 3600) / 60
	ss := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, ss)
	}
	return fmt.Sprintf("%02d:%02d", m, ss)
}

func detailPlayerView(app *AppState) {
	ui.Shortcut(0, ui.KeyLeft, func() { app.player.SeekBy(-10 * time.Second) })
	ui.Shortcut(0, ui.KeyRight, func() { app.player.SeekBy(10 * time.Second) })
	ui.Shortcut(0, ui.KeyUp, func() { app.player.AdjustVolume(0.1) })
	ui.Shortcut(0, ui.KeyDown, func() { app.player.AdjustVolume(-0.1) })
	ui.Shortcut(0, ui.KeySpace, func() { app.player.TogglePause() })
	ui.Shortcut(0, ui.KeyEscape, func() { app.closePlayerWindow() })

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		// Top bar
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(10, 14),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(10),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Grow(1)).Children(func() {
				ui.Button("关闭").OnClick(func() { app.closePlayerWindow() })
				ui.Text(func() string {
					if d := app.detail.Get(); d != nil && d.Name != "" {
						return d.Name
					}
					return "正在加载影片..."
				}).Style(s.FontSize(15), s.FontWeight(s.Bold))
				ui.Dynamic(func() {
					det := app.detail.Get()
					if det == nil {
						return
					}
					li := app.activeLineIdx.Get()
					ei := app.activeEpIdx.Get()
					if li >= 0 && li < len(det.Sources) && ei >= 0 && ei < len(det.Sources[li].Episodes) {
						ui.Badge(det.Sources[li].Episodes[ei].Name)
					}
					if site := app.detailSite.Get(); site.Name != "" {
						ui.Badge(site.Name)
					}
				})
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Button("外置播放").OnClick(func() { app.openInExternalPlayer() })
				ui.Button(func() string {
					if app.playerAlwaysOnTop.Get() {
						return "已置顶"
					}
					return "置顶"
				}).OnClick(func() { app.togglePlayerAlwaysOnTop() })
				ui.Button("下载").OnClick(func() { app.downloadCurrentEpisode() })
				ui.Button(func() string {
					if app.isFav.Get() {
						return "已收藏"
					}
					return "收藏"
				}).OnClick(func() { app.toggleFavorite() })
				ui.Button("全屏").OnClick(func() { app.togglePlayerFullScreen() })
				ui.Button(func() string {
					if app.playerPanelOpen.Get() {
						return "收起选集"
					}
					return "选集"
				}).OnClick(func() {
					app.playerPanelOpen.Update(func(v bool) bool { return !v })
				})
			})
		})

		// Main body: video stage + side drawer
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			// Left video column
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
				// Video surface (native GPU-rendered AVFoundation / Media Foundation / GStreamer)
				ui.Box().Style(
					s.Width(s.Fill),
					s.Grow(1),
					s.Background(s.Hex("#07080a")),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Dynamic(func() {
						vp := app.player.Player.Get()
						if vp == nil {
							ui.Text("准备播放...").Style(s.TextColor(s.Palette.TextMuted))
							return
						}
						ui.Video(vp).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				})

				// Error banner
				ui.Show(func() bool { return app.player.Error.Get() != "" }, func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(8, 14), s.Background(s.Hex("#3a1518")), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(func() string { return "播放提示: " + app.player.Error.Get() }).Style(s.FontSize(12.5), s.TextColor(s.Hex("#ff8080")))
					})
				})

				// Auto-dismissing download / external player notice
				ui.Show(func() bool { return app.downloadMsg.Get() != "" }, func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(7, 14), s.Background(s.Palette.Surface), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(app.downloadMsg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
						ui.Button("关闭").OnClick(func() { app.downloadMsg.Set("") })
					})
				})

				// Control bar
				ui.Column().Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(8), s.Background(s.Palette.Surface), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
					// Playback controls row
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.PrimaryButton(func() string {
								if vp := app.player.Player.Get(); vp != nil && vp.Playing() {
									return "暂停"
								}
								return "播放"
							}).OnClick(func() { app.player.TogglePause() })
							ui.Button("-10s").OnClick(func() { app.player.SeekBy(-10 * time.Second) })
							ui.Button("+10s").OnClick(func() { app.player.SeekBy(10 * time.Second) })
							ui.Button("上一集").OnClick(func() {
								li := app.activeLineIdx.Get()
								ei := app.activeEpIdx.Get()
								if ei > 0 {
									app.playEpisode(li, ei-1)
								}
							})
							ui.Button("下一集").OnClick(func() {
								li := app.activeLineIdx.Get()
								ei := app.activeEpIdx.Get()
								if det := app.detail.Get(); det != nil && li >= 0 && li < len(det.Sources) && ei+1 < len(det.Sources[li].Episodes) {
									app.playEpisode(li, ei+1)
								}
							})
							ui.Text(func() string {
								vp := app.player.Player.Get()
								if vp == nil {
									return "00:00 / 00:00"
								}
								return formatDuration(vp.Position()) + " / " + formatDuration(vp.Duration())
							}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})

						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Button(func() string {
								if app.player.Muted.Get() {
									return "取消静音"
								}
								return fmt.Sprintf("音量 %d%%", int(app.player.Volume.Get()*100))
							}).OnClick(func() { app.player.ToggleMute() })
							ui.Button("1.0x").OnClick(func() { app.player.SetRate(1.0) })
							ui.Button("1.5x").OnClick(func() { app.player.SetRate(1.5) })
							ui.Button("2.0x").OnClick(func() { app.player.SetRate(2.0) })
						})
					})
				})
			})

			// Right side drawer: episodes & info
			ui.Show(app.playerPanelOpen, func() {
				ui.Column().Style(s.Width(320), s.Height(s.Fill), s.Background(s.Palette.Surface), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(10), s.Gap(6), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
						ui.Button("选集列表").Style(s.Grow(1)).OnClick(func() { app.playerSideTab.Set("episodes") })
						ui.Button("影片简介").Style(s.Grow(1)).OnClick(func() { app.playerSideTab.Set("info") })
					})

					ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
							ui.Dynamic(func() {
								if app.detailLoading.Get() {
									ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
										ui.Spinner()
										ui.Text("正在加载影片详情...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
									})
									return
								}
								det := app.detail.Get()
								if det == nil {
									ui.Text("暂无影片信息").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
									return
								}

								if app.playerSideTab.Get() == "info" {
									ui.Text(det.Name).Style(s.FontSize(16), s.FontWeight(s.Bold))
									if det.Director != "" {
										ui.Text("导演: " + det.Director).Style(s.FontSize(12.5))
									}
									if det.Actor != "" {
										ui.Text("主演: " + det.Actor).Style(s.FontSize(12.5))
									}
									content := strings.TrimSpace(det.Content)
									if content == "" {
										content = "暂无简介"
									}
									ui.Text(content).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
									return
								}

								// Skip intro/outro quick controls
								ui.Column().Style(s.Width(s.Fill), s.Padding(10), s.Gap(6), s.Radius(8), s.Background(s.Palette.Background)).Children(func() {
									ui.Text(func() string {
										return fmt.Sprintf("片头跳过: %ds · 片尾跳过: %ds", app.player.SkipIntroSec.Get(), app.player.SkipOutroSec.Get())
									}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
									ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
										ui.Button("片头0s").OnClick(func() { app.player.SetSkipIntro(0) })
										ui.Button("片头90s").OnClick(func() { app.player.SetSkipIntro(90) })
										ui.Button("片尾0s").OnClick(func() { app.player.SetSkipOutro(0) })
										ui.Button("片尾90s").OnClick(func() { app.player.SetSkipOutro(90) })
									})
								})

								// Play lines
								activeLine := app.activeLineIdx.Get()
								activeEp := app.activeEpIdx.Get()
								ui.Text("播放线路").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
								ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
									for i, src := range det.Sources {
										li := i
										label := fmt.Sprintf("%s (%d)", src.Name, len(src.Episodes))
										if li == activeLine {
											ui.PrimaryButton(label).OnClick(func() { app.playEpisode(li, 0) })
										} else {
											ui.Button(label).OnClick(func() { app.playEpisode(li, 0) })
										}
									}
								})

								// Episodes header + Download All
								epTotal := 0
								if activeLine >= 0 && activeLine < len(det.Sources) {
									epTotal = len(det.Sources[activeLine].Episodes)
								}
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
									ui.Text(fmt.Sprintf("选集 (共 %d 集)", epTotal)).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
									ui.Button("下载全集").OnClick(func() { app.downloadAllEpisodes() })
								})

								if activeLine >= 0 && activeLine < len(det.Sources) {
									ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
										for j, ep := range det.Sources[activeLine].Episodes {
											ei := j
											if ei == activeEp {
												ui.PrimaryButton(ep.Name).OnClick(func() { app.playEpisode(activeLine, ei) })
											} else {
												ui.Button(ep.Name).OnClick(func() { app.playEpisode(activeLine, ei) })
											}
										}
									})
								}
							})
						})
					})
				})
			})
		})
	})
}
