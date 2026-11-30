package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"

	"zy-nsgo/internal/aria2"
	"zy-nsgo/internal/cms"
	"zy-nsgo/internal/player"
	"zy-nsgo/internal/proxy"
	"zy-nsgo/internal/store"
)

const (
	tabBrowse    = "browse"
	tabSearch    = "search"
	tabFavorites = "favorites"
	tabHistory   = "history"
	tabDownloads = "downloads"
	tabSettings  = "settings"
)

// AppState holds reactive UI state and orchestrates CMS, SQLite store, proxy, and player.
type AppState struct {
	appScope      *core.Scope
	cx            *core.Scope
	playerWin     *desktop.Window
	playerCx      *core.Scope
	playerMounted *core.Signal[bool]
	cms           *cms.Client
	aria2         *aria2.Client
	store         *store.Store
	proxy         *proxy.Server
	player        *player.Controller

	tab        *core.Signal[string]
	detailOpen *core.Signal[bool]

	sites           *core.Signal[[]cms.Site]
	selectedSiteKey *core.Signal[string]
	useProxy        *core.Signal[bool]
	appearance      *core.Signal[string]

	categories     *core.Signal[[]cms.Category]
	selectedCatID  *core.Signal[string]
	page           *core.Signal[int]
	pageCount      *core.Signal[int]
	videos         *core.Signal[[]cms.VodItem]
	loading        *core.Signal[bool]
	loadingMore    *core.Signal[bool]
	statusMsg      *core.Signal[string]
	fullScreenMode *core.Signal[string]

	searchQuery        *core.Signal[string]
	searching          *core.Signal[bool]
	searchResults      *core.Signal[[]cms.SearchResult]
	searchSelectedKeys *core.Signal[map[string]bool]
	searchGroupFilter  *core.Signal[string]
	searchGroupByName  *core.Signal[bool]

	favorites *core.Signal[[]store.FavoriteRecord]
	history   *core.Signal[[]store.HistoryRecord]

	detail            *core.Signal[*cms.VodDetail]
	detailSite        *core.Signal[cms.Site]
	detailLoading     *core.Signal[bool]
	isFav             *core.Signal[bool]
	activeLineIdx     *core.Signal[int]
	activeEpIdx       *core.Signal[int]
	playerPanelOpen   *core.Signal[bool]
	playerSideTab     *core.Signal[string]
	playerAlwaysOnTop *core.Signal[bool]
	downloadMsg       *core.Signal[string]
	downloadMsgSeq    uint64

	// Settings form inputs
	newSiteKey     *core.Signal[string]
	newSiteName    *core.Signal[string]
	newSiteGroup   *core.Signal[string]
	newSiteAPI     *core.Signal[string]
	importJSON     *core.Signal[string]
	settingsMsg    *core.Signal[string]
	subURL         *core.Signal[string]
	subMsg         *core.Signal[string]
	backupJSON     *core.Signal[string]
	backupMsg      *core.Signal[string]
	externalPlayer *core.Signal[string]

	// Aria2 settings & tasks
	aria2RPCURL     *core.Signal[string]
	aria2Secret     *core.Signal[string]
	aria2Dir        *core.Signal[string]
	aria2Msg        *core.Signal[string]
	downloadTasks   *core.Signal[[]aria2.Task]
	downloadsErr    *core.Signal[string]
	downloadsBusy   *core.Signal[bool]

	// Source health monitoring
	siteChecking *core.Signal[bool]
	siteHealth   *core.Signal[map[string]cms.SiteCheckResult]
}

