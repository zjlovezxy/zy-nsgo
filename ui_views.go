package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/cms"
)

func RootView(app *AppState) {
	bar := ui.Current().TitleBar()

	navItem := func(id string, icon *ui.SVG, label string, countFn func() int) {
		activeFn := func() bool { return app.tab.Get() == id }
		ui.ButtonBase().Label(label).OnClick(func() { app.switchTab(id) }).Style(
			s.Width(s.Fill),
			s.Padding(8, 10),
			s.Gap(10),
			s.Radius(8),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if activeFn() {
					return s.Of(s.Background(colAccentSoft))
				}
				return s.Of(s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
			}),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(9), s.Grow(1), s.MinWidth(0)).Children(func() {
				svgIcon(icon, 15, s.Palette.TextMuted).Style(s.Dynamic(func() s.Attr {
					if activeFn() {
						return s.TextColor(s.Palette.Accent)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
				ui.Text(label).Style(
					s.FontSize(13.5),
					s.NoWrap(true),
					s.Dynamic(func() s.Attr {
						if activeFn() {
							return s.Of(s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
						}
						return s.Of(s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
					}),
				)
			})
			if countFn != nil {
				ui.Dynamic(func() {
					n := countFn()
					if n <= 0 {
						return
					}
					lobeTag(fmt.Sprintf("%d", n), tagNeutral)
				})
			}
		})
	}

	sectionTitle := func(txt string) {
		ui.Text(txt).Style(
			s.FontSize(11),
			s.FontWeight(s.Semibold),
			s.TextColor(colFaint),
			s.Padding(10, 10, 4, 10),
		)
	}

	ui.Themed(app.activeTheme).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Lobe-style Navigation Sidebar
			ui.Column().Style(
				s.Width(228),
				s.Height(s.Fill),
				s.Background(colSidebarBg),
				s.BorderWidth(0, 1, 0, 0),
				s.BorderColor(colLine),
				s.Padding(0, 12, 14, 12),
			).Children(func() {
				// Draggable top brand bar respecting OS traffic lights
				ui.Row().DragWindow().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Gap(10),
					s.Dynamic(func() s.Attr {
						b := bar.Get()
						topPad := max(b.Bottom+8, 16)
						return s.Padding(topPad, 8, 12, 8)
					}),
				).Children(func() {
					ui.Box().Style(
						s.Width(34),
						s.Height(34),
						s.Radius(10),
						ui.GradientFill(gradBrand),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Shadow(shadowCard),
					).Children(func() {
						svgIcon(icPlay, 15, colWhite)
					})
					ui.Column().Style(s.Gap(1)).Children(func() {
						ui.Text("ZyMyGo").Style(s.FontSize(15.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
						ui.Text("GPU 原生影院").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					})
				})

				sectionTitle("发现")
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					navItem(tabBrowse, icFilm, "影库浏览", nil)
					navItem(tabSearch, icSearch, "聚合搜索", nil)
				})

				sectionTitle("片单")
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					navItem(tabFavorites, icBookmark, "我的收藏", func() int { return len(app.favorites.Get()) })
					navItem(tabHistory, icClock, "观看历史", func() int { return len(app.history.Get()) })
				})

				sectionTitle("系统")
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					navItem(tabDownloads, icDownload, "下载管理", func() int { return len(app.downloadTasks.Get()) })
					navItem(tabSettings, icSettings, "源与设置", nil)
				})

				ui.Spacer()

				// Bottom proxy status & quick theme switcher
				ui.Column().Style(
					s.Width(s.Fill),
					s.PaddingTop(10),
					s.Gap(8),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(colLine),
				).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(7, 10),
						s.Radius(8),
						s.Background(s.Palette.Surface),
						s.BorderWidth(1),
						s.BorderColor(colLine),
						s.Align(s.Center),
						s.Gap(8),
					).Children(func() {
						ui.Box().Style(
							s.Width(7),
							s.Height(7),
							s.Radius(999),
							s.Dynamic(func() s.Attr {
								if app.useProxy.Get() {
									return s.Background(s.Palette.Success)
								}
								return s.Background(colFaint)
							}),
						)
						ui.Text(func() string {
							if app.useProxy.Get() {
								return "去广告代理运行中"
							}
							return "去广告代理已关闭"
						}).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
					})

					ui.Segmented(app.appearanceIdx, "深色", "浅色", "自动").
						FillEqually().
						Label("外观模式").
						OnChange(func() {
							app.applyAppearanceByIndex(app.appearanceIdx.Get())
						})
				})
			})

			// Main Content Area
			ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Background(s.Palette.Background)).Children(func() {
				ui.DynamicOn(app.tab.Get, func(tab string) {
					switch tab {
					case tabBrowse:
						browseView(app)
					case tabSearch:
						searchView(app)
					case tabFavorites:
						favoritesView(app)
					case tabHistory:
						historyView(app)
					case tabDownloads:
						downloadsView(app)
					case tabSettings:
						settingsView(app)
					}
				})
			})
		})
	})
}

