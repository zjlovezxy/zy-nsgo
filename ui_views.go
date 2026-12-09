package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/cms"
)

func RootView(app *AppState) {
	navBtn := func(id, icon, label string) {
		ui.Dynamic(func() {
			active := app.tab.Get() == id
			bg := tokBgSidebar
			fg := tokTextSub
			if active {
				bg = tokAccentSoft
				fg = tokText
			}
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(9, 12),
				s.Gap(10),
				s.Align(s.Center),
				s.Radius(8),
				s.Background(bg),
			).OnClick(func() { app.switchTab(id) }).Children(func() {
				ui.Text(icon).Style(s.FontSize(14), s.TextColor(fg))
				ui.Text(label).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(fg))
			})
		})
	}

	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokBgLayout)).Children(func() {
		// Lobe-style Sidebar
		ui.Column().Style(
			s.Width(216),
			s.Height(s.Fill),
			s.Padding(16, 12),
			s.Gap(6),
			s.Background(tokBgSidebar),
			s.BorderWidth(0, 1, 0, 0),
			s.BorderColor(tokBorder),
		).Children(func() {
			ui.Row().Style(s.Padding(4, 8), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().Style(
					s.Width(32),
					s.Height(32),
					s.Radius(9),
					s.Background(tokAccent),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text("▶").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(tokText))
				})
				ui.Column().Style(s.Gap(1)).Children(func() {
					ui.Text("ZyMyGo").Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(tokText))
					ui.Text("GPU 原生影院").Style(s.FontSize(11), s.TextColor(tokTextMuted))
				})
			})

			ui.Box().Style(s.Height(10))
			navBtn(tabBrowse, "🎬", "影库浏览")
			navBtn(tabSearch, "🔍", "聚合搜索")
			navBtn(tabFavorites, "★", "我的收藏")
			navBtn(tabHistory, "◷", "观看历史")
			navBtn(tabDownloads, "⬇", "下载管理")
			navBtn(tabSettings, "⚙", "源与设置")

			ui.Box().Style(s.Grow(1))
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(8, 10),
				s.Radius(8),
				s.Background(tokBgContainer),
				s.BorderWidth(1),
				s.BorderColor(tokBorderSub),
				s.Align(s.Center),
				s.Gap(8),
			).Children(func() {
				ui.Text(func() string {
					if app.useProxy.Get() {
						return "● 去广告代理运行中"
					}
					return "○ 去广告代理已关闭"
				}).Style(s.FontSize(11.5), s.TextColor(tokSuccess))
			})
		})

		// Main area
		ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Background(tokBgLayout)).Children(func() {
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
}

func browseView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Header with sites & categories
		ui.Column().Style(s.Width(s.Fill), s.Padding(14, 24), s.Gap(10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("影库浏览").Style(s.FontSize(20), s.FontWeight(s.Bold))
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Button("上一页").OnClick(func() {
						if site, ok := app.findSite(app.selectedSiteKey.Get()); ok && app.page.Get() > 1 {
							app.loadPage(site, app.selectedCatID.Get(), app.page.Get()-1)
						}
					})
					ui.Text(func() string {
						return fmt.Sprintf("第 %d / %d 页", app.page.Get(), app.pageCount.Get())
					}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
					ui.Button("下一页").OnClick(func() {
						if site, ok := app.findSite(app.selectedSiteKey.Get()); ok && app.page.Get() < app.pageCount.Get() {
							app.loadPage(site, app.selectedCatID.Get(), app.page.Get()+1)
						}
					})
				})
			})

			// Active sites pills
			ui.Dynamic(func() {
				sites := app.activeSites()
				if len(sites) == 0 {
					ui.Text("尚未启用任何片源，请前往「源与设置」添加或导入。").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
					return
				}
				cur := app.selectedSiteKey.Get()
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for _, st := range sites {
						site := st
						if site.Key == cur {
							ui.PrimaryButton(site.Name).OnClick(func() { app.selectSite(site.Key) })
						} else {
							ui.Button(site.Name).OnClick(func() { app.selectSite(site.Key) })
						}
					}
				})
			})

			// Categories pills
			ui.Dynamic(func() {
				cats := app.categories.Get()
				if len(cats) == 0 {
					return
				}
				curCat := app.selectedCatID.Get()
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					if curCat == "" {
						ui.PrimaryButton("全部").OnClick(func() {
							if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
								app.loadPage(site, "", 1)
							}
						})
					} else {
						ui.Button("全部").OnClick(func() {
							if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
								app.loadPage(site, "", 1)
							}
						})
					}
					for _, c := range cats {
						cat := c
						if cat.ID == curCat {
							ui.PrimaryButton(cat.Name).OnClick(func() {
								if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
									app.loadPage(site, cat.ID, 1)
								}
							})
						} else {
							ui.Button(cat.Name).OnClick(func() {
								if site, ok := app.findSite(app.selectedSiteKey.Get()); ok {
									app.loadPage(site, cat.ID, 1)
								}
							})
						}
					}
				})
			})
		})

		// Video list
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
				ui.Show(func() bool { return app.statusMsg.Get() != "" }, func() {
					ui.Text(app.statusMsg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
				})
				ui.Dynamic(func() {
					if app.loading.Get() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Spinner()
							ui.Text("正在加载影片...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						})
						return
					}
					vids := app.videos.Get()
					if len(vids) == 0 {
						ui.Text("暂无影片数据").Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
						return
					}
					site, ok := app.findSite(app.selectedSiteKey.Get())
					if !ok {
						return
					}
					ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
						for _, v := range vids {
							item := v
							ui.Column().Style(
								s.Width(170),
								s.Padding(10),
								s.Gap(6),
								s.Radius(10),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							).OnClick(func() {
								app.openDetail(site, item.ID)
							}).Children(func() {
								ui.Text(item.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold))
								if item.Remarks != "" {
									ui.Badge(item.Remarks)
								}
								meta := strings.Trim(strings.Join([]string{item.Year, item.Area, item.TypeName}, " · "), " ·")
								if meta != "" {
									ui.Text(meta).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
								}
							})
						}
					})
				})
			})
		})
	})
}