func newAppState(appScope, cx *core.Scope, client *cms.Client, st *store.Store, px *proxy.Server) *AppState {
	useProxy := true
	if v, err := st.GetSetting("use_proxy"); err == nil && v == "false" {
		useProxy = false
	}
	appearance := appearanceDark
	if v, err := st.GetSetting("appearance"); err == nil && (v == appearanceDark || v == appearanceLight || v == appearanceSystem) {
		appearance = v
	}
	applyAppearance(cx, appearance)

	aria2RPCURL := aria2.DefaultRPCURL
	if v, err := st.GetSetting("aria2_rpc_url"); err == nil && strings.TrimSpace(v) != "" {
		aria2RPCURL = v
	}
	aria2Secret, _ := st.GetSetting("aria2_secret")
	aria2Dir, _ := st.GetSetting("aria2_dir")
	subURL, _ := st.GetSetting("sub_url")
	externalPlayer, _ := st.GetSetting("external_player")

	a := &AppState{
		appScope:           appScope,
		cx:                 cx,
		cms:                client,
		aria2:              aria2.NewClient(),
		store:              st,
		proxy:              px,
		player:             player.NewController(cx, st, px),
		tab:                core.NewSignal(cx, tabBrowse),
		detailOpen:         core.NewSignal(cx, false),
		playerMounted:      core.NewSignal(cx, false),
		sites:              core.NewSignalFunc[[]cms.Site](cx, nil, nil),
		selectedSiteKey:    core.NewSignal(cx, ""),
		useProxy:           core.NewSignal(cx, useProxy),
		appearance:         core.NewSignal(cx, appearance),
		categories:         core.NewSignalFunc[[]cms.Category](cx, nil, nil),
		selectedCatID:      core.NewSignal(cx, ""),
		page:               core.NewSignal(cx, 1),
		pageCount:          core.NewSignal(cx, 1),
		videos:             core.NewSignalFunc[[]cms.VodItem](cx, nil, nil),
		loading:            core.NewSignal(cx, false),
		loadingMore:        core.NewSignal(cx, false),
		statusMsg:          core.NewSignal(cx, ""),
		fullScreenMode:     core.NewSignal(cx, ""),
		searchQuery:        core.NewSignal(cx, ""),
		searching:          core.NewSignal(cx, false),
		searchResults:      core.NewSignalFunc[[]cms.SearchResult](cx, nil, nil),
		searchSelectedKeys: core.NewSignalFunc[map[string]bool](cx, map[string]bool{}, nil),
		searchGroupFilter:  core.NewSignal(cx, ""),
		searchGroupByName:  core.NewSignal(cx, true),
		favorites:          core.NewSignalFunc[[]store.FavoriteRecord](cx, nil, nil),
		history:            core.NewSignalFunc[[]store.HistoryRecord](cx, nil, nil),
		detail:             core.NewSignalFunc[*cms.VodDetail](cx, nil, nil),
		detailSite:         core.NewSignalFunc[cms.Site](cx, cms.Site{}, nil),
		detailLoading:      core.NewSignal(cx, false),
		isFav:              core.NewSignal(cx, false),
		activeLineIdx:      core.NewSignal(cx, 0),
		activeEpIdx:        core.NewSignal(cx, 0),
		playerPanelOpen:    core.NewSignal(cx, true),
		playerSideTab:      core.NewSignal(cx, "episodes"),
		playerAlwaysOnTop:  core.NewSignal(cx, false),
		downloadMsg:        core.NewSignal(cx, ""),
		newSiteKey:         core.NewSignal(cx, ""),
		newSiteName:        core.NewSignal(cx, ""),
		newSiteGroup:       core.NewSignal(cx, ""),
		newSiteAPI:         core.NewSignal(cx, ""),
		importJSON:         core.NewSignal(cx, ""),
		settingsMsg:        core.NewSignal(cx, ""),
		subURL:             core.NewSignal(cx, subURL),
		subMsg:             core.NewSignal(cx, ""),
		backupJSON:         core.NewSignal(cx, ""),
		backupMsg:          core.NewSignal(cx, ""),
		externalPlayer:     core.NewSignal(cx, externalPlayer),
		aria2RPCURL:        core.NewSignal(cx, aria2RPCURL),
		aria2Secret:        core.NewSignal(cx, aria2Secret),
		aria2Dir:           core.NewSignal(cx, aria2Dir),
		aria2Msg:           core.NewSignal(cx, ""),
		downloadTasks:      core.NewSignalFunc[[]aria2.Task](cx, nil, nil),
		downloadsErr:       core.NewSignal(cx, ""),
		downloadsBusy:      core.NewSignal(cx, false),
		siteChecking:       core.NewSignal(cx, false),
		siteHealth:         core.NewSignalFunc[map[string]cms.SiteCheckResult](cx, map[string]cms.SiteCheckResult{}, nil),
	}

	a.player.OnEpisodeEnd = func() {
		a.cx.Post(func() {
			det := a.detail.GetUntracked()
			if det == nil {
				return
			}
			lineIdx := a.activeLineIdx.GetUntracked()
			epIdx := a.activeEpIdx.GetUntracked()
			if lineIdx >= 0 && lineIdx < len(det.Sources) {
				if epIdx+1 < len(det.Sources[lineIdx].Episodes) {
					a.playEpisode(lineIdx, epIdx+1)
				}
			}
		})
	}

	a.reloadSites()
	a.reloadFavorites()
	a.reloadHistory()

	sites := a.sites.GetUntracked()
	for _, s := range sites {
		if s.Active {
			a.selectSite(s.Key)
			break
		}
	}
	return a
}