func browseView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Top header with pagination
		lobePageHeader(
			"影库浏览",
			func() string {
				site, ok := app.findSite(app.selectedSiteKey.Get())
				if !ok {
					return "选择或添加一个片源即可浏览最新片库"
				}
				return fmt.Sprintf("当前站点：%s · 共 %d 部影片 · 第 %d / %d 页", site.Name, len(app.videos.Get()), app.page.Get(), app.pageCount.Get())
			},
			func() {
				lobeIconBtn(icRefresh, "刷新当前页", 30, false, func() {
					if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
						app.loadPage(site, app.selectedCatID.Get(), app.page.Get())
					}
				})
				lobeBtn(icChevronLeft, "上一页", btnOutline, func() {
					if site, ok := app.findSite(app.selectedSiteKey.Get()); ok && app.page.Get() > 1 {
						app.loadPage(site, app.selectedCatID.Get(), app.page.Get()-1)
					}
				})
				ui.Text(func() string {
					return fmt.Sprintf("%d / %d", app.page.Get(), app.pageCount.Get())
				}).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Padding(0, 4))
				lobeBtn(icChevronRight, "下一页", btnOutline, func() {
					if site, ok := app.findSite(app.selectedSiteKey.Get()); ok && app.page.Get() < app.pageCount.Get() {
						app.loadPage(site, app.selectedCatID.Get(), app.page.Get()+1)
					}
				})
			},
		)

		// Filter bar: Sites + Categories
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(12, 24),
			s.Gap(10),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(colLine),
		).Children(func() {
			// Active sites row
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text("片源").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Overflow(s.ScrollX)).Children(func() {
					ui.Dynamic(func() {
						sites := app.activeSites()
						if len(sites) == 0 {
							ui.Text("尚未启用任何片源").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
							return
						}
						cur := app.selectedSiteKey.Get()
						for _, st := range sites {
							site := st
							lobePill(site.Name, site.Key == cur, func() { app.selectSite(site.Key) })
						}
					})
				})
			})

			// Categories row
			ui.Dynamic(func() {
				cats := app.categories.Get()
				if len(cats) == 0 {
					return
				}
				curCat := app.selectedCatID.Get()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text("分类").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Overflow(s.ScrollX)).Children(func() {
						lobePill("全部", curCat == "", func() {
							if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
								app.loadPage(site, "", 1)
							}
						})
						for _, c := range cats {
							cat := c
							lobePill(cat.Name, cat.ID == curCat, func() {
								if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
									app.loadPage(site, cat.ID, 1)
								}
							})
						}
					})
				})
			})
		})

		// Poster grid body
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24, 32, 24), s.Gap(16)).Children(func() {
				ui.Show(func() bool { return app.statusMsg.Get() != "" }, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 14),
						s.Radius(10),
						s.Background(colDangerSoft),
						s.Align(s.Center),
						s.Gap(8),
					).Children(func() {
						svgIcon(icInfo, 15, s.Palette.Danger)
						ui.Text(app.statusMsg).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Danger))
					})
				})

				ui.Dynamic(func() {
					if app.loading.Get() {
						posterSkeletonGrid(12)
						return
					}
					if len(app.activeSites()) == 0 {
						lobeEmptyState(
							icFilm,
							"尚未配置可用片源",
							"请先在「源与设置」中添加 Apple CMS T1/T2 片源或导入 JSON 订阅。",
							func() {
								lobeBtn(icPlus, "前往添加片源", btnPrimary, func() { app.switchTab(tabSettings) })
							},
						)
						return
					}
					vids := app.videos.Get()
					if len(vids) == 0 {
						lobeEmptyState(icFilm, "暂无影片数据", "切换其他分类或刷新片源试试。", nil)
						return
					}
					site, ok := app.findSite(app.selectedSiteKey.Get())
					if !ok {
						return
					}

					ui.Box().Style(
						s.Width(s.Fill),
						s.Columns(s.RepeatAutoFill(s.Fr(1).Min(164))),
						s.Gap(16),
					).Children(func() {
						for _, v := range vids {
							item := v
							meta := strings.Trim(strings.Join(nonEmpty(item.Year, item.Area, item.TypeName), " · "), " ·")
							posterCard(app.posters, item.Pic, item.Name, item.Remarks, meta, "", func() {
								app.openDetail(site, item.ID)
							}, nil)
						}
					})
				})
			})
		})
	})
}