func searchView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14, 24), s.Gap(10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.TextInput(app.searchQuery).Placeholder("输入片名、演员或导演关键字...").OnSubmit(func() {
					app.runSearch(app.searchQuery.Get())
				}).Style(s.Grow(1))
				ui.PrimaryButton("搜索").OnClick(func() {
					app.runSearch(app.searchQuery.Get())
				})
			})

			// Group filter & group-by-title switch
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
				ui.Dynamic(func() {
					groups := app.siteGroups()
					if len(groups) == 0 {
						ui.Box().Style(s.Grow(1))
						return
					}
					activeGrp := app.searchGroupFilter.Get()
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true), s.Grow(1)).Children(func() {
						ui.Text("分组:").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						if activeGrp == "" {
							ui.PrimaryButton("全部分组").OnClick(func() { app.selectSearchGroup("") })
						} else {
							ui.Button("全部分组").OnClick(func() { app.selectSearchGroup("") })
						}
						for _, g := range groups {
							grp := g
							if activeGrp == grp {
								ui.PrimaryButton(grp).OnClick(func() { app.selectSearchGroup(grp) })
							} else {
								ui.Button(grp).OnClick(func() { app.selectSearchGroup(grp) })
							}
						}
					})
				})
				ui.Switch(app.searchGroupByName, "按片名分组")
			})

			// Site filter pills
			ui.Dynamic(func() {
				sites := app.sites.Get()
				selected := app.searchSelectedKeys.Get()
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					ui.Text("范围:").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					if len(selected) == 0 {
						ui.PrimaryButton("全部启用源").OnClick(func() {
							app.searchGroupFilter.Set("")
							app.selectSearchAllSites()
						})
					} else {
						ui.Button("全部启用源").OnClick(func() {
							app.searchGroupFilter.Set("")
							app.selectSearchAllSites()
						})
					}
					for _, st := range sites {
						site := st
						if selected[site.Key] {
							ui.PrimaryButton("✓ " + site.Name).OnClick(func() {
								app.searchGroupFilter.Set("")
								app.toggleSearchSite(site.Key)
							})
						} else {
							ui.Button(site.Name).OnClick(func() {
								app.searchGroupFilter.Set("")
								app.toggleSearchSite(site.Key)
							})
						}
					}
				})
			})
		})

		// Results
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(12)).Children(func() {
				ui.Dynamic(func() {
					if app.searching.Get() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Spinner()
							ui.Text("正在并发搜索片源...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						})
						return
					}
					results := app.searchResults.Get()
					if len(results) == 0 {
						ui.Text("输入关键字即可在多个 CMS 片源中并发检索。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
						return
					}
					if app.searchGroupByName.Get() {
						grouped := groupSearchResults(results)
						if len(grouped) == 0 {
							ui.Text("未找到匹配影片").Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
							return
						}
						for _, g := range grouped {
							grp := g
							ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
									ui.Text(grp.Name).Style(s.FontSize(14.5), s.FontWeight(s.Bold))
									ui.Badge(fmt.Sprintf("%d 个源", len(grp.Sources)))
								})
								ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
									for _, entry := range grp.Sources {
										e := entry
										label := e.Site.Name
										if e.Item.Remarks != "" {
											label += " · " + e.Item.Remarks
										}
										ui.Button(label).OnClick(func() {
											app.openDetail(e.Site, e.Item.ID)
										})
									}
								})
							})
						}
						return
					}

					// Per-site display
					for _, r := range results {
						res := r
						if res.Err != nil || len(res.Items) == 0 {
							continue
						}
						ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							ui.Text(fmt.Sprintf("%s (%d)", res.Site.Name, len(res.Items))).Style(s.FontSize(14), s.FontWeight(s.Bold))
							ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
								for _, v := range res.Items {
									item := v
									ui.Button(item.Name).OnClick(func() {
										app.openDetail(res.Site, item.ID)
									})
								}
							})
						})
					}
				})
			})
		})
	})
}