func (a *AppState) switchTab(t string) {
	a.detailOpen.Set(false)
	a.tab.Set(t)
	switch t {
	case tabFavorites:
		a.reloadFavorites()
	case tabHistory:
		a.reloadHistory()
	case tabDownloads:
		a.refreshDownloadTasks()
	}
}

func (a *AppState) reloadSites() {
	sites, err := a.store.ListSites()
	if err != nil {
		a.statusMsg.Set("读取站点失败: " + err.Error())
		return
	}
	a.sites.Set(sites)
}

func (a *AppState) findSite(key string) (cms.Site, bool) {
	for _, s := range a.sites.GetUntracked() {
		if s.Key == key {
			return s, true
		}
	}
	return cms.Site{}, false
}

func (a *AppState) activeSites() []cms.Site {
	var out []cms.Site
	for _, s := range a.sites.GetUntracked() {
		if s.Active {
			out = append(out, s)
		}
	}
	return out
}

func (a *AppState) selectSite(key string) {
	site, ok := a.findSite(key)
	if !ok {
		return
	}
	a.selectedSiteKey.Set(site.Key)
	a.selectedCatID.Set("")
	a.page.Set(1)
	a.loadCategories(site)
	a.loadPage(site, "", 1)
}

func (a *AppState) loadCategories(site cms.Site) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		cats, err := a.cms.Categories(ctx, site)
		a.cx.Post(func() {
			if a.selectedSiteKey.GetUntracked() != site.Key {
				return
			}
			if err == nil {
				a.categories.Set(cats)
			}
		})
	}()
}

func (a *AppState) loadPage(site cms.Site, catID string, pageNum int) {
	if pageNum < 1 {
		pageNum = 1
	}
	a.selectedCatID.Set(catID)
	a.page.Set(pageNum)
	a.loading.Set(true)
	a.loadingMore.Set(false)
	a.statusMsg.Set("")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := a.cms.List(ctx, site, catID, pageNum)
		a.cx.Post(func() {
			if a.selectedSiteKey.GetUntracked() != site.Key || a.selectedCatID.GetUntracked() != catID {
				return
			}
			a.loading.Set(false)
			if err != nil {
				a.videos.Set(nil)
				a.statusMsg.Set("加载失败: " + err.Error())
				return
			}
			if len(res.Categories) > 0 && len(a.categories.GetUntracked()) == 0 {
				a.categories.Set(res.Categories)
			}
			pc := res.PageCount
			if pc < 1 {
				pc = 1
			}
			a.pageCount.Set(pc)
			a.videos.Set(res.List)
			if len(res.List) == 0 {
				a.statusMsg.Set("该分类暂无数据")
			}
		})
	}()
}

