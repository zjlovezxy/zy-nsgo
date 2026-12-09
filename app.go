package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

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

// AppState holds reactive MyGo UI state and orchestrates CMS, SQLite store, proxy, Aria2, and native video player.
type AppState struct {
	mainWin   *mygo.Window
	playerWin *mygo.Window
	tickStop  chan struct{}

	cms     *cms.Client
	aria2   *aria2.Client
	store   *store.Store
	proxy   *proxy.Server
	player  *player.Controller
	posters *PosterCache

	tab           *ui.Signal[string]
	appearance    *ui.Signal[string]
	appearanceIdx *ui.Signal[int]
	systemDark    *ui.Signal[bool]

	sites           *ui.Signal[[]cms.Site]
	selectedSiteKey *ui.Signal[string]
	useProxy        *ui.Signal[bool]

	categories    *ui.Signal[[]cms.Category]
	selectedCatID *ui.Signal[string]
	page          *ui.Signal[int]
	pageCount     *ui.Signal[int]
	videos        *ui.Signal[[]cms.VodItem]
	loading       *ui.Signal[bool]
	statusMsg     *ui.Signal[string]

	searchQuery        *ui.Signal[string]
	searching          *ui.Signal[bool]
	searchResults      *ui.Signal[[]cms.SearchResult]
	searchSelectedKeys *ui.Signal[map[string]bool]
	searchGroupFilter  *ui.Signal[string]
	searchGroupByName  *ui.Signal[bool]

	favorites *ui.Signal[[]store.FavoriteRecord]
	history   *ui.Signal[[]store.HistoryRecord]

	detail            *ui.Signal[*cms.VodDetail]
	detailSite        *ui.Signal[cms.Site]
	detailLoading     *ui.Signal[bool]
	isFav             *ui.Signal[bool]
	activeLineIdx     *ui.Signal[int]
	activeEpIdx       *ui.Signal[int]
	playerPanelOpen   *ui.Signal[bool]
	playerSideTab     *ui.Signal[string]
	playerAlwaysOnTop *ui.Signal[bool]
	playerSeekSec     *ui.Signal[float64]
	playerVolPct      *ui.Signal[float64]
	playerRateLabel   *ui.Signal[string]
	skipIntroLabel    *ui.Signal[string]
	skipOutroLabel    *ui.Signal[string]
	downloadMsg       *ui.Signal[string]
	downloadMsgSeq    uint64

	// Settings form inputs
	newSiteKey     *ui.Signal[string]
	newSiteName    *ui.Signal[string]
	newSiteGroup   *ui.Signal[string]
	newSiteAPI     *ui.Signal[string]
	importJSON     *ui.Signal[string]
	settingsMsg    *ui.Signal[string]
	subURL         *ui.Signal[string]
	subMsg         *ui.Signal[string]
	backupJSON     *ui.Signal[string]
	backupMsg      *ui.Signal[string]
	externalPlayer *ui.Signal[string]

	// Aria2 settings & tasks
	aria2RPCURL   *ui.Signal[string]
	aria2Secret   *ui.Signal[string]
	aria2Dir      *ui.Signal[string]
	aria2Msg      *ui.Signal[string]
	downloadTasks *ui.Signal[[]aria2.Task]
	downloadsErr  *ui.Signal[string]
	downloadsBusy *ui.Signal[bool]

	// Source health monitoring
	siteChecking *ui.Signal[bool]
	siteHealth   *ui.Signal[map[string]cms.SiteCheckResult]
}

