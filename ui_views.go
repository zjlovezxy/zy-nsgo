package main

import (
	"fmt"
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
	"zy-nsgo/internal/store"
)

var settingsTabIdx int

// RootView is the top-level immediate-mode view for the main window.
func RootView(c *ui.Context, app *AppState) {
	app.SetMainInvalidate(c.Services().Invalidate)
	s := app.Snap()
	tok := applyLobeTheme(c, s.Appearance)

	ui.Row(c).FillWidth().FillHeight().Background(tok.BgLayout).Children(func() {
		// Left SideNav
		layout.SideNav(c, layout.SideNavProps{
			Avatar: func() {
				ui.Box(c).Width(36).Height(36).Radius(10).Background(tok.Primary).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					display.Icon(c, lucide.Film(), display.IconProps{
						Size: display.IconMiddle,
					})
				})
			},
			TopActions: func() {
				navItem := func(tabID string, icon *ui.SVG, title string) {
					btn := action.ActionIcon(c, icon, action.ActionIconProps{
						Variant: action.ActionIconBorderless,
						Size:    theme.Middle,
						Active:  !s.DetailOpen && s.Tab == tabID,
						Title:   title,
					})
					if btn.Clicked() {
						if s.DetailOpen {
							app.closeDetail()
						}
						app.switchTab(tabID)
					}
				}
				navItem(tabBrowse, lucide.Compass(), "浏览片库")
				navItem(tabSearch, lucide.Search(), "聚合搜索")
				navItem(tabFavorites, lucide.Heart(), "我的收藏")
				navItem(tabHistory, lucide.History(), "播放历史")
				navItem(tabDownloads, lucide.Download(), "下载管理")
			},
			BottomActions: func() {
				// Quick appearance toggle
				themeIcon := lucide.Moon()
				nextMode := appearanceLight
				themeTitle := "切换浅色模式"
				if s.Appearance == appearanceLight {
					themeIcon = lucide.Sun()
					nextMode = appearanceDark
					themeTitle = "切换深色模式"
				}
				tBtn := action.ActionIcon(c, themeIcon, action.ActionIconProps{
					Variant: action.ActionIconBorderless,
					Size:    theme.Middle,
					Title:   themeTitle,
				})
				if tBtn.Clicked() {
					app.setAppearance(nextMode)
				}

				setBtn := action.ActionIcon(c, lucide.Settings(), action.ActionIconProps{
					Variant: action.ActionIconBorderless,
					Size:    theme.Middle,
					Active:  !s.DetailOpen && s.Tab == tabSettings,
					Title:   "系统设置",
				})
				if setBtn.Clicked() {
					if s.DetailOpen {
						app.closeDetail()
					}
					app.switchTab(tabSettings)
				}
			},
		})

		// Main content area
		ui.Column(c).Grow(1).FillHeight().Padding(16).Gap(10).Children(func() {
			if s.StatusMsg != "" {
				feedback.Alert(c, s.StatusMsg, feedback.AlertProps{
					Type:    feedback.Info,
					Variant: feedback.Soft,
				}).FillWidth()
			}

			if s.DetailOpen {
				detailPlayerView(c, app, false)
				return
			}

			switch s.Tab {
			case tabBrowse:
				browseView(c, app, s)
			case tabSearch:
				searchView(c, app, s)
			case tabFavorites:
				favoritesView(c, app, s)
			case tabHistory:
				historyView(c, app, s)
			case tabDownloads:
				downloadsView(c, app, s)
			case tabSettings:
				settingsView(c, app, s)
			default:
				browseView(c, app, s)
			}
		})
	})
}

// --- Browse View ---