func (a *AppState) loadNextPage() {
	if a.loading.GetUntracked() || a.loadingMore.GetUntracked() {
		return
	}
	curPage := a.page.GetUntracked()
	maxPage := a.pageCount.GetUntracked()
	if curPage >= maxPage {
		return
	}
	site, ok := a.findSite(a.selectedSiteKey.GetUntracked())
	if !ok {
		return
	}
	catID := a.selectedCatID.GetUntracked()
	nextPage := curPage + 1
	a.loadingMore.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := a.cms.List(ctx, site, catID, nextPage)
		a.cx.Post(func() {
			a.loadingMore.Set(false)
			if a.selectedSiteKey.GetUntracked() != site.Key || a.selectedCatID.GetUntracked() != catID {
				return
			}
			if err != nil {
				a.statusMsg.Set("加载更多失败: " + err.Error())
				return
			}
			if res.PageCount > 0 {
				a.pageCount.Set(res.PageCount)
			}
			existing := a.videos.GetUntracked()
			seen := make(map[string]struct{}, len(existing))
			for _, it := range existing {
				seen[it.ID] = struct{}{}
			}
			merged := append([]cms.VodItem{}, existing...)
			for _, it := range res.List {
				if _, dup := seen[it.ID]; !dup {
					seen[it.ID] = struct{}{}
					merged = append(merged, it)
				}
			}
			a.page.Set(nextPage)
			a.videos.Set(merged)
		})
	}()
}

const (
	fsNone   = ""
	fsPage   = "page"
	fsWindow = "window"
)

func (a *AppState) isPlayerExpanded() bool {
	return a.fullScreenMode.Get() != fsNone
}

func (a *AppState) activePlayerScope() *core.Scope {
	if a.playerCx != nil && a.playerWin != nil && !a.playerWin.Closed() {
		return a.playerCx
	}
	return a.cx
}

func (a *AppState) togglePageFullScreen() {
	scope := a.activePlayerScope()
	cur := a.fullScreenMode.GetUntracked()
	if cur == fsPage {
		a.fullScreenMode.Set(fsNone)
		return
	}
	if cur == fsWindow && desktop.FullScreen(scope) {
		desktop.ToggleFullScreen(scope)
	}
	a.fullScreenMode.Set(fsPage)
}

func (a *AppState) toggleWindowFullScreen() {
	scope := a.activePlayerScope()
	cur := a.fullScreenMode.GetUntracked()
	if cur == fsWindow {
		a.fullScreenMode.Set(fsNone)
		if desktop.FullScreen(scope) {
			desktop.ToggleFullScreen(scope)
		}
		return
	}
	a.fullScreenMode.Set(fsWindow)
	if !desktop.FullScreen(scope) {
		desktop.ToggleFullScreen(scope)
	}
}

func (a *AppState) exitPlayerFullScreen() {
	scope := a.activePlayerScope()
	if a.fullScreenMode.GetUntracked() != fsNone {
		a.fullScreenMode.Set(fsNone)
	}
	if desktop.FullScreen(scope) {
		desktop.ToggleFullScreen(scope)
	}
}

func (a *AppState) selectSearchAllSites() {
	a.searchSelectedKeys.Set(map[string]bool{})
}

func (a *AppState) toggleSearchSite(key string) {
	cur := a.searchSelectedKeys.GetUntracked()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	if next[key] {
		delete(next, key)
	} else {
		next[key] = true
	}
	a.searchSelectedKeys.Set(next)
}

func (a *AppState) runSearch(keyword string) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return
	}
	allSites := a.sites.GetUntracked()
	selected := a.searchSelectedKeys.GetUntracked()
	targetSites := allSites
	if len(selected) > 0 {
		targetSites = make([]cms.Site, 0, len(selected))
		for _, site := range allSites {
			if selected[site.Key] {
				site.Active = true
				targetSites = append(targetSites, site)
			}
		}
	}
	a.searching.Set(true)
	a.searchResults.Set(nil)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		results := a.cms.AggregateSearch(ctx, targetSites, kw)
		a.cx.Post(func() {
			a.searching.Set(false)
			a.searchResults.Set(results)
		})
	}()
}