func searchView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		lobePageHeader("聚合搜索", func() string {
			return fmt.Sprintf("并发检索已启用的 %d 个片源", len(app.activeSites()))
		}, nil)

		// Search controls bar
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(14, 24),
			s.Gap(12),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(colLine),
		).Children(func() {
			// Elevated search input box
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(6, 10),
				s.Radius(12),
				s.Background(colElevatedBg),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Shadow(shadowCard),
				s.Align(s.Center),
				s.Gap(10),
			).Children(func() {
				svgIcon(icSearch, 16, s.Palette.TextMuted)
				ui.TextInput(app.searchQuery).
					Placeholder("输入片名、演员或导演关键字，按回车开始搜索...").
					OnSubmit(func() { app.runSearch(app.searchQuery.Get()) }).
					Style(s.Grow(1), s.Background(s.Transparent), s.BorderWidth(0))
				ui.Show(func() bool { return app.searchQuery.Get() != "" }, func() {
					lobeIconBtn(icX, "清空关键字", 26, false, func() {
						app.searchQuery.Set("")
						app.searchResults.Set(nil)
					})
				})
				lobeBtnDyn(
					icSearch,
					func() string {
						if app.searching.Get() {
							return "搜索中..."
						}
						return "搜索"
					},
					func() btnVariant { return btnPrimary },
					func() { app.runSearch(app.searchQuery.Get()) },
				)
			})

			// Group filter + group-by-title switch
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
				ui.Dynamic(func() {
					groups := app.siteGroups()
					if len(groups) == 0 {
						ui.Spacer()
						return
					}
					activeGrp := app.searchGroupFilter.Get()
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true), s.Grow(1)).Children(func() {
						ui.Text("分组").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						lobePill("全部分组", activeGrp == "", func() { app.selectSearchGroup("") })
						for _, g := range groups {
							grp := g
							lobePill(grp, activeGrp == grp, func() { app.selectSearchGroup(grp) })
						}
					})
				})
				ui.Switch(app.searchGroupByName, "按片名分组").Label("按片名分组")
			})

			// Source scope row
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Text("范围").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Overflow(s.ScrollX)).Children(func() {
					ui.Dynamic(func() {
						sites := app.sites.Get()
						selected := app.searchSelectedKeys.Get()
						lobePill("全部启用源", len(selected) == 0, func() {
							app.searchGroupFilter.Set("")
							app.selectSearchAllSites()
						})
						for _, st := range sites {
							site := st
							isSel := selected[site.Key]
							label := site.Name
							if isSel {
								label = "✓ " + site.Name
							}
							lobePill(label, isSel, func() {
								app.searchGroupFilter.Set("")
								app.toggleSearchSite(site.Key)
							})
						}
					})
				})
			})
		})

		// Results scroll body
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24, 32, 24), s.Gap(20)).Children(func() {
				ui.Dynamic(func() {
					if app.searching.Get() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
								ui.Spinner()
								ui.Text("正在并发搜索片源...").Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
							})
							posterSkeletonGrid(6)
						})
						return
					}
					results := app.searchResults.Get()
					if len(results) == 0 {
						lobeEmptyState(icSearch, "聚合多源检索", "输入影片名称、演员或导演，即可在多个 CMS 片源中一键并发搜索并直接播放。", nil)
						return
					}

					if app.searchGroupByName.Get() {
						grouped := groupSearchResults(results)
						if len(grouped) == 0 {
							lobeEmptyState(icSearch, "未找到匹配影片", "尝试更换关键词或扩大搜索片源范围。", nil)
							return
						}
						for _, g := range grouped {
							grp := g
							meta := strings.Trim(strings.Join(nonEmpty(grp.Year, grp.Area, grp.Remarks), " · "), " ·")
							ui.Row().Style(
								s.Width(s.Fill),
								s.Padding(12),
								s.Gap(14),
								s.Radius(12),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1),
								s.BorderColor(colLine),
								s.Shadow(shadowCard),
								s.Align(s.Center),
							).Children(func() {
								posterBox(app.posters, grp.Pic, 280, s.Px(80), s.Px(116), 0, 8, "", "", false)
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
										ui.Text(grp.Name).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.MaxLines(1), s.Ellipsis("…"))
										lobeTag(fmt.Sprintf("%d 个源", len(grp.Sources)), tagAccent)
									})
									if meta != "" {
										ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"))
									}
									ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
										for _, entry := range grp.Sources {
											e := entry
											label := e.Site.Name
											if e.Item.Remarks != "" {
												label += " · " + e.Item.Remarks
											}
											lobeBtn(icPlay, label, btnOutline, func() {
												app.openDetail(e.Site, e.Item.ID)
											})
										}
									})
								})
							})
						}
						return
					}

					// Per-site poster grid
					anyHits := false
					for _, r := range results {
						res := r
						if res.Err != nil || len(res.Items) == 0 {
							continue
						}
						anyHits = true
						ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text(res.Site.Name).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
								lobeTag(fmt.Sprintf("%d 条结果", len(res.Items)), tagAccent)
							})
							ui.Box().Style(
								s.Width(s.Fill),
								s.Columns(s.RepeatAutoFill(s.Fr(1).Min(164))),
								s.Gap(16),
							).Children(func() {
								for _, v := range res.Items {
									item := v
									meta := strings.Trim(strings.Join(nonEmpty(item.Year, item.Area, item.TypeName), " · "), " ·")
									posterCard(app.posters, item.Pic, item.Name, item.Remarks, meta, res.Site.Name, func() {
										app.openDetail(res.Site, item.ID)
									}, nil)
								}
							})
						})
					}
					if !anyHits {
						lobeEmptyState(icSearch, "未找到匹配影片", "尝试更换关键词或扩大搜索片源范围。", nil)
					}
				})
			})
		})
	})
}