func browseView(c *ui.Context, app *AppState, s AppSnapshot) {
	active := app.activeSites()

	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(12).Children(func() {
		// Header with site selector
		pageHeader(c, "片库浏览", fmt.Sprintf("第 %d / %d 页 · 共 %d 部影片", s.Page, maxInt(s.PageCount, 1), len(s.Videos)), func() {
			if len(active) > 0 {
				opts := make([]field.SelectOption, 0, len(active))
				for _, site := range active {
					opts = append(opts, field.SelectOption{
						Value: site.Key,
						Label: site.Name,
					})
				}
				sel := s.SelectedSiteKey
				field.Select(c, &sel, field.SelectProps{
					Options:     opts,
					Placeholder: "选择片源",
					Variant:     field.InputOutlined,
					Size:        theme.Small,
				}).Width(200)
				if sel != s.SelectedSiteKey && sel != "" {
					app.selectSite(sel)
				}
			}

			refBtn := action.ActionIcon(c, lucide.RefreshCw(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Title:   "刷新当前分类",
			})
			if refBtn.Clicked() {
				if site, ok := app.findSite(s.SelectedSiteKey); ok {
					app.loadPage(site, s.SelectedCatID, 1)
				}
			}
		})

		if len(active) == 0 {
			emptyState(c, lucide.Compass(), "暂无可用片源", "请前往「设置 -> 站点管理」添加或启用 CMS 片源", func() {
				btn := action.Button(c, "前往设置", action.ButtonProps{
					Variant: action.Primary,
					Size:    theme.Middle,
				})
				if btn.Clicked() {
					app.switchTab(tabSettings)
				}
			})
			return
		}

		// Category bar
		if len(s.Categories) > 0 {
			ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
				allVariant := action.Default
				if s.SelectedCatID == "" {
					allVariant = action.Primary
				}
				allBtn := action.Button(c, "全部", action.ButtonProps{
					Variant: allVariant,
					Size:    theme.Small,
				})
				if allBtn.Clicked() && s.SelectedCatID != "" {
					app.selectCategory("")
				}
				for _, cat := range s.Categories {
					catItem := cat
					v := action.Default
					if s.SelectedCatID == catItem.ID {
						v = action.Primary
					}
					btn := action.Button(c, catItem.Name, action.ButtonProps{
						Variant: v,
						Size:    theme.Small,
					})
					if btn.Clicked() && s.SelectedCatID != catItem.ID {
						app.selectCategory(catItem.ID)
					}
				}
			})
		}

		// Video Grid
		if s.Loading && len(s.Videos) == 0 {
			layout.ScrollArea(c, layout.ScrollAreaProps{Direction: layout.Vertical}, func() {
				skeletonPosterGrid(c, 12)
			}).Grow(1).FillWidth()
			return
		}

		if len(s.Videos) == 0 {
			emptyState(c, lucide.Film(), "暂无影片数据", "尝试切换分类或更换其他片源", nil)
			return
		}

		curSite, _ := app.findSite(s.SelectedSiteKey)
		layout.ScrollArea(c, layout.ScrollAreaProps{
			Direction: layout.Vertical,
		}, func() {
			ui.Column(c).FillWidth().Gap(16).Padding(0, 0, 16, 0).Children(func() {
				layout.Grid(c, layout.GridProps{
					MaxItemWidth: 170,
					MaxColumns:   6,
					Gap:          14,
				}).FillWidth().Children(func() {
					for _, item := range s.Videos {
						it := item
						sub := joinNonEmpty(" · ", it.Year, it.Area, it.TypeName)
						vodPosterCard(c, it.Name, sub, it.Remarks, it.Pic, app.requestRedraw, func() {
							app.openDetail(curSite, it.ID)
						})
					}
				})

				if s.Page < s.PageCount {
					ui.Row(c).FillWidth().Justify(ui.Center).Padding(8, 0, 0, 0).Children(func() {
						label := fmt.Sprintf("加载更多 (第 %d / %d 页)", s.Page+1, s.PageCount)
						if s.LoadingMore {
							label = "正在加载..."
						}
						moreBtn := action.Button(c, label, action.ButtonProps{
							Variant: action.Default,
							Size:    theme.Middle,
						})
						if moreBtn.Clicked() && !s.LoadingMore {
							app.loadNextPage()
						}
					})
				}
			})
		}).Grow(1).FillWidth()
	})
}

// --- Search View ---