func favoritesView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(16, 24), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text("我的收藏").Style(s.FontSize(20), s.FontWeight(s.Bold))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(10)).Children(func() {
				ui.Dynamic(func() {
					favs := app.favorites.Get()
					if len(favs) == 0 {
						ui.Text("暂无收藏影片").Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
						return
					}
					for _, f := range favs {
						fav := f
						ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
							ui.Column().Style(s.Gap(2)).Children(func() {
								ui.Text(fav.VodName).Style(s.FontSize(14), s.FontWeight(s.Bold))
								ui.Text(fav.SiteKey + " · " + fav.Remarks).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							})
							ui.Row().Style(s.Gap(6)).Children(func() {
								ui.PrimaryButton("播放").OnClick(func() {
									if site, ok := app.findSite(fav.SiteKey); ok {
										app.openDetail(site, fav.VodID)
									}
								})
								ui.Button("取消收藏").OnClick(func() {
									_ = app.store.RemoveFavorite(fav.SiteKey, fav.VodID)
									app.reloadFavorites()
								})
							})
						})
					}
				})
			})
		})
	})
}

func historyView(app *AppState) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(16, 24), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text("观看历史").Style(s.FontSize(20), s.FontWeight(s.Bold))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(10)).Children(func() {
				ui.Dynamic(func() {
					hist := app.history.Get()
					if len(hist) == 0 {
						ui.Text("暂无观看历史").Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
						return
					}
					for _, h := range hist {
						rec := h
						ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
							ui.Column().Style(s.Gap(2)).Children(func() {
								ui.Text(rec.VodName).Style(s.FontSize(14), s.FontWeight(s.Bold))
								ui.Text(fmt.Sprintf("%s · %s", rec.SiteKey, rec.EpisodeName)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							})
							ui.PrimaryButton("继续播放").OnClick(func() {
								if site, ok := app.findSite(rec.SiteKey); ok {
									app.openDetail(site, rec.VodID)
								}
							})
						})
					}
				})
			})
		})
	})
}