func favoritesView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		lobePageHeader("我的收藏", func() string {
			return fmt.Sprintf("共收藏 %d 部影片", len(app.favorites.Get()))
		}, nil)

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24, 32, 24), s.Gap(16)).Children(func() {
				ui.Dynamic(func() {
					favs := app.favorites.Get()
					if len(favs) == 0 {
						lobeEmptyState(icBookmark, "暂无收藏影片", "在播放页点击「收藏」即可把喜欢的影片保存到这里。", nil)
						return
					}
					ui.Box().Style(
						s.Width(s.Fill),
						s.Columns(s.RepeatAutoFill(s.Fr(1).Min(164))),
						s.Gap(16),
					).Children(func() {
						for _, f := range favs {
							fav := f
							posterCard(app.posters, fav.VodPic, fav.VodName, fav.Remarks, fav.SiteKey, fav.SiteKey, func() {
								if site, ok := app.findSite(fav.SiteKey); ok {
									app.openDetail(site, fav.VodID)
								}
							}, func() {
								lobeBtn(icTrash, "移除收藏", btnGhost, func() {
									_ = app.store.RemoveFavorite(fav.SiteKey, fav.VodID)
									app.reloadFavorites()
								}).Style(s.Width(s.Fill))
							})
						}
					})
				})
			})
		})
	})
}