func searchView(c *ui.Context, app *AppState, s AppSnapshot) {
	active := app.activeSites()
	groups := app.siteGroups()

	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(12).Children(func() {
		pageHeader(c, "聚合搜索", "跨多个 CMS 片源并发检索，支持同名聚合", func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				display.Text(c, "同名聚合", display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 12,
				})
				grouped := s.SearchGroupByName
				orig := grouped
				choice.Switch(c, &grouped, choice.SwitchProps{Size: theme.Small})
				if grouped != orig {
					app.SetSearchGroupByName(grouped)
				}
			})
		})

		// Search bar row
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			q := s.SearchQuery
			origQ := q
			field.SearchBar(c, &q, field.SearchBarProps{
				Placeholder: "输入片名、演员或关键词，按回车搜索...",
				Loading:     s.Searching,
				Variant:     field.InputOutlined,
				Size:        theme.Middle,
				OnSearch: func(kw string) {
					app.SetSearchQuery(kw)
					app.runSearch(kw)
				},
			}).Grow(1)
			if q != origQ {
				app.SetSearchQuery(q)
			}

			btnLabel := "搜索"
			if s.Searching {
				btnLabel = "搜索中..."
			}
			searchBtn := action.Button(c, btnLabel, action.ButtonProps{
				Variant: action.Primary,
				Size:    theme.Middle,
			})
			if searchBtn.Clicked() && !s.Searching {
				app.runSearch(q)
			}
		})

		// Group filter & site selection
		if len(groups) > 0 {
			ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
				display.Text(c, "分组:", display.TextProps{Type: display.TextSecondary, FontSize: 12})
				allV := action.Default
				if s.SearchGroupFilter == "" {
					allV = action.Primary
				}
				if action.Button(c, "全部", action.ButtonProps{Variant: allV, Size: theme.Small}).Clicked() {
					app.selectSearchGroup("")
				}
				for _, g := range groups {
					grp := g
					v := action.Default
					if s.SearchGroupFilter == grp {
						v = action.Primary
					}
					if action.Button(c, grp, action.ButtonProps{Variant: v, Size: theme.Small}).Clicked() {
						app.selectSearchGroup(grp)
					}
				}
			})
		}

		if len(active) > 0 {
			ui.Row(c).FillWidth().Gap(6).Wrap().AlignItems(ui.Center).Children(func() {
				display.Text(c, "片源:", display.TextProps{Type: display.TextSecondary, FontSize: 12})
				allSelected := len(s.SearchSelectedKeys) == 0
				allBtn := action.Button(c, "全部启用源", action.ButtonProps{
					Variant: ternaryBtnVariant(allSelected),
					Size:    theme.Small,
				})
				if allBtn.Clicked() {
					app.selectSearchAllSites()
				}
				for _, site := range active {
					st := site
					selected := s.SearchSelectedKeys[st.Key]
					btn := action.Button(c, st.Name, action.ButtonProps{
						Variant: ternaryBtnVariant(selected),
						Size:    theme.Small,
					})
					if btn.Clicked() {
						app.toggleSearchSite(st.Key)
					}
				}
			})
		}

		// Search results
		if s.Searching {
			layout.ScrollArea(c, layout.ScrollAreaProps{Direction: layout.Vertical}, func() {
				skeletonPosterGrid(c, 8)
			}).Grow(1).FillWidth()
			return
		}

		if len(s.SearchResults) == 0 {
			emptyState(c, lucide.Search(), "输入关键词开始搜索", "可勾选指定片源或使用全部启用片源并发搜索", nil)
			return
		}

		layout.ScrollArea(c, layout.ScrollAreaProps{
			Direction: layout.Vertical,
		}, func() {
			ui.Column(c).FillWidth().Gap(12).Padding(0, 0, 16, 0).Children(func() {
				if s.SearchGroupByName {
					grouped := groupSearchResults(s.SearchResults)
					if len(grouped) == 0 {
						emptyState(c, lucide.Search(), "未找到匹配结果", "尝试更换关键词或勾选更多片源", nil)
						return
					}
					for _, g := range grouped {
						item := g
						groupedSearchCard(c, app, item)
					}
				} else {
					for _, res := range s.SearchResults {
						r := res
						siteSearchResultBlock(c, app, r)
					}
				}
			})
		}).Grow(1).FillWidth()
	})
}