func (a *AppState) ensurePlayerWindow() {
	a.playerMounted.Set(true)
	if a.playerWin != nil && !a.playerWin.Closed() {
		a.playerWin.Focus()
		a.detailOpen.Set(false)
		return
	}
	w := desktop.OpenWindow(
		a.appScope,
		desktop.WindowOptions{
			Key:         "player",
			Title:       "ZyNSGo 播放器",
			Width:       1180,
			Height:      760,
			Constraints: core.WindowConstraints{MinWidth: 780, MinHeight: 500},
		},
		func(winCx *core.Scope) core.Node {
			winCx.SetTheme(cinemaTheme())
			applyAppearance(winCx, a.appearance.GetUntracked())
			a.playerCx = winCx
			if curWin := desktop.CurrentWindow(winCx); curWin != nil {
				curWin.OnClosing(winCx, func(c *core.WindowClosing) {
					if a.playerMounted.GetUntracked() {
						c.Cancel()
						a.stopAndUnmountPlayer(curWin)
						return
					}
					if a.playerWin == curWin {
						a.playerWin = nil
						a.playerCx = nil
					}
				})
			}
			colors := ui.ColorsOf(winCx)
			return core.View{
				Style:     ui.FillRest,
				StyleFunc: ui.Filled(colors.Background),
				Children: []core.Node{
					core.Show{
						When: a.playerMounted.Get,
						Then: func(cx *core.Scope) core.Node {
							return detailPlayerView(cx, a, true)
						},
					},
				},
			}
		},
	)
	if w != nil {
		a.playerWin = w
		a.detailOpen.Set(false)
		return
	}
	// Fallback on mobile/single-window targets.
	a.playerWin = nil
	a.playerCx = a.cx
	a.detailOpen.Set(true)
}

func (a *AppState) openDetail(site cms.Site, vodID string) {
	a.ensurePlayerWindow()
	a.detailSite.Set(site)
	a.detail.Set(nil)
	a.detailLoading.Set(true)
	a.activeLineIdx.Set(0)
	a.activeEpIdx.Set(0)
	a.player.Paused.Set(true)
	a.player.Source.Set("")

	fav, _ := a.store.IsFavorite(site.Key, vodID)
	a.isFav.Set(fav)
	savedRec, _ := a.store.GetProgress(site.Key, vodID)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		det, err := a.cms.Detail(ctx, site, vodID)
		a.cx.Post(func() {
			a.detailLoading.Set(false)
			if err != nil {
				a.player.Error.Set("加载详情失败: " + err.Error())
				return
			}
			a.detail.Set(det)
			if a.playerCx != nil && a.playerWin != nil && !a.playerWin.Closed() && det.Name != "" {
				desktop.SetTitle(a.playerCx, det.Name+" - ZyNSGo")
			}
			lineIdx, epIdx := matchSavedEpisode(det, savedRec)
			if len(det.Sources) > 0 && len(det.Sources[lineIdx].Episodes) > 0 {
				a.playEpisode(lineIdx, epIdx)
			}
		})
	}()
}

func matchSavedEpisode(det *cms.VodDetail, rec *store.HistoryRecord) (int, int) {
	if det == nil {
		return 0, 0
	}
	if rec != nil {
		for li, src := range det.Sources {
			for ei, ep := range src.Episodes {
				if rec.EpisodeURL != "" && ep.URL == rec.EpisodeURL {
					return li, ei
				}
				if rec.PlaySource != "" && src.Name == rec.PlaySource && ep.Name == rec.EpisodeName {
					return li, ei
				}
			}
		}
	}
	// Prefer a directly playable stream line (e.g. jinyingm3u8 over webpage jinyingyun).
	for li, src := range det.Sources {
		if strings.Contains(strings.ToLower(src.Name), "m3u8") && len(src.Episodes) > 0 {
			return li, 0
		}
		if len(src.Episodes) > 0 {
			u := strings.ToLower(src.Episodes[0].URL)
			if strings.Contains(u, ".m3u8") || strings.Contains(u, ".mp4") || strings.Contains(u, ".mov") || strings.Contains(u, ".mkv") {
				return li, 0
			}
		}
	}
	return 0, 0
}