func historyView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		lobePageHeader("观看历史", func() string {
			return fmt.Sprintf("最近观看 %d 部 · 自动保存续播进度", len(app.history.Get()))
		}, nil)

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24, 32, 24), s.Gap(16)).Children(func() {
				ui.Dynamic(func() {
					hist := app.history.Get()
					if len(hist) == 0 {
						lobeEmptyState(icClock, "暂无观看历史", "播放过的剧集会自动记录进度，方便下次秒速续播。", nil)
						return
					}
					ui.Box().Style(
						s.Width(s.Fill),
						s.Columns(s.RepeatAutoFill(s.Fr(1).Min(360))),
						s.Gap(14),
					).Children(func() {
						for _, h := range hist {
							rec := h
							ratio := 0.0
							if rec.DurationMS > 0 && rec.PositionMS > 0 {
								ratio = float64(rec.PositionMS) / float64(rec.DurationMS)
								if ratio > 1 {
									ratio = 1
								}
							}
							posStr := formatDurationMS(rec.PositionMS)
							durStr := formatDurationMS(rec.DurationMS)

							ui.Row().Style(
								s.Width(s.Fill),
								s.Padding(12),
								s.Gap(14),
								s.Radius(12),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1),
								s.BorderColor(colLine),
								s.Shadow(shadowCard),
								s.Align(s.Center),
							).Children(func() {
								posterBox(app.posters, rec.VodPic, 240, s.Px(72), s.Px(104), 0, 8, "", "", false)
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(7)).Children(func() {
									ui.Text(rec.VodName).Style(s.FontSize(14.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.MaxLines(1), s.Ellipsis("…"))
									ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
										lobeTag(rec.SiteKey, tagOutline)
										if rec.EpisodeName != "" {
											lobeTag(rec.EpisodeName, tagAccent)
										}
									})
									ui.ProgressBar(ratio).Style(s.Width(s.Fill), s.Height(4), s.Radius(999), s.Background(colInsetBg))
									ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
										ui.Text(fmt.Sprintf("已看 %s / %s", posStr, durStr)).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
										lobeBtn(icPlay, "继续播放", btnPrimary, func() {
											if site, ok := app.findSite(rec.SiteKey); ok {
												app.openDetail(site, rec.VodID)
											}
										})
									})
								})
							})
						}
					})
				})
			})
		})
	})
}