func groupedSearchCard(c *ui.Context, app *AppState, item GroupedSearchItem) {
	tok := theme.TokensOf(c)
	layout.Block(c, layout.BlockProps{
		Variant: layout.BlockOutlined,
	}).FillWidth().Padding(12).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Children(func() {
			// Poster thumbnail
			ui.Box(c).Width(72).Height(96).Background(tok.FillTertiary).Radius(tok.BorderRadius).Children(func() {
				if src, st := globalPosterCache.get(item.Pic, app.requestRedraw); st == posterReady && src != nil {
					ui.Image(c, src).Width(72).Height(96).Radius(tok.BorderRadius)
				} else {
					ui.Column(c).FillWidth().FillHeight().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						display.Icon(c, lucide.Film(), display.IconProps{Size: display.IconMiddle})
					})
				}
			})

			ui.Column(c).Grow(1).Gap(8).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					display.Text(c, item.Name, display.TextProps{Strong: true, FontSize: 15})
					if item.Remarks != "" {
						display.Tag(c, item.Remarks, display.TagProps{Size: theme.Small, Color: display.TagInfo})
					}
					if sub := joinNonEmpty(" · ", item.Year, item.Area); sub != "" {
						display.Text(c, sub, display.TextProps{Type: display.TextSecondary, FontSize: 12})
					}
				})

				ui.Row(c).FillWidth().Gap(6).Wrap().Children(func() {
					for _, src := range item.Sources {
						entry := src
						label := entry.Site.Name
						if entry.Item.Remarks != "" {
							label += " · " + entry.Item.Remarks
						}
						btn := action.Button(c, label, action.ButtonProps{
							Variant: action.Default,
							Size:    theme.Small,
						})
						if btn.Clicked() {
							app.openDetail(entry.Site, entry.Item.ID)
						}
					}
				})
			})
		})
	})
}

func siteSearchResultBlock(c *ui.Context, app *AppState, r cms.SearchResult) {
	tok := theme.TokensOf(c)
	layout.Block(c, layout.BlockProps{
		Variant: layout.BlockOutlined,
	}).FillWidth().Padding(12).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				display.Text(c, r.Site.Name, display.TextProps{Strong: true, FontSize: 14})
				if r.Err != nil {
					display.Tag(c, "失败: "+r.Err.Error(), display.TagProps{Size: theme.Small, Color: display.TagError})
				} else {
					display.Tag(c, fmt.Sprintf("%d 条结果", len(r.Items)), display.TagProps{Size: theme.Small, Color: display.TagSuccess})
				}
			})

			if len(r.Items) > 0 {
				layout.Grid(c, layout.GridProps{
					MaxItemWidth: 160,
					MaxColumns:   6,
					Gap:          12,
				}).FillWidth().Children(func() {
					for _, item := range r.Items {
						it := item
						sub := joinNonEmpty(" · ", it.Year, it.Area)
						vodPosterCard(c, it.Name, sub, it.Remarks, it.Pic, app.requestRedraw, func() {
							app.openDetail(r.Site, it.ID)
						})
					}
				})
			}
		})
	})
}

// --- Favorites View ---

func favoritesView(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)
	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(12).Children(func() {
		pageHeader(c, "我的收藏", fmt.Sprintf("共收藏 %d 部影片", len(s.Favorites)), nil)

		if len(s.Favorites) == 0 {
			emptyState(c, lucide.Heart(), "暂无收藏影片", "在播放器顶部点击心形图标即可收藏喜欢的影片", nil)
			return
		}

		layout.ScrollArea(c, layout.ScrollAreaProps{Direction: layout.Vertical}, func() {
			ui.Column(c).FillWidth().Gap(10).Padding(0, 0, 16, 0).Children(func() {
				for _, fav := range s.Favorites {
					rec := fav
					siteName := rec.SiteKey
					if site, ok := app.findSite(rec.SiteKey); ok {
						siteName = site.Name
					}
					layout.Block(c, layout.BlockProps{
						Variant: layout.BlockOutlined,
					}).FillWidth().Padding(12).Radius(tok.BorderRadiusLG).Children(func() {
						ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Width(54).Height(72).Background(tok.FillTertiary).Radius(tok.BorderRadius).Children(func() {
								if src, st := globalPosterCache.get(rec.VodPic, app.requestRedraw); st == posterReady && src != nil {
									ui.Image(c, src).Width(54).Height(72).Radius(tok.BorderRadius)
								} else {
									ui.Column(c).FillWidth().FillHeight().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
										display.Icon(c, lucide.Film(), display.IconProps{Size: display.IconSmall})
									})
								}
							})

							ui.Column(c).Grow(1).Gap(4).Children(func() {
								display.Text(c, rec.VodName, display.TextProps{Strong: true, FontSize: 14, Rows: 1})
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									display.Tag(c, siteName, display.TagProps{Size: theme.Small})
									if rec.Remarks != "" {
										display.Tag(c, rec.Remarks, display.TagProps{Size: theme.Small, Color: display.TagInfo})
									}
								})
							})

							playBtn := action.Button(c, "播放", action.ButtonProps{
								Variant: action.Primary,
								Size:    theme.Small,
							})
							if playBtn.Clicked() {
								if site, ok := app.findSite(rec.SiteKey); ok {
									app.openDetail(site, rec.VodID)
								}
							}

							delBtn := action.ActionIcon(c, lucide.Trash2(), action.ActionIconProps{
								Variant: action.ActionIconOutlined,
								Size:    theme.Small,
								Danger:  true,
								Title:   "取消收藏",
							})
							if delBtn.Clicked() {
								app.removeFavorite(rec.SiteKey, rec.VodID)
							}
						})
					})
				}
			})
		}).Grow(1).FillWidth()
	})
}