func settingsView(app *AppState) {
	card := func(title, subtitle string, body func()) {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Bold))
				if subtitle != "" {
					ui.Text(subtitle).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				}
			})
			body()
		})
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(16, 24), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text("源与设置").Style(s.FontSize(20), s.FontWeight(s.Bold))
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(14)).Children(func() {
				// Playback & Proxy & External Player
				card("播放与代理", "配置本地去广告代理与外部播放器", func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("本地 m3u8 去广告代理").Style(s.FontSize(13.5))
						ui.Button(func() string {
							if app.useProxy.Get() {
								return "已启用（点击关闭）"
							}
							return "已停用（点击启用）"
						}).OnClick(func() { app.setUseProxy(!app.useProxy.Get()) })
					})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.TextInput(app.externalPlayer).Placeholder("外部播放器（如 IINA / mpv / vlc，留空用系统默认）").Style(s.Grow(1))
						ui.Button("保存").OnClick(func() { app.saveExternalPlayer() })
					})
				})

				// Aria2 config
				card("Aria2 下载配置", "配置 Aria2 JSON-RPC 地址后可在播放页推送下载", func() {
					ui.TextInput(app.aria2RPCURL).Placeholder("http://127.0.0.1:6800/jsonrpc").Style(s.Width(s.Fill))
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.TextInput(app.aria2Secret).Placeholder("RPC Secret（可选）").Style(s.Width(220))
						ui.TextInput(app.aria2Dir).Placeholder("保存目录（可选）").Style(s.Grow(1))
					})
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Button("测试连接").OnClick(func() { app.testAria2Connection() })
						ui.PrimaryButton("保存配置").OnClick(func() { app.saveAria2Settings() })
					})
					ui.Show(func() bool { return app.aria2Msg.Get() != "" }, func() {
						ui.Text(app.aria2Msg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
					})
				})

				// Add single site
				card("添加 CMS 片源", "支持 T1 (XML) 与 T2 (JSON) Apple CMS 接口", func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.TextInput(app.newSiteKey).Placeholder("Key（可选）").Style(s.Width(150))
						ui.TextInput(app.newSiteName).Placeholder("站点名称").Style(s.Grow(1))
						ui.TextInput(app.newSiteGroup).Placeholder("分组（如：综合、动漫）").Style(s.Width(170))
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.TextInput(app.newSiteAPI).Placeholder("https://.../api.php/provide/vod/").Style(s.Grow(1))
						ui.PrimaryButton("添加片源").OnClick(func() { app.addSite() })
					})
					ui.Show(func() bool { return app.settingsMsg.Get() != "" }, func() {
						ui.Text(app.settingsMsg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
					})
				})

				// Bulk JSON import
				card("批量导入片源 JSON", "兼容 zyfun 导出格式或标准站点数组", func() {
					ui.TextArea(app.importJSON).Placeholder(`[{"key":"lz","name":"量子资源","group":"综合","api":"https://...","active":true}]`).Style(s.Width(s.Fill), s.Height(80))
					ui.Button("解析并导入 JSON").OnClick(func() { app.importSitesFromInput() })
				})

				// Remote subscription sync
				card("远程订阅源同步", "填入远程 JSON 订阅链接一键拉取更新片源", func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.TextInput(app.subURL).Placeholder("https://example.com/sites.json").Style(s.Grow(1))
						ui.PrimaryButton("拉取并同步").OnClick(func() { app.syncSubscription() })
					})
					ui.Show(func() bool { return app.subMsg.Get() != "" }, func() {
						ui.Text(app.subMsg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
					})
				})

				// Backup & Restore
				card("备份与恢复", "一键导出或恢复全部片源、收藏、历史与设置", func() {
					ui.TextArea(app.backupJSON).Placeholder("点击「生成备份 JSON」或粘贴备份内容后恢复...").Style(s.Width(s.Fill), s.Height(80))
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Button("生成备份 JSON").OnClick(func() { app.exportBackup() })
						ui.PrimaryButton("从 JSON 恢复").OnClick(func() { app.importBackup() })
					})
					ui.Show(func() bool { return app.backupMsg.Get() != "" }, func() {
						ui.Text(app.backupMsg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
					})
				})

				// Configured sites list with health check & one-click disable failed
				card("已配置片源", "监测片源可用性、一键关闭失败源或单独管理", func() {
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Button(func() string {
							if app.siteChecking.Get() {
								return "监测中..."
							}
							return "一键监测"
						}).OnClick(func() { app.checkAllSites() })
						ui.Button(func() string {
							n := app.failedActiveSiteCount()
							if n > 0 {
								return fmt.Sprintf("关闭失败源 (%d)", n)
							}
							return "一键关闭失败源"
						}).OnClick(func() { app.disableFailedSites() })
					})

					ui.Dynamic(func() {
						sites := app.sites.Get()
						healthMap := app.siteHealth.Get()
						if len(sites) == 0 {
							ui.Text("尚未配置任何片源").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
							return
						}
						for i, st := range sites {
							idx := i
							site := st
							res := healthMap[site.Key]
							ui.Row().Style(s.Width(s.Fill), s.Padding(10), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Radius(8), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
								ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
										ui.Text(site.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold))
										ui.Badge(site.Key)
										if site.Group != "" {
											ui.Badge(site.Group)
										}
										switch res.Status {
										case cms.HealthChecking:
											ui.Badge("检测中...")
										case cms.HealthOK:
											ui.Badge(fmt.Sprintf("正常 %dms", res.LatencyMS))
										case cms.HealthFailed:
											ui.Badge("失败")
										}
									})
									ui.Text(site.API).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
								})
								ui.Row().Style(s.Gap(6)).Children(func() {
									ui.Button("检测").OnClick(func() { app.checkSingleSite(site) })
									ui.Button(func() string {
										if site.Active {
											return "已启用"
										}
										return "已关闭"
									}).OnClick(func() { app.toggleSiteActive(site, idx) })
									ui.Button("删除").OnClick(func() { app.deleteSite(site.Key) })
								})
							})
						}
					})
				})
			})
		})
	})
}