func settingsView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		lobePageHeader("源与设置", func() string {
			return fmt.Sprintf("已配置 %d 个片源 · %d 个启用中", len(app.sites.Get()), len(app.activeSites()))
		}, nil)

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(880),
				s.MarginX(s.AutoMargin),
				s.Padding(20, 24, 36, 24),
				s.Gap(16),
			).Children(func() {
				// 1. Appearance & Playback
				lobeSectionCard(icSettings, "外观与播放", "自定义界面主题、去广告代理与外部播放器", nil, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 12),
						s.Radius(9),
						s.Background(colInsetBg),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Gap(12),
					).Children(func() {
						ui.Column().Style(s.Gap(2)).Children(func() {
							ui.Text("界面外观").Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
							ui.Text("支持深色影院、浅色画廊或跟随系统").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
						ui.Segmented(app.appearanceIdx, "深色", "浅色", "自动").
							Label("界面外观").
							OnChange(func() {
								app.applyAppearanceByIndex(app.appearanceIdx.Get())
							})
					})

					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 12),
						s.Radius(9),
						s.Background(colInsetBg),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Gap(12),
					).Children(func() {
						ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text("本地 m3u8 去广告代理").Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
								ui.Dynamic(func() {
									if app.useProxy.Get() {
										lobeTag("运行中", tagSuccess)
									} else {
										lobeTag("已停用", tagNeutral)
									}
								})
							})
							ui.Text("自动剥离 #EXT-X-DISCONTINUITY 贴片广告并修复伪装图片头 TS 切片").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
						ui.Switch(app.useProxy, "启用本地代理").OnChange(func() {
							app.setUseProxy(app.useProxy.Get())
						})
					})

					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 12),
						s.Radius(9),
						s.Background(colInsetBg),
						s.Align(s.Center),
						s.Gap(10),
					).Children(func() {
						ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text("外部播放器").Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
							ui.Text("填写应用名或命令（如 IINA、mpv、vlc），留空使用系统默认").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						})
						ui.TextInput(app.externalPlayer).Placeholder("IINA / mpv / vlc").OnSubmit(func() {
							app.saveExternalPlayer()
						}).Style(s.Width(170))
						lobeBtn(icCheck, "保存", btnOutline, func() { app.saveExternalPlayer() })
					})
				})

				// 2. Aria2 Download Config
				lobeSectionCard(icDownload, "Aria2 下载配置", "配置 Aria2 JSON-RPC 地址后，可在播放页一键推送下载", nil, func() {
					ui.TextInput(app.aria2RPCURL).Placeholder("http://127.0.0.1:6800/jsonrpc").Style(s.Width(s.Fill))
					ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						ui.TextInput(app.aria2Secret).Placeholder("RPC 密钥 Secret（可选）").Style(s.Width(220))
						ui.TextInput(app.aria2Dir).Placeholder("默认保存目录（可选）").Style(s.Grow(1))
					})
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
						lobeBtn(icActivity, "测试连接", btnOutline, func() { app.testAria2Connection() })
						lobeBtn(icCheck, "保存配置", btnPrimary, func() { app.saveAria2Settings() })
					})
					ui.Show(func() bool { return app.aria2Msg.Get() != "" }, func() {
						ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Radius(8), s.Background(colAccentSoft)).Children(func() {
							ui.Text(app.aria2Msg).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
						})
					})
				})

				// 3. Add single CMS site
				lobeSectionCard(icPlus, "添加 CMS 片源", "支持 T1 (XML) 与 T2 (JSON) 标准 Apple CMS 接口，可按分组管理", nil, func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						ui.TextInput(app.newSiteKey).Placeholder("Key（可选）").Style(s.Width(150))
						ui.TextInput(app.newSiteName).Placeholder("站点名称（如：量子资源）").Style(s.Grow(1))
						ui.TextInput(app.newSiteGroup).Placeholder("分组（如：综合、动漫）").Style(s.Width(170))
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.TextInput(app.newSiteAPI).Placeholder("https://.../api.php/provide/vod/").OnSubmit(func() { app.addSite() }).Style(s.Grow(1))
						lobeBtn(icPlus, "添加片源", btnPrimary, func() { app.addSite() })
					})
					ui.Show(func() bool { return app.settingsMsg.Get() != "" }, func() {
						ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Radius(8), s.Background(colAccentSoft)).Children(func() {
							ui.Text(app.settingsMsg).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
						})
					})
				})

				// 4. Bulk JSON Import
				lobeSectionCard(icBookmark, "批量导入片源 JSON", "兼容 zyfun 导出格式或标准站点对象数组", nil, func() {
					ui.TextArea(app.importJSON).Placeholder(`[{"key":"lz","name":"量子资源","group":"综合","api":"https://...","active":true}]`).Style(s.Width(s.Fill), s.Height(88))
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						lobeBtn(icCheck, "解析并导入 JSON", btnOutline, func() { app.importSitesFromInput() })
					})
				})

				// 5. Remote Subscription Sync
				lobeSectionCard(icRefresh, "远程订阅源同步", "填入远程片源 JSON 订阅链接，一键拉取并更新站点列表", nil, func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.TextInput(app.subURL).Placeholder("https://example.com/sites.json").OnSubmit(func() { app.syncSubscription() }).Style(s.Grow(1))
						lobeBtn(icRefresh, "拉取并同步", btnPrimary, func() { app.syncSubscription() })
					})
					ui.Show(func() bool { return app.subMsg.Get() != "" }, func() {
						ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Radius(8), s.Background(colAccentSoft)).Children(func() {
							ui.Text(app.subMsg).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
						})
					})
				})

				// 6. Backup & Restore
				lobeSectionCard(icArchive, "备份与恢复", "一键导出或恢复全部片源、收藏、观看历史与设置", nil, func() {
					ui.TextArea(app.backupJSON).Placeholder("点击「生成备份 JSON」导出完整数据，或粘贴备份 JSON 后点击「从 JSON 恢复」...").Style(s.Width(s.Fill), s.Height(88))
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
						lobeBtn(icDownload, "生成备份 JSON", btnOutline, func() { app.exportBackup() })
						lobeBtn(icCheck, "从 JSON 恢复", btnPrimary, func() { app.importBackup() })
					})
					ui.Show(func() bool { return app.backupMsg.Get() != "" }, func() {
						ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Radius(8), s.Background(colAccentSoft)).Children(func() {
							ui.Text(app.backupMsg).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
						})
					})
				})

				// 7. Configured Sites & Health Monitor
				lobeSectionCard(
					icFilm,
					"已配置片源",
					"监测片源可用性、一键关闭失败源，或单独管理每个站点",
					func() {
						lobeBtnDyn(
							icActivity,
							func() string {
								if app.siteChecking.Get() {
									return "监测中..."
								}
								return "一键监测"
							},
							func() btnVariant { return btnSubtle },
							func() { app.checkAllSites() },
						)
						lobeBtnDyn(
							icPower,
							func() string {
								n := app.failedActiveSiteCount()
								if n > 0 {
									return fmt.Sprintf("关闭失败源 (%d)", n)
								}
								return "关闭失败源"
							},
							func() btnVariant {
								if app.failedActiveSiteCount() > 0 {
									return btnDanger
								}
								return btnOutline
							},
							func() { app.disableFailedSites() },
						)
						ui.Dynamic(func() {
							lobeTag(fmt.Sprintf("%d 个站点", len(app.sites.Get())), tagNeutral)
						})
					},
					func() {
						ui.Dynamic(func() {
							sites := app.sites.Get()
							healthMap := app.siteHealth.Get()
							if len(sites) == 0 {
								ui.Text("尚未配置任何 CMS 片源，请在上方添加或导入。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
								return
							}
							ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
								for i, st := range sites {
									idx := i
									site := st
									res := healthMap[site.Key]
									dotColor := colFaint
									if res.Status == cms.HealthFailed {
										dotColor = s.Palette.Danger
									} else if site.Active {
										dotColor = s.Palette.Success
									}

									ui.Row().Style(
										s.Width(s.Fill),
										s.Padding(10, 12),
										s.Radius(10),
										s.Background(colInsetBg),
										s.BorderWidth(1),
										s.BorderColor(colLine),
										s.Align(s.Center),
										s.Gap(12),
									).Children(func() {
										ui.Box().Style(s.Width(8), s.Height(8), s.Radius(999), s.Background(dotColor))
										ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
											ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
												ui.Text(site.Name).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
												lobeTag(site.Key, tagOutline)
												if site.Group != "" {
													lobeTag(site.Group, tagAccent)
												}
												switch res.Status {
												case cms.HealthChecking:
													lobeTag("检测中...", tagNeutral)
												case cms.HealthOK:
													lobeTag(fmt.Sprintf("正常 %dms", res.LatencyMS), tagSuccess)
												case cms.HealthFailed:
													lobeTag("失败", tagDanger)
												}
											})
											ui.Text(site.API).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Ellipsis("…"))
										})
										lobeIconBtn(icRefresh, "检测 "+site.Name, 28, false, func() { app.checkSingleSite(site) })
										ui.ButtonBase().Label("切换启用").OnClick(func() { app.toggleSiteActive(site, idx) }).Style(
											s.Padding(4, 10),
											s.Radius(999),
											s.BorderWidth(1),
											s.Cursor(s.CursorPointer),
											s.Dynamic(func() s.Attr {
												if site.Active {
													return s.Of(s.Background(colSuccessSoft), s.BorderColor(s.Palette.Success))
												}
												return s.Of(s.Background(s.Palette.Surface), s.BorderColor(colLine))
											}),
										).Children(func() {
											txt := "已关闭"
											col := s.Palette.TextMuted
											if site.Active {
												txt = "已启用"
												col = s.Palette.Success
											}
											ui.Text(txt).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(col))
										})
										lobeIconBtn(icTrash, "删除 "+site.Name, 28, false, func() { app.deleteSite(site.Key) })
									})
								}
							})
						})
					},
				)
			})
		})
	})
}

func nonEmpty(vals ...string) []string {
	var out []string
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func formatDurationMS(ms int64) string {
	if ms <= 0 {
		return "00:00"
	}
	sec := ms / 1000
	h := sec / 3600
	m := (sec % 3600) / 60
	ss := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, ss)
	}
	return fmt.Sprintf("%02d:%02d", m, ss)
}