// --- History View ---

func historyView(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)
	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(12).Children(func() {
		pageHeader(c, "播放历史", fmt.Sprintf("最近观看 %d 条记录", len(s.History)), func() {
			if len(s.History) > 0 {
				clearBtn := action.Button(c, "清空历史", action.ButtonProps{
					Variant: action.Default,
					Size:    theme.Small,
				})
				if clearBtn.Clicked() {
					app.clearHistory()
				}
			}
		})

		if len(s.History) == 0 {
			emptyState(c, lucide.History(), "暂无播放记录", "观看影片时将自动保存播放进度，支持下次一键续播", nil)
			return
		}

		layout.ScrollArea(c, layout.ScrollAreaProps{Direction: layout.Vertical}, func() {
			ui.Column(c).FillWidth().Gap(10).Padding(0, 0, 16, 0).Children(func() {
				for _, h := range s.History {
					rec := h
					historyItemCard(c, app, tok, rec)
				}
			})
		}).Grow(1).FillWidth()
	})
}

func historyItemCard(c *ui.Context, app *AppState, tok *theme.Tokens, rec store.HistoryRecord) {
	siteName := rec.SiteKey
	if site, ok := app.findSite(rec.SiteKey); ok {
		siteName = site.Name
	}
	var pct float32
	if rec.DurationMS > 0 {
		pct = float32(rec.PositionMS) * 100 / float32(rec.DurationMS)
		if pct > 100 {
			pct = 100
		}
	}

	layout.Block(c, layout.BlockProps{
		Variant: layout.BlockOutlined,
	}).FillWidth().Padding(12).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Width(54).Height(72).Background(tok.FillTertiary).Radius(tok.BorderRadius).Children(func() {
				if src, st := globalPosterCache.get(rec.VodPic, app.requestRedraw); st == posterReady && src != nil {
					ui.Image(c, src).Width(54).Height(72).Radius(tok.BorderRadius)
				} else {
					ui.Column(c).FillWidth().FillHeight().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						display.Icon(c, lucide.Film(), display.IconProps{Size: display.IconSmall})
					})
				}
			})

			ui.Column(c).Grow(1).Gap(6).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					display.Text(c, rec.VodName, display.TextProps{Strong: true, FontSize: 14, Rows: 1})
					if rec.EpisodeName != "" {
						display.Tag(c, rec.EpisodeName, display.TagProps{Size: theme.Small, Color: display.TagProcessing})
					}
					display.Tag(c, siteName, display.TagProps{Size: theme.Small})
				})

				if rec.DurationMS > 0 {
					feedback.Progress(c, pct, feedback.ProgressProps{
						Type:     feedback.ProgressLine,
						Variant:  feedback.ProgressBar,
						Size:     theme.Small,
						ShowInfo: false,
					}).FillWidth()
				}

				posStr := formatDuration(time.Duration(rec.PositionMS) * time.Millisecond)
				durStr := formatDuration(time.Duration(rec.DurationMS) * time.Millisecond)
				display.Text(c, fmt.Sprintf("进度 %s / %s", posStr, durStr), display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 11,
				})
			})

			resumeBtn := action.Button(c, "续播", action.ButtonProps{
				Variant: action.Primary,
				Size:    theme.Small,
			})
			if resumeBtn.Clicked() {
				app.resumeHistory(rec)
			}

			delBtn := action.ActionIcon(c, lucide.Trash2(), action.ActionIconProps{
				Variant: action.ActionIconOutlined,
				Size:    theme.Small,
				Danger:  true,
				Title:   "删除记录",
			})
			if delBtn.Clicked() {
				app.deleteHistory(rec.SiteKey, rec.VodID)
			}
		})
	})
}

// --- Settings View ---