func (a *AppState) playEpisode(lineIdx, epIdx int) {
	det := a.detail.GetUntracked()
	site := a.detailSite.GetUntracked()
	if det == nil || lineIdx < 0 || lineIdx >= len(det.Sources) {
		return
	}
	src := det.Sources[lineIdx]
	if epIdx < 0 || epIdx >= len(src.Episodes) {
		return
	}
	ep := src.Episodes[epIdx]
	a.activeLineIdx.Set(lineIdx)
	a.activeEpIdx.Set(epIdx)

	a.player.Play(player.PlayRequest{
		SiteKey:     site.Key,
		VodID:       det.ID,
		VodName:     det.Name,
		VodPic:      det.Pic,
		PlaySource:  src.Name,
		EpisodeName: ep.Name,
		URL:         ep.URL,
		UseProxy:    a.useProxy.GetUntracked(),
	})
}

func (a *AppState) stopAndUnmountPlayer(win *desktop.Window) {
	a.fullScreenMode.Set(fsNone)
	a.player.Paused.Set(true)
	a.player.Source.Set("")
	a.playerMounted.Set(false)
	a.detailOpen.Set(false)
	a.reloadHistory()

	if win != nil && !win.Closed() {
		// Allow one render commit to unmount core.Video (calling apple.Video.Close)
		// before destroying the NSWindow surface.
		time.AfterFunc(40*time.Millisecond, func() {
			a.cx.Post(func() {
				if a.playerMounted.GetUntracked() {
					return
				}
				if !win.Closed() {
					win.Close()
				}
				if a.playerWin == win {
					a.playerWin = nil
					a.playerCx = nil
				}
			})
		})
	} else {
		a.playerWin = nil
		a.playerCx = nil
	}
}

func (a *AppState) closeDetail() {
	a.exitPlayerFullScreen()
	a.stopAndUnmountPlayer(a.playerWin)
}

func (a *AppState) toggleFavorite() {
	det := a.detail.GetUntracked()
	site := a.detailSite.GetUntracked()
	if det == nil {
		return
	}
	if a.isFav.GetUntracked() {
		_ = a.store.RemoveFavorite(site.Key, det.ID)
		a.isFav.Set(false)
	} else {
		_ = a.store.AddFavorite(store.FavoriteRecord{
			SiteKey: site.Key,
			VodID:   det.ID,
			VodName: det.Name,
			VodPic:  det.Pic,
			Remarks: det.Remarks,
		})
		a.isFav.Set(true)
	}
	a.reloadFavorites()
}

func (a *AppState) reloadFavorites() {
	favs, err := a.store.ListFavorites()
	if err == nil {
		a.favorites.Set(favs)
	}
}

func (a *AppState) reloadHistory() {
	hist, err := a.store.ListHistory(100)
	if err == nil {
		a.history.Set(hist)
	}
}

func (a *AppState) setUseProxy(enabled bool) {
	a.useProxy.Set(enabled)
	val := "false"
	if enabled {
		val = "true"
	}
	_ = a.store.SetSetting("use_proxy", val)
}

func (a *AppState) setAppearance(mode string) {
	if mode != appearanceDark && mode != appearanceLight && mode != appearanceSystem {
		mode = appearanceDark
	}
	a.appearance.Set(mode)
	applyAppearance(a.cx, mode)
	if a.playerCx != nil && a.playerWin != nil && !a.playerWin.Closed() {
		applyAppearance(a.playerCx, mode)
	}
	_ = a.store.SetSetting("appearance", mode)
}

func (a *AppState) togglePlayerPanel() {
	a.playerPanelOpen.Update(func(open bool) bool { return !open })
}

