package main

import (
	"fmt"
	"math"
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
	bar := ui.Current().TitleBar()
	skipOpts := []string{"不跳过", "30 秒", "60 秒", "90 秒", "120 秒", "150 秒"}
	rateOpts := []string{"1.0x", "1.25x", "1.5x", "2.0x"}

	ui.Shortcut(0, ui.KeyLeft, func() { app.player.SeekBy(-10 * time.Second) })
	ui.Shortcut(0, ui.KeyRight, func() { app.player.SeekBy(10 * time.Second) })
	ui.Shortcut(0, ui.KeyUp, func() {
		app.player.AdjustVolume(0.1)
		app.playerVolPct.Set(math.Round(app.player.Volume.Get() * 100))
	})
	ui.Shortcut(0, ui.KeyDown, func() {
		app.player.AdjustVolume(-0.1)
		if app.player.Muted.Get() {
			app.playerVolPct.Set(0)
		} else {
			app.playerVolPct.Set(math.Round(app.player.Volume.Get() * 100))
		}
	})
	ui.Shortcut(0, ui.KeySpace, func() { app.player.TogglePause() })
	ui.Shortcut(0, ui.KeyEscape, func() { app.closePlayerWindow() })

	ui.Themed(themeDark).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#07080A"))).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Top cinema bar respecting OS traffic lights
			ui.Row().DragWindow().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(10),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(colLine),
				s.Dynamic(func() s.Attr {
					b := bar.Get()
					leftPad := max(b.Left+8, 14)
					rightPad := max(b.Right+8, 14)
					return s.Padding(10, rightPad, 10, leftPad)
				}),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
					lobeBtn(icArrowLeft, "关闭", btnGhost, func() { app.closePlayerWindow() })
					ui.Text(func() string {
						if d := app.detail.Get(); d != nil && d.Name != "" {
							return d.Name
						}
						return "正在加载影片..."
					}).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.MaxLines(1), s.Ellipsis("…"))
					ui.Dynamic(func() {
						det := app.detail.Get()
						if det == nil {
							return
						}
						li := app.activeLineIdx.Get()
						ei := app.activeEpIdx.Get()
						if li >= 0 && li < len(det.Sources) && ei >= 0 && ei < len(det.Sources[li].Episodes) {
							lobeTag(det.Sources[li].Episodes[ei].Name, tagAccent)
						}
						if site := app.detailSite.Get(); site.Name != "" {
							lobeTag(site.Name, tagOutline)
						}
					})
				})

				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					lobeBtn(icExternalLink, "外置播放", btnOutline, func() { app.openInExternalPlayer() })
					lobeBtnDyn(
						icPin,
						func() string {
							if app.playerAlwaysOnTop.Get() {
								return "已置顶"
							}
							return "置顶"
						},
						func() btnVariant {
							if app.playerAlwaysOnTop.Get() {
								return btnPrimary
							}
							return btnOutline
						},
						func() { app.togglePlayerAlwaysOnTop() },
					)
					lobeBtn(icDownload, "下载", btnOutline, func() { app.downloadCurrentEpisode() })
					lobeBtnDyn(
						icHeart,
						func() string {
							if app.isFav.Get() {
								return "已收藏"
							}
							return "收藏"
						},
						func() btnVariant {
							if app.isFav.Get() {
								return btnPrimary
							}
							return btnOutline
						},
						func() { app.toggleFavorite() },
					)
					lobeBtnDyn(
						icPanelRight,
						func() string { return "选集" },
						func() btnVariant {
							if app.playerPanelOpen.Get() {
								return btnSubtle
							}
							return btnOutline
						},
						func() { app.playerPanelOpen.Update(func(v bool) bool { return !v }) },
					)
				})
			})

			// Body: video stage + side drawer
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				// Left video column
				ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
					// GPU Video stage with overlays
					ui.ZStack().Style(
						s.Width(s.Fill),
						s.Grow(1),
						s.MinHeight(240),
						s.Background(s.Hex("#07080A")),
					).Children(func() {
						ui.Dynamic(func() {
							vp := app.player.Player.Get()
							if vp != nil {
								ui.Video(vp).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
							}
						})

						// Loading / Buffering pill overlay
						ui.Dynamic(func() {
							vp := app.player.Player.Get()
							errStr := app.player.Error.Get()
							if errStr != "" {
								return
							}
							status := ""
							if vp == nil {
								status = "准备播放..."
							} else if !vp.Ready() {
								status = "正在连接视频流..."
							} else if vp.Buffering() {
								status = "正在缓冲..."
							}
							if status == "" {
								return
							}
							ui.Row().Style(
								s.Padding(8, 14),
								s.Radius(999),
								s.Background(colGlassDark),
								s.BorderWidth(1),
								s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
								s.Align(s.Center),
								s.Gap(8),
							).Children(func() {
								ui.Spinner()
								ui.Text(status).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(colWhite))
							})
						})

						// Floating bottom-center auto-dismissing toast overlay
						ui.Show(func() bool { return app.downloadMsg.Get() != "" }, func() {
							ui.Box().Style(
								s.Position(s.Absolute),
								s.Bottom(14),
								s.Left(16),
								s.Right(16),
								s.Align(s.Center),
								s.Justify(s.Center),
							).Children(func() {
								ui.Row().Style(
									s.Padding(8, 14),
									s.Radius(999),
									s.Background(colGlassDark),
									s.BorderWidth(1),
									s.BorderColor(s.RGBA(255, 255, 255, 0.16)),
									s.Shadow(shadowCard),
									s.Align(s.Center),
									s.Gap(8),
								).Children(func() {
									svgIcon(icDownload, 14, s.Palette.Accent)
									ui.Text(app.downloadMsg).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(colWhite))
									lobeIconBtn(icX, "关闭提示", 22, false, func() { app.downloadMsg.Set("") })
								})
							})
						})
					})

					// Error banner
					ui.Show(func() bool { return app.player.Error.Get() != "" }, func() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(8, 16),
							s.Background(colDangerSoft),
							s.Align(s.Center),
							s.Gap(8),
						).Children(func() {
							svgIcon(icInfo, 15, s.Palette.Danger)
							ui.Text(func() string { return "播放提示: " + app.player.Error.Get() }).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Danger))
						})
					})

					// Bottom cinema control bar
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(10, 16, 12, 16),
						s.Gap(8),
						s.Background(s.Palette.Surface),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(colLine),
					).Children(func() {
						// Seek scrubber bound to active VideoPlayer
						ui.Dynamic(func() {
							vp := app.player.Player.Get()
							if vp == nil {
								return
							}
							durSec := vp.Duration().Seconds()
							if durSec <= 1 {
								return
							}
							ui.Watch(func() float64 { return vp.Position().Seconds() }, func(v, _ float64) {
								app.playerSeekSec.Set(v)
							})
							ui.Slider(app.playerSeekSec, 0, durSec).Label("播放进度").Style(s.Width(s.Fill)).OnChange(func() {
								target := app.playerSeekSec.Get()
								if math.Abs(target-vp.Position().Seconds()) > 0.3 {
									vp.Seek(time.Duration(target * float64(time.Second)))
								}
							})
						})

						// Controls row
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
							// Left playback buttons + time
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								lobeBtnDyn(
									icPlay,
									func() string {
										if vp := app.player.Player.Get(); vp != nil && vp.Playing() {
											return "暂停"
										}
										return "播放"
									},
									func() btnVariant {
										if vp := app.player.Player.Get(); vp != nil && vp.Playing() {
											return btnOutline
										}
										return btnPrimary
									},
									func() { app.player.TogglePause() },
								)
								lobeIconBtn(icRotateCcw, "快退 10 秒", 28, false, func() { app.player.SeekBy(-10 * time.Second) })
								lobeIconBtn(icRotateCw, "快进 10 秒", 28, false, func() { app.player.SeekBy(10 * time.Second) })
								lobeIconBtn(icSkipBack, "上一集", 28, false, func() {
									li := app.activeLineIdx.Get()
									ei := app.activeEpIdx.Get()
									if ei > 0 {
										app.playEpisode(li, ei-1)
									}
								})
								lobeIconBtn(icSkipForward, "下一集", 28, false, func() {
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
								}).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Padding(0, 6))
							})

							// Right volume, speed & fullscreen
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Dynamic(func() {
									muted := app.player.Muted.Get()
									icon := icVolume2
									label := "静音"
									if muted {
										icon = icVolumeX
										label = "取消静音"
									}
									lobeIconBtn(icon, label, 28, muted, func() {
										app.player.ToggleMute()
										if app.player.Muted.Get() {
											app.playerVolPct.Set(0)
										} else {
											app.playerVolPct.Set(math.Round(app.player.Volume.Get() * 100))
										}
									})
								})
								ui.Slider(app.playerVolPct, 0, 100).Label("音量").Style(s.Width(84)).OnChange(func() {
									v := app.playerVolPct.Get()
									app.player.SetVolume(v / 100.0)
								})
								ui.Text(func() string {
									if app.player.Muted.Get() {
										return "静音"
									}
									return fmt.Sprintf("%d%%", int(math.Round(app.player.Volume.Get()*100)))
								}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.Width(34))

								ui.Select(app.playerRateLabel, rateOpts).Label("倍速").Style(s.Width(78)).OnChange(func() {
									app.player.SetRate(rateFromLabel(app.playerRateLabel.Get()))
								})
								lobeIconBtn(icMaximize, "全屏", 28, false, func() { app.togglePlayerFullScreen() })
							})
						})
					})
				})

				// Right side drawer: episodes & detail poster/info
				ui.Show(app.playerPanelOpen, func() {
					ui.Column().Style(
						s.Width(344),
						s.Height(s.Fill),
						s.Background(s.Palette.Surface),
						s.BorderWidth(0, 0, 0, 1),
						s.BorderColor(colLine),
					).Children(func() {
						// Drawer tab bar
						ui.Row().Style(
							s.Width(s.Fill),
							s.Padding(12, 14),
							s.Gap(8),
							s.BorderWidth(0, 0, 1, 0),
							s.BorderColor(colLine),
						).Children(func() {
							lobeBtnDyn(nil, func() string { return "选集列表" }, func() btnVariant {
								if app.playerSideTab.Get() == "episodes" {
									return btnSubtle
								}
								return btnGhost
							}, func() { app.playerSideTab.Set("episodes") }).Style(s.Grow(1))
							lobeBtnDyn(nil, func() string { return "影片简介" }, func() btnVariant {
								if app.playerSideTab.Get() == "info" {
									return btnSubtle
								}
								return btnGhost
							}, func() { app.playerSideTab.Set("info") }).Style(s.Grow(1))
						})

						ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(16)).Children(func() {
								ui.Dynamic(func() {
									if app.detailLoading.Get() {
										ui.Row().Style(s.Padding(32, 0), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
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
										// Hero poster + metadata
										ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
											posterBox(app.posters, det.Pic, 480, s.Px(96), s.Px(140), 0, 10, "", "", false)
											ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
												ui.Text(det.Name).Style(s.FontSize(15.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.MaxLines(3), s.Ellipsis("…"))
												ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
													if det.Year != "" {
														lobeTag(det.Year, tagNeutral)
													}
													if det.Area != "" {
														lobeTag(det.Area, tagNeutral)
													}
													if det.TypeName != "" {
														lobeTag(det.TypeName, tagNeutral)
													}
													if det.Remarks != "" {
														lobeTag(det.Remarks, tagAccent)
													}
												})
											})
										})

										if det.Director != "" || det.Actor != "" {
											ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(10), s.Background(colInsetBg)).Children(func() {
												if d := strings.TrimSpace(det.Director); d != "" {
													ui.Text("导演").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colFaint))
													ui.Text(d).Style(s.FontSize(12.5), s.TextColor(s.Palette.Text))
												}
												if a := strings.TrimSpace(det.Actor); a != "" {
													ui.Text("主演").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colFaint))
													ui.Text(a).Style(s.FontSize(12.5), s.LineHeight(1.45), s.TextColor(s.Palette.Text))
												}
											})
										}

										ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
											ui.Text("剧情简介").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
											content := strings.TrimSpace(det.Content)
											if content == "" {
												content = "暂无简介"
											}
											ui.Text(content).Style(s.FontSize(12.5), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted))
										})
										return
									}

									// Episodes tab: Skip Intro/Outro card
									ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(10), s.Background(colInsetBg)).Children(func() {
										ui.Text("跳过片头 / 片尾").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
										ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
											ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
												ui.Text("片头").Style(s.FontSize(11), s.TextColor(colFaint))
												ui.Select(app.skipIntroLabel, skipOpts).Label("跳过片头").Style(s.Width(s.Fill)).OnChange(func() {
													app.player.SetSkipIntro(skipSecondsFromLabel(app.skipIntroLabel.Get()))
												})
											})
											ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
												ui.Text("片尾").Style(s.FontSize(11), s.TextColor(colFaint))
												ui.Select(app.skipOutroLabel, skipOpts).Label("跳过片尾").Style(s.Width(s.Fill)).OnChange(func() {
													app.player.SetSkipOutro(skipSecondsFromLabel(app.skipOutroLabel.Get()))
												})
											})
										})
									})

									// Play lines
									activeLine := app.activeLineIdx.Get()
									activeEp := app.activeEpIdx.Get()
									ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
										ui.Text("播放线路").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
										ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
											for i, src := range det.Sources {
												li := i
												label := fmt.Sprintf("%s (%d)", src.Name, len(src.Episodes))
												lobePill(label, li == activeLine, func() { app.playEpisode(li, 0) })
											}
										})
									})

									// Episodes grid
									epTotal := 0
									if activeLine >= 0 && activeLine < len(det.Sources) {
										epTotal = len(det.Sources[activeLine].Episodes)
									}
									ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
										ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
											ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
												ui.Text("选集").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
												ui.Text(fmt.Sprintf("共 %d 集", epTotal)).Style(s.FontSize(11.5), s.TextColor(colFaint))
											})
											lobeBtn(icDownload, "下载全集", btnGhost, func() { app.downloadAllEpisodes() })
										})

										if activeLine >= 0 && activeLine < len(det.Sources) {
											ui.Box().Style(
												s.Width(s.Fill),
												s.Columns(s.RepeatAutoFill(s.Fr(1).Min(72))),
												s.Gap(8),
											).Children(func() {
												for j, ep := range det.Sources[activeLine].Episodes {
													ei := j
													isCur := ei == activeEp
													bg := colInsetBg
													bd := colLine
													fg := s.Palette.Text
													hover := s.Palette.SurfaceHover
													if isCur {
														bg = s.Palette.Accent
														bd = s.Palette.Accent
														fg = s.Palette.AccentText
														hover = s.Palette.AccentHover
													}
													ui.ButtonBase().Label(ep.Name).OnClick(func() {
														app.playEpisode(activeLine, ei)
													}).Style(
														s.Width(s.Fill),
														s.Padding(8, 6),
														s.Radius(8),
														s.BorderWidth(1),
														s.BorderColor(bd),
														s.Background(bg),
														s.Align(s.Center),
														s.Justify(s.Center),
														s.Cursor(s.CursorPointer),
														s.Hover(s.Background(hover)),
													).Children(func() {
														ui.Text(ep.Name).Style(
															s.FontSize(12),
															s.FontWeight(s.Medium),
															s.TextColor(fg),
															s.MaxLines(1),
															s.Ellipsis("…"),
														)
													})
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
		})
	})
}