func settingsView(c *ui.Context, app *AppState, s AppSnapshot) {
	ui.Column(c).Grow(1).FillWidth().FillHeight().Gap(12).Children(func() {
		pageHeader(c, "系统设置", "主题外观、CMS 片源管理、远程订阅、Aria2 与备份恢复", nil)

		if s.SettingsMsg != "" {
			feedback.Alert(c, s.SettingsMsg, feedback.AlertProps{
				Type:    feedback.Info,
				Variant: feedback.Soft,
			}).FillWidth()
		}

		nav.Tabs(c, &settingsTabIdx, nav.TabsProps{
			Items: []nav.TabItem{
				{Label: "外观与播放", Icon: lucide.Sliders()},
				{Label: "站点管理", Icon: lucide.Film()},
				{Label: "远程订阅", Icon: lucide.RefreshCw()},
				{Label: "Aria2 下载", Icon: lucide.Download()},
				{Label: "备份与恢复", Icon: lucide.Folder()},
			},
			Variant: nav.TabsRounded,
			Size:    theme.Middle,
		}, func(i int) {
			layout.ScrollArea(c, layout.ScrollAreaProps{Direction: layout.Vertical}, func() {
				ui.Column(c).FillWidth().Gap(14).Padding(12, 0, 0, 0).Padding(0, 0, 20, 0).Children(func() {
					switch i {
					case 0:
						settingsGeneralSection(c, app, s)
					case 1:
						settingsSitesSection(c, app, s)
					case 2:
						settingsSubSection(c, app, s)
					case 3:
						settingsAria2Section(c, app, s)
					case 4:
						settingsBackupSection(c, app, s)
					}
				})
			}).Grow(1).FillWidth()
		}).Grow(1).FillWidth()
	})
}

func settingsGeneralSection(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)
	ps := app.Player().Snapshot()

	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			display.Text(c, "外观与播放设置", display.TextProps{Heading: 5, Strong: true})

			// Appearance
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					display.Text(c, "主题模式", display.TextProps{Strong: true, FontSize: 13})
					display.Text(c, "切换深色、浅色或跟随系统外观", display.TextProps{Type: display.TextSecondary, FontSize: 12})
				})
				appIdx := 0
				switch s.Appearance {
				case appearanceLight:
					appIdx = 1
				case appearanceSystem:
					appIdx = 2
				}
				origIdx := appIdx
				action.Segmented(c, &appIdx, []string{"深色", "浅色", "跟随系统"}, action.SegmentedProps{
					Variant: action.SegmentedFilled,
					Size:    theme.Small,
				})
				if appIdx != origIdx {
					modes := []string{appearanceDark, appearanceLight, appearanceSystem}
					app.setAppearance(modes[appIdx])
				}
			})

			layout.Divider(c, layout.DividerProps{})

			// Local Proxy
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					display.Text(c, "本地 HLS 代理", display.TextProps{Strong: true, FontSize: 13})
					display.Text(c, "通过内置本地代理转发 M3U8 流，解决部分源防盗链与跨域问题", display.TextProps{Type: display.TextSecondary, FontSize: 12})
				})
				useProxy := s.UseProxy
				origProxy := useProxy
				choice.Switch(c, &useProxy, choice.SwitchProps{Size: theme.Middle})
				if useProxy != origProxy {
					app.setUseProxy(useProxy)
				}
			})

			layout.Divider(c, layout.DividerProps{})

			// Skip Intro / Outro
			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					display.Text(c, "跳过片头 (秒)", display.TextProps{Strong: true, FontSize: 13})
					intro := float64(ps.SkipIntroSec)
					origIntro := intro
					field.InputNumber(c, &intro, field.InputNumberProps{
						Min:  0,
						Max:  600,
						Step: 5,
						Size: theme.Small,
					}).Width(140)
					if int(intro) != int(origIntro) {
						app.Player().SetSkipIntro(int(intro))
					}
				})

				ui.Column(c).Grow(1).Gap(4).Children(func() {
					display.Text(c, "跳过片尾 (秒)", display.TextProps{Strong: true, FontSize: 13})
					outro := float64(ps.SkipOutroSec)
					origOutro := outro
					field.InputNumber(c, &outro, field.InputNumberProps{
						Min:  0,
						Max:  600,
						Step: 5,
						Size: theme.Small,
					}).Width(140)
					if int(outro) != int(origOutro) {
						app.Player().SetSkipOutro(int(outro))
					}
				})
			})

			layout.Divider(c, layout.DividerProps{})

			// External Player
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				display.Text(c, "外置播放器命令", display.TextProps{Strong: true, FontSize: 13})
				display.Text(c, "例如 iina、mpv、vlc 或可执行文件完整路径，留空使用系统默认", display.TextProps{Type: display.TextSecondary, FontSize: 12})
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					ext := s.ExternalPlayer
					origExt := ext
					field.Input(c, &ext, field.InputProps{
						Placeholder: "mpv / iina / vlc",
						Variant:     field.InputOutlined,
						Size:        theme.Small,
					}).Grow(1)
					if ext != origExt {
						app.SetExternalPlayer(ext)
					}
					if action.Button(c, "保存", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
						app.saveExternalPlayer()
					}
				})
			})
		})
	})
}