func newAppState(client *cms.Client, st *store.Store, px *proxy.Server) *AppState {
	useProxy := true
	if v, err := st.GetSetting("use_proxy"); err == nil && v == "false" {
		useProxy = false
	}
	appearance := appearanceDark
	if v, err := st.GetSetting("appearance"); err == nil && (v == appearanceDark || v == appearanceLight || v == appearanceSystem) {
		appearance = v
	}
	aria2RPCURL := aria2.DefaultRPCURL
	if v, err := st.GetSetting("aria2_rpc_url"); err == nil && strings.TrimSpace(v) != "" {
		aria2RPCURL = v
	}
	aria2Secret, _ := st.GetSetting("aria2_secret")
	aria2Dir, _ := st.GetSetting("aria2_dir")
	subURL, _ := st.GetSetting("sub_url")
	externalPlayer, _ := st.GetSetting("external_player")

	ctrl := player.NewController(st, px)
	volPct := ctrl.Volume.Get() * 100.0
	if ctrl.Muted.Get() {
		volPct = 0
	}

	a := &AppState{
		cms:                client,
		aria2:              aria2.NewClient(),
		store:              st,
		proxy:              px,
		player:             ctrl,
		tab:                ui.NewSignal(tabBrowse),
		appearance:         ui.NewSignal(appearance),
		appearanceIdx:      ui.NewSignal(appearanceToIdx(appearance)),
		systemDark:         ui.NewSignal(true),
		sites:              ui.NewSignalFunc[[]cms.Site](nil, nil),
		selectedSiteKey:    ui.NewSignal(""),
		useProxy:           ui.NewSignal(useProxy),
		categories:         ui.NewSignalFunc[[]cms.Category](nil, nil),
		selectedCatID:      ui.NewSignal(""),
		page:               ui.NewSignal(1),
		pageCount:          ui.NewSignal(1),
		videos:             ui.NewSignalFunc[[]cms.VodItem](nil, nil),
		loading:            ui.NewSignal(false),
		statusMsg:          ui.NewSignal(""),
		searchQuery:        ui.NewSignal(""),
		searching:          ui.NewSignal(false),
		searchResults:      ui.NewSignalFunc[[]cms.SearchResult](nil, nil),
		searchSelectedKeys: ui.NewSignalFunc[map[string]bool](map[string]bool{}, nil),
		searchGroupFilter:  ui.NewSignal(""),
		searchGroupByName:  ui.NewSignal(true),
		favorites:          ui.NewSignalFunc[[]store.FavoriteRecord](nil, nil),
		history:            ui.NewSignalFunc[[]store.HistoryRecord](nil, nil),
		detail:             ui.NewSignalFunc[*cms.VodDetail](nil, nil),
		detailSite:         ui.NewSignalFunc[cms.Site](cms.Site{}, nil),
		detailLoading:      ui.NewSignal(false),
		isFav:              ui.NewSignal(false),
		activeLineIdx:      ui.NewSignal(0),
		activeEpIdx:        ui.NewSignal(0),
		playerPanelOpen:    ui.NewSignal(true),
		playerSideTab:      ui.NewSignal("episodes"),
		playerAlwaysOnTop:  ui.NewSignal(false),
		playerSeekSec:      ui.NewSignal(0.0),
		playerVolPct:       ui.NewSignal(volPct),
		playerRateLabel:    ui.NewSignal("1.0x"),
		skipIntroLabel:     ui.NewSignal(skipLabelFromSeconds(ctrl.SkipIntroSec.Get())),
		skipOutroLabel:     ui.NewSignal(skipLabelFromSeconds(ctrl.SkipOutroSec.Get())),
		downloadMsg:        ui.NewSignal(""),
		newSiteKey:         ui.NewSignal(""),
		newSiteName:        ui.NewSignal(""),
		newSiteGroup:       ui.NewSignal(""),
		newSiteAPI:         ui.NewSignal(""),
		importJSON:         ui.NewSignal(""),
		settingsMsg:        ui.NewSignal(""),
		subURL:             ui.NewSignal(subURL),
		subMsg:             ui.NewSignal(""),
		backupJSON:         ui.NewSignal(""),
		backupMsg:          ui.NewSignal(""),
		externalPlayer:     ui.NewSignal(externalPlayer),
		aria2RPCURL:        ui.NewSignal(aria2RPCURL),
		aria2Secret:        ui.NewSignal(aria2Secret),
		aria2Dir:           ui.NewSignal(aria2Dir),
		aria2Msg:           ui.NewSignal(""),
		downloadTasks:      ui.NewSignalFunc[[]aria2.Task](nil, nil),
		downloadsErr:       ui.NewSignal(""),
		downloadsBusy:      ui.NewSignal(false),
		siteChecking:       ui.NewSignal(false),
		siteHealth:         ui.NewSignalFunc[map[string]cms.SiteCheckResult](map[string]cms.SiteCheckResult{}, nil),
	}
	a.posters = NewPosterCache(a.post, 180)

	a.player.OnEpisodeEnd = func() {
		a.post(func() {
			det := a.detail.Get()
			if det == nil {
				return
			}
			lineIdx := a.activeLineIdx.Get()
			epIdx := a.activeEpIdx.Get()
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

	for _, s := range a.sites.Get() {
		if s.Active {
			a.selectSite(s.Key)
			break
		}
	}
	return a
}

// post schedules fn on the MyGo main UI thread.
func (a *AppState) post(fn func()) {
	if a.mainWin != nil && !a.mainWin.IsDestroyed() {
		a.mainWin.Update(fn)
		return
	}
	if a.playerWin != nil && !a.playerWin.IsDestroyed() {
		a.playerWin.Update(fn)
		return
	}
	fn()
}

func (a *AppState) switchTab(t string) {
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
	for _, s := range a.sites.Get() {
		if s.Key == key {
			return s, true
		}
	}
	return cms.Site{}, false
}

func (a *AppState) activeSites() []cms.Site {
	var out []cms.Site
	for _, s := range a.sites.Get() {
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
		a.post(func() {
			if a.selectedSiteKey.Get() != site.Key {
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
	a.statusMsg.Set("")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := a.cms.List(ctx, site, catID, pageNum)
		a.post(func() {
			if a.selectedSiteKey.Get() != site.Key || a.selectedCatID.Get() != catID {
				return
			}
			a.loading.Set(false)
			if err != nil {
				a.statusMsg.Set("加载列表失败: " + err.Error())
				return
			}
			if len(res.Categories) > 0 && len(a.categories.Get()) == 0 {
				a.categories.Set(res.Categories)
			}
			a.videos.Set(res.List)
			if res.PageCount > 0 {
				a.pageCount.Set(res.PageCount)
			} else {
				a.pageCount.Set(1)
			}
		})
	}()
}

func (a *AppState) toggleSearchSite(key string) {
	cur := a.searchSelectedKeys.Get()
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

func (a *AppState) selectSearchAllSites() {
	a.searchSelectedKeys.Set(map[string]bool{})
}

func (a *AppState) runSearch(query string) {
	q := strings.TrimSpace(query)
	if q == "" {
		return
	}
	a.searchQuery.Set(q)
	selected := a.searchSelectedKeys.Get()
	var targets []cms.Site
	if len(selected) > 0 {
		for _, s := range a.sites.Get() {
			if selected[s.Key] {
				targets = append(targets, s)
			}
		}
	} else {
		targets = a.activeSites()
	}
	if len(targets) == 0 {
		a.statusMsg.Set("没有可用的搜索片源，请先在设置中添加并启用站点")
		return
	}

	a.searching.Set(true)
	a.searchResults.Set(nil)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		results := a.cms.AggregateSearch(ctx, targets, q)
		a.post(func() {
			a.searching.Set(false)
			a.searchResults.Set(results)
		})
	}()
}

func (a *AppState) ensurePlayerWindow(title string) {
	if a.playerWin != nil && !a.playerWin.IsDestroyed() {
		if title != "" {
			a.playerWin.SetTitle(title + " - ZyMyGo")
		}
		a.playerWin.Focus()
		return
	}

	winTitle := "播放器 - ZyMyGo"
	if title != "" {
		winTitle = title + " - ZyMyGo"
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:         winTitle,
		Width:         1140,
		Height:        720,
		MinWidth:      740,
		MinHeight:     480,
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Content:       ui.View(func() { detailPlayerView(a) }),
	})
	a.playerWin = win
	a.startPlayerTicker()
	win.OnClosed(func() {
		a.stopPlayerTicker()
		a.player.Stop()
		a.playerAlwaysOnTop.Set(false)
		if a.playerWin == win {
			a.playerWin = nil
		}
		a.reloadHistory()
	})
}

func (a *AppState) startPlayerTicker() {
	a.stopPlayerTicker()
	stop := make(chan struct{})
	a.tickStop = stop
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				a.post(func() {
					a.player.Tick()
				})
			}
		}
	}()
}

func (a *AppState) stopPlayerTicker() {
	if a.tickStop != nil {
		close(a.tickStop)
		a.tickStop = nil
	}
}

func (a *AppState) closePlayerWindow() {
	a.stopPlayerTicker()
	a.player.Stop()
	if a.playerWin != nil && !a.playerWin.IsDestroyed() {
		a.playerWin.Close()
		a.playerWin = nil
	}
}

func (a *AppState) openDetail(site cms.Site, vodID string) {
	a.detailSite.Set(site)
	a.detail.Set(nil)
	a.detailLoading.Set(true)
	a.activeLineIdx.Set(0)
	a.activeEpIdx.Set(0)
	a.player.Error.Set("")
	a.ensurePlayerWindow("")

	fav, _ := a.store.IsFavorite(site.Key, vodID)
	a.isFav.Set(fav)
	savedRec, _ := a.store.GetProgress(site.Key, vodID)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		det, err := a.cms.Detail(ctx, site, vodID)
		a.post(func() {
			a.detailLoading.Set(false)
			if err != nil {
				a.player.Error.Set("加载详情失败: " + err.Error())
				return
			}
			a.detail.Set(det)
			if a.playerWin != nil && !a.playerWin.IsDestroyed() && det.Name != "" {
				a.playerWin.SetTitle(det.Name + " - ZyMyGo")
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
	det := a.detail.Get()
	site := a.detailSite.Get()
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
		UseProxy:    a.useProxy.Get(),
	})
}

func (a *AppState) toggleFavorite() {
	det := a.detail.Get()
	site := a.detailSite.Get()
	if det == nil {
		return
	}
	if a.isFav.Get() {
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
	if favs, err := a.store.ListFavorites(); err == nil {
		a.favorites.Set(favs)
	}
}

func (a *AppState) reloadHistory() {
	if hist, err := a.store.ListHistory(100); err == nil {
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

func (a *AppState) addSite() {
	key := strings.TrimSpace(a.newSiteKey.Get())
	name := strings.TrimSpace(a.newSiteName.Get())
	group := strings.TrimSpace(a.newSiteGroup.Get())
	api := strings.TrimSpace(a.newSiteAPI.Get())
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
	}, len(a.sites.Get())); err != nil {
		a.settingsMsg.Set("保存失败: " + err.Error())
		return
	}
	a.newSiteKey.Set("")
	a.newSiteName.Set("")
	a.newSiteGroup.Set("")
	a.newSiteAPI.Set("")
	a.settingsMsg.Set("已添加站点: " + name)
	a.reloadSites()
	if a.selectedSiteKey.Get() == "" {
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
	a.reloadSites()
	if a.selectedSiteKey.Get() == key {
		a.selectedSiteKey.Set("")
		a.categories.Set(nil)
		a.videos.Set(nil)
		for _, s := range a.sites.Get() {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}

func (a *AppState) importSitesFromInput() {
	raw := strings.TrimSpace(a.importJSON.Get())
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
	if a.selectedSiteKey.Get() == "" {
		for _, s := range a.sites.Get() {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}

func (a *AppState) aria2Config() aria2.Config {
	return aria2.Config{
		RPCURL: strings.TrimSpace(a.aria2RPCURL.Get()),
		Secret: strings.TrimSpace(a.aria2Secret.Get()),
		Dir:    strings.TrimSpace(a.aria2Dir.Get()),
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
		a.post(func() {
			if err != nil {
				a.aria2Msg.Set("连接失败: " + err.Error())
				return
			}
			a.aria2Msg.Set("连接成功，Aria2 版本: " + ver)
		})
	}()
}

func (a *AppState) downloadCurrentEpisode() {
	det := a.detail.Get()
	if det == nil {
		a.setPlayerNotice("当前没有可下载的影片", 3*time.Second)
		return
	}
	li := a.activeLineIdx.Get()
	ei := a.activeEpIdx.Get()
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
		a.post(func() {
			if err != nil {
				a.setPlayerNotice("下载推送失败: "+err.Error(), 4*time.Second)
				return
			}
			a.setPlayerNotice(fmt.Sprintf("已推送至 Aria2：%s (GID: %s)", filename, gid), 3*time.Second)
		})
	}()
}

func (a *AppState) checkAllSites() {
	if a.siteChecking.Get() {
		return
	}
	sites := a.sites.Get()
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
			a.post(func() {
				cur := a.siteHealth.Get()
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
		a.post(func() {
			a.siteChecking.Set(false)
			a.settingsMsg.Set(fmt.Sprintf("监测完成：可用 %d 个，失败 %d 个", okCount, failCount))
		})
	}()
}

func (a *AppState) checkSingleSite(site cms.Site) {
	cur := a.siteHealth.Get()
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
		a.post(func() {
			cur := a.siteHealth.Get()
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
	health := a.siteHealth.Get()
	sites := a.sites.Get()
	disabled := 0
	selectedDisabled := false
	selectedKey := a.selectedSiteKey.Get()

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
		for _, s := range a.sites.Get() {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}