func (a *AppState) addSite() {
	key := strings.TrimSpace(a.newSiteKey.GetUntracked())
	name := strings.TrimSpace(a.newSiteName.GetUntracked())
	group := strings.TrimSpace(a.newSiteGroup.GetUntracked())
	api := strings.TrimSpace(a.newSiteAPI.GetUntracked())
	if api == "" {
		a.settingsMsg.Set("请填写 CMS API 地址")
		return
	}
	if key == "" {
		key = fmt.Sprintf("site-%d", time.Now().Unix())
	}
	if name == "" {
		name = key
	}
	if err := a.store.UpsertSite(cms.Site{
		Key:    key,
		Name:   name,
		Group:  group,
		API:    api,
		Active: true,
	}, len(a.sites.GetUntracked())); err != nil {
		a.settingsMsg.Set("保存失败: " + err.Error())
		return
	}
	a.newSiteKey.Set("")
	a.newSiteName.Set("")
	a.newSiteGroup.Set("")
	a.newSiteAPI.Set("")
	a.settingsMsg.Set("已添加站点: " + name)
	a.reloadSites()
	if a.selectedSiteKey.GetUntracked() == "" {
		a.selectSite(key)
	}
}

func (a *AppState) toggleSiteActive(site cms.Site, idx int) {
	site.Active = !site.Active
	_ = a.store.UpsertSite(site, idx)
	a.reloadSites()
}