func settingsSitesSection(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)

	// Site list & health check
	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				display.Text(c, fmt.Sprintf("已配置站点 (%d)", len(s.Sites)), display.TextProps{Heading: 5, Strong: true}).Grow(1)

				checkLabel := "全部测速"
				if s.SiteChecking {
					checkLabel = "检测中..."
				}
				if action.Button(c, checkLabel, action.ButtonProps{Variant: action.Default, Size: theme.Small}).Clicked() && !s.SiteChecking {
					app.checkAllSites()
				}

				if failed := app.failedActiveSiteCount(); failed > 0 {
					if action.Button(c, fmt.Sprintf("一键关闭失败源 (%d)", failed), action.ButtonProps{Variant: action.Default, Size: theme.Small}).Clicked() {
						app.disableFailedSites()
					}
				}
			})

			for idx, site := range s.Sites {
				st := site
				i := idx
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Padding(8).Radius(tok.BorderRadius).Background(tok.FillQuaternary).Children(func() {
					active := st.Active
					origActive := active
					choice.Switch(c, &active, choice.SwitchProps{Size: theme.Small})
					if active != origActive {
						app.toggleSiteActive(st, i)
					}

					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							display.Text(c, st.Name, display.TextProps{Strong: true, FontSize: 13})
							if st.Group != "" {
								display.Tag(c, st.Group, display.TagProps{Size: theme.Small})
							}
							if hc, ok := s.SiteHealth[st.Key]; ok {
								if hc.Status == cms.HealthOK {
									display.Tag(c, fmt.Sprintf("正常 %dms", hc.LatencyMS), display.TagProps{Size: theme.Small, Color: display.TagSuccess})
								} else {
									display.Tag(c, "失败", display.TagProps{Size: theme.Small, Color: display.TagError})
								}
							}
						})
						display.Text(c, st.API, display.TextProps{Type: display.TextSecondary, FontSize: 11, Rows: 1})
					})

					if action.ActionIcon(c, lucide.Activity(), action.ActionIconProps{
						Variant: action.ActionIconBorderless,
						Size:    theme.Small,
						Title:   "检测连通性",
					}).Clicked() {
						app.checkSingleSite(st)
					}

					if action.ActionIcon(c, lucide.Trash2(), action.ActionIconProps{
						Variant: action.ActionIconBorderless,
						Size:    theme.Small,
						Danger:  true,
						Title:   "删除站点",
					}).Clicked() {
						app.deleteSite(st.Key)
					}
				})
			}
		})
	})

	// Add new site
	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			display.Text(c, "新增 CMS 站点", display.TextProps{Heading: 5, Strong: true})
			k, n, g, api := s.NewSiteKey, s.NewSiteName, s.NewSiteGroup, s.NewSiteAPI
			okKey, okName, okGrp, okAPI := k, n, g, api
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				field.Input(c, &k, field.InputProps{Placeholder: "唯一 Key (如 demo)", Size: theme.Small}).Grow(1)
				field.Input(c, &n, field.InputProps{Placeholder: "站点名称", Size: theme.Small}).Grow(1)
				field.Input(c, &g, field.InputProps{Placeholder: "分组 (可选)", Size: theme.Small}).Grow(1)
			})
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				field.Input(c, &api, field.InputProps{Placeholder: "API 地址 (https://.../api.php/provide/vod/)", Size: theme.Small}).Grow(1)
				if action.Button(c, "添加站点", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
					app.addSite()
				}
			})
			if k != okKey || n != okName || g != okGrp || api != okAPI {
				app.SetNewSiteField(k, n, g, api)
			}
		})
	})

	// Import JSON
	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			display.Text(c, "批量导入站点 JSON", display.TextProps{Heading: 5, Strong: true})
			imp := s.ImportJSON
			origImp := imp
			field.TextArea(c, &imp, field.TextAreaProps{
				Placeholder: "粘贴 ZyPlayer / TVBox / CMS 站点列表 JSON...",
				MinRows:     3,
				MaxRows:     6,
			}).FillWidth()
			if imp != origImp {
				app.SetImportJSON(imp)
			}
			ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
				if action.Button(c, "导入 JSON", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
					app.importSitesFromInput()
				}
			})
		})
	})
}