func (a *AppState) deleteSite(key string) {
	_ = a.store.DeleteSite(key)
	if cur := a.searchSelectedKeys.GetUntracked(); cur[key] {
		next := make(map[string]bool, len(cur))
		for k, v := range cur {
			if v && k != key {
				next[k] = true
			}
		}
		a.searchSelectedKeys.Set(next)
	}
	a.reloadSites()
	if a.selectedSiteKey.GetUntracked() == key {
		a.selectedSiteKey.Set("")
		a.categories.Set(nil)
		a.videos.Set(nil)
		for _, s := range a.sites.GetUntracked() {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}

func (a *AppState) importSitesFromInput() {
	raw := strings.TrimSpace(a.importJSON.GetUntracked())
	if raw == "" {
		a.settingsMsg.Set("请粘贴站点 JSON 配置")
		return
	}
	n, err := a.store.ImportSitesJSON([]byte(raw))
	if err != nil {
		a.settingsMsg.Set("导入失败: " + err.Error())
		return
	}
	a.importJSON.Set("")
	a.settingsMsg.Set(fmt.Sprintf("成功导入 %d 个站点", n))
	a.reloadSites()
	if a.selectedSiteKey.GetUntracked() == "" {
		for _, s := range a.sites.GetUntracked() {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}

func (a *AppState) aria2Config() aria2.Config {
	return aria2.Config{
		RPCURL: strings.TrimSpace(a.aria2RPCURL.GetUntracked()),
		Secret: strings.TrimSpace(a.aria2Secret.GetUntracked()),
		Dir:    strings.TrimSpace(a.aria2Dir.GetUntracked()),
	}
}

func (a *AppState) saveAria2Settings() {
	cfg := a.aria2Config()
	if cfg.RPCURL == "" {
		cfg.RPCURL = aria2.DefaultRPCURL
		a.aria2RPCURL.Set(cfg.RPCURL)
	}
	_ = a.store.SetSetting("aria2_rpc_url", cfg.RPCURL)
	_ = a.store.SetSetting("aria2_secret", cfg.Secret)
	_ = a.store.SetSetting("aria2_dir", cfg.Dir)
	a.aria2Msg.Set("Aria2 配置已保存")
}

func (a *AppState) testAria2Connection() {
	cfg := a.aria2Config()
	a.aria2Msg.Set("正在测试 Aria2 连接...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		ver, err := a.aria2.GetVersion(ctx, cfg)
		a.cx.Post(func() {
			if err != nil {
				a.aria2Msg.Set("连接失败: " + err.Error())
				return
			}
			a.aria2Msg.Set("连接成功，Aria2 版本: " + ver)
		})
	}()
}

func (a *AppState) downloadCurrentEpisode() {
	det := a.detail.GetUntracked()
	if det == nil {
		a.setPlayerNotice("当前没有可下载的影片", 3*time.Second)
		return
	}
	li := a.activeLineIdx.GetUntracked()
	ei := a.activeEpIdx.GetUntracked()
	if li < 0 || li >= len(det.Sources) || ei < 0 || ei >= len(det.Sources[li].Episodes) {
		a.setPlayerNotice("请先选择要下载的剧集", 3*time.Second)
		return
	}
	ep := det.Sources[li].Episodes[ei]
	cfg := a.aria2Config()
	filename := aria2.SanitizeFilename(det.Name, ep.Name, ep.URL)
	a.setPlayerNotice("正在推送至 Aria2...", 0)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		gid, err := a.aria2.AddURI(ctx, cfg, ep.URL, filename)
		a.cx.Post(func() {
			if err != nil {
				a.setPlayerNotice("下载推送失败: "+err.Error(), 4*time.Second)
				return
			}
			a.setPlayerNotice(fmt.Sprintf("已推送至 Aria2：%s (GID: %s)", filename, gid), 3*time.Second)
		})
	}()
}

func (a *AppState) checkAllSites() {
	if a.siteChecking.GetUntracked() {
		return
	}
	sites := a.sites.GetUntracked()
	if len(sites) == 0 {
		a.settingsMsg.Set("没有可监测的片源")
		return
	}

	a.siteChecking.Set(true)
	initial := make(map[string]cms.SiteCheckResult, len(sites))
	for _, s := range sites {
		initial[s.Key] = cms.SiteCheckResult{Key: s.Key, Status: cms.HealthChecking}
	}
	a.siteHealth.Set(initial)
	a.settingsMsg.Set(fmt.Sprintf("正在监测 %d 个片源...", len(sites)))

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		results := a.cms.CheckSites(ctx, sites, 6, 8*time.Second, func(res cms.SiteCheckResult) {
			a.cx.Post(func() {
				cur := a.siteHealth.GetUntracked()
				next := make(map[string]cms.SiteCheckResult, len(cur)+1)
				for k, v := range cur {
					next[k] = v
				}
				next[res.Key] = res
				a.siteHealth.Set(next)
			})
		})

		okCount, failCount := 0, 0
		for _, r := range results {
			if r.Status == cms.HealthOK {
				okCount++
			} else {
				failCount++
			}
		}
		a.cx.Post(func() {
			a.siteChecking.Set(false)
			a.settingsMsg.Set(fmt.Sprintf("监测完成：可用 %d 个，失败 %d 个", okCount, failCount))
		})
	}()
}

func (a *AppState) checkSingleSite(site cms.Site) {
	cur := a.siteHealth.GetUntracked()
	next := make(map[string]cms.SiteCheckResult, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}
	next[site.Key] = cms.SiteCheckResult{Key: site.Key, Status: cms.HealthChecking}
	a.siteHealth.Set(next)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		res := a.cms.CheckSite(ctx, site)
		a.cx.Post(func() {
			cur := a.siteHealth.GetUntracked()
			next := make(map[string]cms.SiteCheckResult, len(cur)+1)
			for k, v := range cur {
				next[k] = v
			}
			next[res.Key] = res
			a.siteHealth.Set(next)
		})
	}()
}

func (a *AppState) failedActiveSiteCount() int {
	health := a.siteHealth.Get()
	count := 0
	for _, s := range a.sites.Get() {
		if s.Active && health[s.Key].Status == cms.HealthFailed {
			count++
		}
	}
	return count
}

func (a *AppState) disableFailedSites() {
	health := a.siteHealth.GetUntracked()
	sites := a.sites.GetUntracked()
	disabled := 0
	selectedDisabled := false
	selectedKey := a.selectedSiteKey.GetUntracked()

	for i, s := range sites {
		if s.Active && health[s.Key].Status == cms.HealthFailed {
			s.Active = false
			if err := a.store.UpsertSite(s, i); err == nil {
				disabled++
				if s.Key == selectedKey {
					selectedDisabled = true
				}
			}
		}
	}
	if disabled == 0 {
		a.settingsMsg.Set("没有需要关闭的失败源")
		return
	}
	a.reloadSites()
	a.settingsMsg.Set(fmt.Sprintf("已一键关闭 %d 个失败源", disabled))
	if selectedDisabled {
		a.selectedSiteKey.Set("")
		a.categories.Set(nil)
		a.videos.Set(nil)
		for _, s := range a.sites.GetUntracked() {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}