func settingsSubSection(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)
	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			display.Text(c, "远程订阅同步", display.TextProps{Heading: 5, Strong: true})
			display.Text(c, "配置远程站点列表 JSON 地址，点击立即同步自动拉取并合并片源", display.TextProps{
				Type:     display.TextSecondary,
				FontSize: 12,
			})
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				u := s.SubURL
				origU := u
				field.Input(c, &u, field.InputProps{
					Placeholder: "https://example.com/sites.json",
					Size:        theme.Middle,
				}).Grow(1)
				if u != origU {
					app.SetSubURL(u)
				}
				if action.Button(c, "立即同步", action.ButtonProps{Variant: action.Primary, Size: theme.Middle}).Clicked() {
					app.syncSubscription()
				}
			})
			if s.SubMsg != "" {
				feedback.Alert(c, s.SubMsg, feedback.AlertProps{
					Type:    feedback.Info,
					Variant: feedback.Soft,
				}).FillWidth()
			}
		})
	})
}

func settingsAria2Section(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)
	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			display.Text(c, "Aria2 RPC 配置", display.TextProps{Heading: 5, Strong: true})
			rpc, sec, dir := s.Aria2RPCURL, s.Aria2Secret, s.Aria2Dir
			oRPC, oSec, oDir := rpc, sec, dir

			field.Input(c, &rpc, field.InputProps{Placeholder: "RPC 地址 (如 http://127.0.0.1:6800/jsonrpc)", Size: theme.Small}).FillWidth()
			field.Input(c, &sec, field.InputProps{Placeholder: "RPC Secret 密钥 (可选)", Size: theme.Small}).FillWidth()
			field.Input(c, &dir, field.InputProps{Placeholder: "默认下载目录 (可选)", Size: theme.Small}).FillWidth()

			if rpc != oRPC || sec != oSec || dir != oDir {
				app.SetAria2Field(rpc, sec, dir)
			}

			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if action.Button(c, "保存配置", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
					app.saveAria2Settings()
				}
				if action.Button(c, "测试连通性", action.ButtonProps{Variant: action.Default, Size: theme.Small}).Clicked() {
					app.testAria2Connection()
				}
			})

			if s.Aria2Msg != "" {
				feedback.Alert(c, s.Aria2Msg, feedback.AlertProps{
					Type:    feedback.Info,
					Variant: feedback.Soft,
				}).FillWidth()
			}
		})
	})
}

func settingsBackupSection(c *ui.Context, app *AppState, s AppSnapshot) {
	tok := theme.TokensOf(c)
	layout.Block(c, layout.BlockProps{Variant: layout.BlockOutlined}).FillWidth().Padding(16).Radius(tok.BorderRadiusLG).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			display.Text(c, "数据备份与恢复", display.TextProps{Heading: 5, Strong: true})
			display.Text(c, "导出或恢复站点列表、收藏记录、播放历史与应用设置", display.TextProps{
				Type:     display.TextSecondary,
				FontSize: 12,
			})

			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if action.Button(c, "生成备份 JSON", action.ButtonProps{Variant: action.Primary, Size: theme.Small}).Clicked() {
					app.exportBackup()
				}
				if action.Button(c, "从下方 JSON 恢复", action.ButtonProps{Variant: action.Default, Size: theme.Small}).Clicked() {
					app.importBackup()
				}
			})

			b := s.BackupJSON
			origB := b
			field.TextArea(c, &b, field.TextAreaProps{
				Placeholder: "点击「生成备份 JSON」或粘贴之前导出的备份内容...",
				MinRows:     4,
				MaxRows:     8,
			}).FillWidth()
			if b != origB {
				app.SetBackupJSON(b)
			}

			if s.BackupMsg != "" {
				feedback.Alert(c, s.BackupMsg, feedback.AlertProps{
					Type:    feedback.Info,
					Variant: feedback.Soft,
				}).FillWidth()
			}
		})
	})
}

// --- Helpers ---

func joinNonEmpty(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func ternaryBtnVariant(active bool) action.ButtonVariant {
	if active {
		return action.Primary
	}
	return action.Default
}
