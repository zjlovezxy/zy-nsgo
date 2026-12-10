package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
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

// Fullscreen modes: fsNone is normal, fsPage is in-page expanded player,
// fsWindow is OS window fullscreen on the player window.
const (
	fsNone   = ""
	fsPage   = "page"
	fsWindow = "window"
)

// AppSnapshot is a consistent read-only copy of AppState for UI rendering.
// The UI layer reads state exclusively through Snap() so that all fields
// observed in one frame come from a single lock acquisition.
type AppSnapshot struct {
	Tab        string
	DetailOpen bool

	Sites           []cms.Site
	SelectedSiteKey string
	UseProxy        bool
	Appearance      string

	Categories     []cms.Category
	SelectedCatID  string
	Page           int
	PageCount      int
	Videos         []cms.VodItem
	Loading        bool
	LoadingMore    bool
	StatusMsg      string
	FullScreenMode string

	SearchQuery        string
	Searching          bool
	SearchResults      []cms.SearchResult
	SearchSelectedKeys map[string]bool
	SearchGroupFilter  string
	SearchGroupByName  bool

	Favorites []store.FavoriteRecord
	History   []store.HistoryRecord

	Detail            *cms.VodDetail
	DetailSite        cms.Site
	DetailLoading     bool
	IsFav             bool
	ActiveLineIdx     int
	ActiveEpIdx       int
	PlayerPanelOpen   bool
	PlayerSideTab     string
	PlayerAlwaysOnTop bool
	DownloadMsg       string

	NewSiteKey     string
	NewSiteName    string
	NewSiteGroup   string
	NewSiteAPI     string
	ImportJSON     string
	SettingsMsg    string
	SubURL         string
	SubMsg         string
	BackupJSON     string
	BackupMsg      string
	ExternalPlayer string

	Aria2RPCURL   string
	Aria2Secret   string
	Aria2Dir      string
	Aria2Msg      string
	DownloadTasks []aria2.Task
	DownloadsErr  string
	DownloadsBusy bool

	SiteChecking bool
	SiteHealth   map[string]cms.SiteCheckResult
}

// AppState holds UI state and orchestrates CMS, SQLite store, proxy, and player.
//
// MyGo v0.10.0 native UI is immediate-mode: views rebuild from plain state on
// every frame. All fields are guarded by mu; worker goroutines mutate state
// under the lock and then call requestRedraw(), which invokes the invalidate
// callback captured from the last rendered frame (safe from any goroutine).
type AppState struct {
	mu               sync.RWMutex
	mainInvalidate   func()
	playerInvalidate func()

	mainWin   *mygo.Window
	playerWin *mygo.Window

	cms    *cms.Client
	aria2  *aria2.Client
	store  *store.Store
	proxy  *proxy.Server
	player *player.Controller

	tab        string
	detailOpen bool

	sites           []cms.Site
	selectedSiteKey string
	useProxy        bool
	appearance      string

	categories     []cms.Category
	selectedCatID  string
	page           int
	pageCount      int
	videos         []cms.VodItem
	loading        bool
	loadingMore    bool
	statusMsg      string
	fullScreenMode string

	searchQuery        string
	searching          bool
	searchResults      []cms.SearchResult
	searchSelectedKeys map[string]bool
	searchGroupFilter  string
	searchGroupByName  bool

	favorites []store.FavoriteRecord
	history   []store.HistoryRecord

	detail            *cms.VodDetail
	detailSite        cms.Site
	detailLoading     bool
	isFav             bool
	activeLineIdx     int
	activeEpIdx       int
	playerPanelOpen   bool
	playerSideTab     string
	playerAlwaysOnTop bool
	downloadMsg       string
	downloadMsgSeq    uint64

	// Settings form inputs
	newSiteKey     string
	newSiteName    string
	newSiteGroup   string
	newSiteAPI     string
	importJSON     string
	settingsMsg    string
	subURL         string
	subMsg         string
	backupJSON     string
	backupMsg      string
	externalPlayer string

	// Aria2 settings & tasks
	aria2RPCURL   string
	aria2Secret   string
	aria2Dir      string
	aria2Msg      string
	downloadTasks []aria2.Task
	downloadsErr  string
	downloadsBusy bool

	// Source health monitoring
	siteChecking bool
	siteHealth   map[string]cms.SiteCheckResult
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

	a := &AppState{
		cms:                client,
		aria2:              aria2.NewClient(),
		store:              st,
		proxy:              px,
		player:             player.NewController(st, px, nil),
		tab:                tabBrowse,
		sites:              nil,
		selectedSiteKey:    "",
		useProxy:           useProxy,
		appearance:         appearance,
		categories:         nil,
		selectedCatID:      "",
		page:               1,
		pageCount:          1,
		loading:            false,
		statusMsg:          "",
		fullScreenMode:     fsNone,
		searchQuery:        "",
		searching:          false,
		searchResults:      nil,
		searchSelectedKeys: map[string]bool{},
		searchGroupFilter:  "",
		searchGroupByName:  true,
		favorites:          nil,
		history:            nil,
		activeLineIdx:      0,
		activeEpIdx:        0,
		playerPanelOpen:    true,
		playerSideTab:      "episodes",
		downloadMsg:        "",
		newSiteKey:         "",
		newSiteName:        "",
		newSiteGroup:       "",
		newSiteAPI:         "",
		importJSON:         "",
		settingsMsg:        "",
		subURL:             subURL,
		subMsg:             "",
		backupJSON:         "",
		backupMsg:          "",
		externalPlayer:     externalPlayer,
		aria2RPCURL:        aria2RPCURL,
		aria2Secret:        aria2Secret,
		aria2Dir:           aria2Dir,
		aria2Msg:           "",
		downloadTasks:      nil,
		downloadsErr:       "",
		downloadsBusy:      false,
		siteChecking:       false,
		siteHealth:         map[string]cms.SiteCheckResult{},
	}

	// The player controller redraws the windows when playback state changes.
	a.player.Invalidate = a.requestRedraw

	a.player.OnEpisodeEnd = func() {
		a.mu.RLock()
		det := a.detail
		lineIdx := a.activeLineIdx
		epIdx := a.activeEpIdx
		a.mu.RUnlock()
		if det == nil {
			return
		}
		if lineIdx >= 0 && lineIdx < len(det.Sources) && epIdx+1 < len(det.Sources[lineIdx].Episodes) {
			a.playEpisode(lineIdx, epIdx+1)
		}
	}

	a.reloadSites()
	a.reloadFavorites()
	a.reloadHistory()

	snap := a.Snap()
	for _, s := range snap.Sites {
		if s.Active {
			a.selectSite(s.Key)
			break
		}
	}
	return a
}

// SetInvalidate proxies to SetMainInvalidate for backwards compatibility.
func (a *AppState) SetInvalidate(fn func()) {
	a.SetMainInvalidate(fn)
}

// SetMainInvalidate registers the redraw callback for the main window.
// The UI view calls this every frame with c.Services().Invalidate, which is
// safe from any goroutine.
func (a *AppState) SetMainInvalidate(fn func()) {
	a.mu.Lock()
	a.mainInvalidate = fn
	a.mu.Unlock()
}

// SetPlayerInvalidate registers the redraw callback for the standalone player window.
func (a *AppState) SetPlayerInvalidate(fn func()) {
	a.mu.Lock()
	a.playerInvalidate = fn
	a.mu.Unlock()
}

// requestRedraw asks all visible window(s) for another frame. Safe from any
// goroutine; a no-op before the first frame is rendered.
func (a *AppState) requestRedraw() {
	a.mu.RLock()
	mainFn := a.mainInvalidate
	playerFn := a.playerInvalidate
	a.mu.RUnlock()
	if mainFn != nil {
		mainFn()
	}
	if playerFn != nil {
		playerFn()
	}
}

// SetMainWindow records the main window handle.
func (a *AppState) SetMainWindow(w *mygo.Window) {
	a.mu.Lock()
	a.mainWin = w
	a.mu.Unlock()
}

// Snap returns a consistent snapshot of all state for immediate-mode rendering.
func (a *AppState) Snap() AppSnapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return AppSnapshot{
		Tab:                a.tab,
		DetailOpen:         a.detailOpen,
		Sites:              a.sites,
		SelectedSiteKey:    a.selectedSiteKey,
		UseProxy:           a.useProxy,
		Appearance:         a.appearance,
		Categories:         a.categories,
		SelectedCatID:      a.selectedCatID,
		Page:               a.page,
		PageCount:          a.pageCount,
		Videos:             a.videos,
		Loading:            a.loading,
		LoadingMore:        a.loadingMore,
		StatusMsg:          a.statusMsg,
		FullScreenMode:     a.fullScreenMode,
		SearchQuery:        a.searchQuery,
		Searching:          a.searching,
		SearchResults:      a.searchResults,
		SearchSelectedKeys: a.searchSelectedKeys,
		SearchGroupFilter:  a.searchGroupFilter,
		SearchGroupByName:  a.searchGroupByName,
		Favorites:          a.favorites,
		History:            a.history,
		Detail:             a.detail,
		DetailSite:         a.detailSite,
		DetailLoading:      a.detailLoading,
		IsFav:              a.isFav,
		ActiveLineIdx:      a.activeLineIdx,
		ActiveEpIdx:        a.activeEpIdx,
		PlayerPanelOpen:    a.playerPanelOpen,
		PlayerSideTab:      a.playerSideTab,
		PlayerAlwaysOnTop:  a.playerAlwaysOnTop,
		DownloadMsg:        a.downloadMsg,
		NewSiteKey:         a.newSiteKey,
		NewSiteName:        a.newSiteName,
		NewSiteGroup:       a.newSiteGroup,
		NewSiteAPI:         a.newSiteAPI,
		ImportJSON:         a.importJSON,
		SettingsMsg:        a.settingsMsg,
		SubURL:             a.subURL,
		SubMsg:             a.subMsg,
		BackupJSON:         a.backupJSON,
		BackupMsg:          a.backupMsg,
		ExternalPlayer:     a.externalPlayer,
		Aria2RPCURL:        a.aria2RPCURL,
		Aria2Secret:        a.aria2Secret,
		Aria2Dir:           a.aria2Dir,
		Aria2Msg:           a.aria2Msg,
		DownloadTasks:      a.downloadTasks,
		DownloadsErr:       a.downloadsErr,
		DownloadsBusy:      a.downloadsBusy,
		SiteChecking:       a.siteChecking,
		SiteHealth:         a.siteHealth,
	}
}

// Player exposes the playback controller for the UI layer.
func (a *AppState) Player() *player.Controller { return a.player }

// --- form input setters (called from UI events on the main thread) ---

func (a *AppState) SetSearchQuery(v string) {
	a.mu.Lock()
	a.searchQuery = v
	a.mu.Unlock()
}

func (a *AppState) SetNewSiteField(key, name, group, api string) {
	a.mu.Lock()
	a.newSiteKey, a.newSiteName, a.newSiteGroup, a.newSiteAPI = key, name, group, api
	a.mu.Unlock()
}

func (a *AppState) SetImportJSON(v string) {
	a.mu.Lock()
	a.importJSON = v
	a.mu.Unlock()
}

func (a *AppState) SetSubURL(v string) {
	a.mu.Lock()
	a.subURL = v
	a.mu.Unlock()
}

func (a *AppState) SetBackupJSON(v string) {
	a.mu.Lock()
	a.backupJSON = v
	a.mu.Unlock()
}

func (a *AppState) SetExternalPlayer(v string) {
	a.mu.Lock()
	a.externalPlayer = v
	a.mu.Unlock()
}

func (a *AppState) SetAria2Field(rpcURL, secret, dir string) {
	a.mu.Lock()
	a.aria2RPCURL, a.aria2Secret, a.aria2Dir = rpcURL, secret, dir
	a.mu.Unlock()
}

func (a *AppState) SetSearchGroupByName(v bool) {
	a.mu.Lock()
	a.searchGroupByName = v
	a.mu.Unlock()
}

// --- navigation & browsing ---

func (a *AppState) switchTab(t string) {
	a.mu.Lock()
	a.detailOpen = false
	a.tab = t
	a.mu.Unlock()
	switch t {
	case tabFavorites:
		a.reloadFavorites()
	case tabHistory:
		a.reloadHistory()
	case tabDownloads:
		a.refreshDownloadTasks()
	}
	a.requestRedraw()
}

func (a *AppState) reloadSites() {
	sites, err := a.store.ListSites()
	if err != nil {
		a.mu.Lock()
		a.statusMsg = "读取站点失败: " + err.Error()
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	a.mu.Lock()
	a.sites = sites
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) findSite(key string) (cms.Site, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, s := range a.sites {
		if s.Key == key {
			return s, true
		}
	}
	return cms.Site{}, false
}

func (a *AppState) activeSites() []cms.Site {
	a.mu.RLock()
	defer a.mu.RUnlock()
	var out []cms.Site
	for _, s := range a.sites {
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
	a.mu.Lock()
	a.selectedSiteKey = site.Key
	a.selectedCatID = ""
	a.page = 1
	a.mu.Unlock()
	a.loadCategories(site)
	a.loadPage(site, "", 1)
}

func (a *AppState) loadCategories(site cms.Site) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		cats, err := a.cms.Categories(ctx, site)
		if err != nil {
			return
		}
		a.mu.Lock()
		if a.selectedSiteKey == site.Key {
			a.categories = cats
		}
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) loadPage(site cms.Site, catID string, pageNum int) {
	if pageNum < 1 {
		pageNum = 1
	}
	a.mu.Lock()
	a.selectedCatID = catID
	a.page = pageNum
	a.loading = true
	a.loadingMore = false
	a.statusMsg = ""
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := a.cms.List(ctx, site, catID, pageNum)
		a.mu.Lock()
		if a.selectedSiteKey != site.Key || a.selectedCatID != catID {
			a.mu.Unlock()
			return
		}
		a.loading = false
		if err != nil {
			a.videos = nil
			a.statusMsg = "加载失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		if len(res.Categories) > 0 && len(a.categories) == 0 {
			a.categories = res.Categories
		}
		pc := res.PageCount
		if pc < 1 {
			pc = 1
		}
		a.pageCount = pc
		a.videos = res.List
		if len(res.List) == 0 {
			a.statusMsg = "该分类暂无数据"
		}
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) selectCategory(catID string) {
	site, ok := a.findSite(a.selectedSiteKeyNow())
	if !ok {
		return
	}
	a.loadPage(site, catID, 1)
}

func (a *AppState) selectedSiteKeyNow() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.selectedSiteKey
}

func (a *AppState) loadNextPage() {
	a.mu.RLock()
	if a.loading || a.loadingMore {
		a.mu.RUnlock()
		return
	}
	curPage := a.page
	maxPage := a.pageCount
	selectedKey := a.selectedSiteKey
	catID := a.selectedCatID
	a.mu.RUnlock()
	if curPage >= maxPage {
		return
	}
	site, ok := a.findSite(selectedKey)
	if !ok {
		return
	}
	nextPage := curPage + 1
	a.mu.Lock()
	a.loadingMore = true
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := a.cms.List(ctx, site, catID, nextPage)
		a.mu.Lock()
		a.loadingMore = false
		if a.selectedSiteKey != site.Key || a.selectedCatID != catID {
			a.mu.Unlock()
			return
		}
		if err != nil {
			a.statusMsg = "加载更多失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		if res.PageCount > 0 {
			a.pageCount = res.PageCount
		}
		seen := make(map[string]struct{}, len(a.videos))
		for _, it := range a.videos {
			seen[it.ID] = struct{}{}
		}
		merged := append([]cms.VodItem{}, a.videos...)
		for _, it := range res.List {
			if _, dup := seen[it.ID]; !dup {
				seen[it.ID] = struct{}{}
				merged = append(merged, it)
			}
		}
		a.page = nextPage
		a.videos = merged
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) isPlayerExpanded() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.fullScreenMode != fsNone
}

func (a *AppState) togglePageFullScreen() {
	a.mu.Lock()
	cur := a.fullScreenMode
	a.mu.Unlock()
	if cur == fsPage {
		a.mu.Lock()
		a.fullScreenMode = fsNone
		a.mu.Unlock()
	} else {
		a.mu.Lock()
		a.fullScreenMode = fsPage
		a.mu.Unlock()
	}
	a.requestRedraw()
}

func (a *AppState) toggleWindowFullScreen() {
	a.mu.Lock()
	cur := a.fullScreenMode
	w := a.playerWin
	if w == nil || w.IsDestroyed() {
		w = a.mainWin
	}
	a.mu.Unlock()
	if w == nil || w.IsDestroyed() {
		return
	}
	if cur == fsWindow {
		a.mu.Lock()
		a.fullScreenMode = fsNone
		a.mu.Unlock()
		if w.IsFullScreen() {
			w.ToggleFullScreen()
		}
	} else {
		a.mu.Lock()
		a.fullScreenMode = fsWindow
		a.mu.Unlock()
		if !w.IsFullScreen() {
			w.ToggleFullScreen()
		}
	}
	a.requestRedraw()
}

func (a *AppState) exitPlayerFullScreen() {
	a.mu.Lock()
	wasFull := a.fullScreenMode != fsNone
	a.fullScreenMode = fsNone
	w := a.playerWin
	if w == nil || w.IsDestroyed() {
		w = a.mainWin
	}
	a.mu.Unlock()
	if w != nil && !w.IsDestroyed() && w.IsFullScreen() {
		w.ToggleFullScreen()
	}
	if wasFull {
		a.requestRedraw()
	}
}

// --- search ---

func (a *AppState) selectSearchAllSites() {
	a.mu.Lock()
	a.searchSelectedKeys = map[string]bool{}
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) toggleSearchSite(key string) {
	a.mu.Lock()
	next := make(map[string]bool, len(a.searchSelectedKeys)+1)
	for k, v := range a.searchSelectedKeys {
		if v {
			next[k] = true
		}
	}
	if next[key] {
		delete(next, key)
	} else {
		next[key] = true
	}
	a.searchSelectedKeys = next
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) runSearch(keyword string) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return
	}
	a.mu.RLock()
	allSites := a.sites
	selected := a.searchSelectedKeys
	a.mu.RUnlock()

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
	a.mu.Lock()
	a.searching = true
	a.searchResults = nil
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		results := a.cms.AggregateSearch(ctx, targetSites, kw)
		a.mu.Lock()
		a.searching = false
		a.searchResults = results
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

// --- detail & player window ---

// ensurePlayerWindow opens (or focuses) the standalone player window.
// Must be called on the main thread (from a UI event handler).
func (a *AppState) ensurePlayerWindow() {
	a.mu.Lock()
	w := a.playerWin
	a.mu.Unlock()
	if w != nil && !w.IsDestroyed() {
		w.Focus()
		a.mu.Lock()
		a.detailOpen = false
		a.mu.Unlock()
		return
	}

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:     "ZyMyGo 播放器",
		Width:     1180,
		Height:    760,
		MinWidth:  780,
		MinHeight: 500,
		Content: ui.View(func(c *ui.Context) {
			a.SetPlayerInvalidate(c.Services().Invalidate)
			detailPlayerView(c, a, true)
		}),
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		a.cleanupPlayerWindow(win)
	})

	a.mu.Lock()
	a.playerWin = win
	a.detailOpen = false
	a.mu.Unlock()
}

// cleanupPlayerWindow releases the standalone player window state. Called from
// the window's OnClose handler and from closeDetail; idempotent.
func (a *AppState) cleanupPlayerWindow(win *mygo.Window) {
	a.mu.Lock()
	if a.playerWin != nil && win != nil && a.playerWin != win {
		a.mu.Unlock()
		return
	}
	a.playerWin = nil
	a.playerInvalidate = nil
	a.fullScreenMode = fsNone
	a.detailOpen = false
	a.mu.Unlock()

	a.player.Close()
	a.reloadHistory()
	a.requestRedraw()
}

func (a *AppState) openDetail(site cms.Site, vodID string) {
	a.ensurePlayerWindow()

	a.mu.Lock()
	a.detailSite = site
	a.detail = nil
	a.detailLoading = true
	a.activeLineIdx = 0
	a.activeEpIdx = 0
	a.mu.Unlock()

	a.player.Close() // release the previous episode's player resource

	fav, _ := a.store.IsFavorite(site.Key, vodID)
	savedRec, _ := a.store.GetProgress(site.Key, vodID)
	a.mu.Lock()
	a.isFav = fav
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		det, err := a.cms.Detail(ctx, site, vodID)

		a.mu.Lock()
		a.detailLoading = false
		if err != nil {
			a.mu.Unlock()
			a.player.SetError("加载详情失败: " + err.Error())
			a.requestRedraw()
			return
		}
		a.detail = det
		lineIdx, epIdx := matchSavedEpisode(det, savedRec)
		a.mu.Unlock()

		a.mu.RLock()
		w := a.playerWin
		title := det.Name
		a.mu.RUnlock()
		if w != nil && !w.IsDestroyed() && title != "" {
			w.SetTitle(title + " - ZyMyGo")
		}
		if len(det.Sources) > 0 && len(det.Sources[lineIdx].Episodes) > 0 {
			a.playEpisode(lineIdx, epIdx)
		}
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

// playEpisode starts playback of det.Sources[lineIdx].Episodes[epIdx].
// Safe from any goroutine (called from the OnEpisodeEnd callback too).
func (a *AppState) playEpisode(lineIdx, epIdx int) {
	a.mu.RLock()
	det := a.detail
	site := a.detailSite
	useProxy := a.useProxy
	a.mu.RUnlock()
	if det == nil || lineIdx < 0 || lineIdx >= len(det.Sources) {
		return
	}
	src := det.Sources[lineIdx]
	if epIdx < 0 || epIdx >= len(src.Episodes) {
		return
	}
	ep := src.Episodes[epIdx]

	a.mu.Lock()
	a.activeLineIdx = lineIdx
	a.activeEpIdx = epIdx
	a.mu.Unlock()

	err := a.player.Play(player.PlayRequest{
		SiteKey:     site.Key,
		VodID:       det.ID,
		VodName:     det.Name,
		VodPic:      det.Pic,
		PlaySource:  src.Name,
		EpisodeName: ep.Name,
		URL:         ep.URL,
		UseProxy:    useProxy,
	})
	if err != nil {
		log.Printf("play episode %s/%s failed: %v", site.Key, det.ID, err)
	}
}

// selectEpisode is the UI-facing wrapper around playEpisode.
func (a *AppState) selectEpisode(lineIdx, epIdx int) { a.playEpisode(lineIdx, epIdx) }

// selectSource switches the play source line, resetting to its first episode.
func (a *AppState) selectSource(lineIdx int) {
	a.mu.RLock()
	det := a.detail
	a.mu.RUnlock()
	if det == nil || lineIdx < 0 || lineIdx >= len(det.Sources) {
		return
	}
	if len(det.Sources[lineIdx].Episodes) > 0 {
		a.playEpisode(lineIdx, 0)
	} else {
		a.mu.Lock()
		a.activeLineIdx = lineIdx
		a.mu.Unlock()
		a.requestRedraw()
	}
}

func (a *AppState) closeDetail() {
	a.exitPlayerFullScreen()
	a.mu.Lock()
	w := a.playerWin
	a.mu.Unlock()
	if w != nil && !w.IsDestroyed() {
		w.Close() // OnClose runs cleanupPlayerWindow
		return
	}
	a.cleanupPlayerWindow(nil)
}

// --- favorites & history ---

func (a *AppState) toggleFavorite() {
	a.mu.RLock()
	det := a.detail
	site := a.detailSite
	isFav := a.isFav
	a.mu.RUnlock()
	if det == nil {
		return
	}
	if isFav {
		_ = a.store.RemoveFavorite(site.Key, det.ID)
	} else {
		_ = a.store.AddFavorite(store.FavoriteRecord{
			SiteKey: site.Key,
			VodID:   det.ID,
			VodName: det.Name,
			VodPic:  det.Pic,
			Remarks: det.Remarks,
		})
	}
	a.mu.Lock()
	a.isFav = !isFav
	a.mu.Unlock()
	a.reloadFavorites()
}

func (a *AppState) reloadFavorites() {
	favs, err := a.store.ListFavorites()
	if err == nil {
		a.mu.Lock()
		a.favorites = favs
		a.mu.Unlock()
		a.requestRedraw()
	}
}

func (a *AppState) reloadHistory() {
	hist, err := a.store.ListHistory(100)
	if err == nil {
		a.mu.Lock()
		a.history = hist
		a.mu.Unlock()
		a.requestRedraw()
	}
}

func (a *AppState) removeFavorite(siteKey, vodID string) {
	if a.store == nil {
		return
	}
	_ = a.store.RemoveFavorite(siteKey, vodID)
	a.mu.Lock()
	if a.detail != nil && a.detailSite.Key == siteKey && a.detail.ID == vodID {
		a.isFav = false
	}
	a.mu.Unlock()
	a.reloadFavorites()
}

func (a *AppState) deleteHistory(siteKey, vodID string) {
	if a.store == nil {
		return
	}
	_ = a.store.DeleteHistory(siteKey, vodID)
	a.reloadHistory()
}

func (a *AppState) clearHistory() {
	if a.store == nil {
		return
	}
	if hist, err := a.store.ListHistory(1000); err == nil {
		for _, rec := range hist {
			_ = a.store.DeleteHistory(rec.SiteKey, rec.VodID)
		}
	}
	a.reloadHistory()
}

// resumeHistory replays a history/favorite record's episode if it is still
// listed in the current detail; returns false when it cannot be matched.
func (a *AppState) resumeHistory(rec store.HistoryRecord) bool {
	site, ok := a.findSite(rec.SiteKey)
	if !ok {
		return false
	}
	a.openDetail(site, rec.VodID)
	return true
}

// --- settings ---

func (a *AppState) setUseProxy(enabled bool) {
	a.mu.Lock()
	a.useProxy = enabled
	a.mu.Unlock()
	val := "false"
	if enabled {
		val = "true"
	}
	_ = a.store.SetSetting("use_proxy", val)
	a.requestRedraw()
}

func (a *AppState) setAppearance(mode string) {
	if mode != appearanceDark && mode != appearanceLight && mode != appearanceSystem {
		mode = appearanceDark
	}
	a.mu.Lock()
	a.appearance = mode
	a.mu.Unlock()
	applyAppearance(mode)
	_ = a.store.SetSetting("appearance", mode)
	a.requestRedraw()
}

func (a *AppState) togglePlayerPanel() {
	a.mu.Lock()
	a.playerPanelOpen = !a.playerPanelOpen
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) setPlayerSideTab(tab string) {
	a.mu.Lock()
	a.playerSideTab = tab
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) addSite() {
	a.mu.RLock()
	key := strings.TrimSpace(a.newSiteKey)
	name := strings.TrimSpace(a.newSiteName)
	group := strings.TrimSpace(a.newSiteGroup)
	api := strings.TrimSpace(a.newSiteAPI)
	count := len(a.sites)
	selectedKey := a.selectedSiteKey
	a.mu.RUnlock()

	if api == "" {
		a.mu.Lock()
		a.settingsMsg = "请填写 CMS API 地址"
		a.mu.Unlock()
		a.requestRedraw()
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
	}, count); err != nil {
		a.mu.Lock()
		a.settingsMsg = "保存失败: " + err.Error()
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	a.mu.Lock()
	a.newSiteKey, a.newSiteName, a.newSiteGroup, a.newSiteAPI = "", "", "", ""
	a.settingsMsg = "已添加站点: " + name
	a.mu.Unlock()
	a.reloadSites()
	if selectedKey == "" {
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
	a.mu.Lock()
	if a.searchSelectedKeys[key] {
		next := make(map[string]bool, len(a.searchSelectedKeys))
		for k, v := range a.searchSelectedKeys {
			if v && k != key {
				next[k] = true
			}
		}
		a.searchSelectedKeys = next
	}
	selectedWasKey := a.selectedSiteKey == key
	a.mu.Unlock()
	a.reloadSites()
	if selectedWasKey {
		a.mu.Lock()
		a.selectedSiteKey = ""
		a.categories = nil
		a.videos = nil
		sites := a.sites
		a.mu.Unlock()
		for _, s := range sites {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}

func (a *AppState) importSitesFromInput() {
	a.mu.RLock()
	raw := strings.TrimSpace(a.importJSON)
	selectedKey := a.selectedSiteKey
	a.mu.RUnlock()
	if raw == "" {
		a.mu.Lock()
		a.settingsMsg = "请粘贴站点 JSON 配置"
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	n, err := a.store.ImportSitesJSON([]byte(raw))
	if err != nil {
		a.mu.Lock()
		a.settingsMsg = "导入失败: " + err.Error()
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	a.mu.Lock()
	a.importJSON = ""
	a.settingsMsg = fmt.Sprintf("成功导入 %d 个站点", n)
	a.mu.Unlock()
	a.reloadSites()
	if selectedKey == "" {
		for _, s := range a.activeSites() {
			a.selectSite(s.Key)
			break
		}
	}
}

func (a *AppState) aria2Config() aria2.Config {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return aria2.Config{
		RPCURL: strings.TrimSpace(a.aria2RPCURL),
		Secret: strings.TrimSpace(a.aria2Secret),
		Dir:    strings.TrimSpace(a.aria2Dir),
	}
}

func (a *AppState) saveAria2Settings() {
	cfg := a.aria2Config()
	if cfg.RPCURL == "" {
		cfg.RPCURL = aria2.DefaultRPCURL
		a.mu.Lock()
		a.aria2RPCURL = cfg.RPCURL
		a.mu.Unlock()
	}
	_ = a.store.SetSetting("aria2_rpc_url", cfg.RPCURL)
	_ = a.store.SetSetting("aria2_secret", cfg.Secret)
	_ = a.store.SetSetting("aria2_dir", cfg.Dir)
	a.mu.Lock()
	a.aria2Msg = "Aria2 配置已保存"
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) testAria2Connection() {
	cfg := a.aria2Config()
	a.mu.Lock()
	a.aria2Msg = "正在测试 Aria2 连接..."
	a.mu.Unlock()
	a.requestRedraw()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		ver, err := a.aria2.GetVersion(ctx, cfg)
		a.mu.Lock()
		if err != nil {
			a.aria2Msg = "连接失败: " + err.Error()
		} else {
			a.aria2Msg = "连接成功，Aria2 版本: " + ver
		}
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) downloadCurrentEpisode() {
	a.mu.RLock()
	det := a.detail
	li := a.activeLineIdx
	ei := a.activeEpIdx
	a.mu.RUnlock()
	if det == nil {
		a.setPlayerNotice("当前没有可下载的影片", 3*time.Second)
		return
	}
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
		if err != nil {
			a.setPlayerNotice("下载推送失败: "+err.Error(), 4*time.Second)
			return
		}
		a.setPlayerNotice(fmt.Sprintf("已推送至 Aria2：%s (GID: %s)", filename, gid), 3*time.Second)
	}()
}

// --- source health monitoring ---

func (a *AppState) checkAllSites() {
	a.mu.RLock()
	checking := a.siteChecking
	sites := a.sites
	a.mu.RUnlock()
	if checking {
		return
	}
	if len(sites) == 0 {
		a.mu.Lock()
		a.settingsMsg = "没有可监测的片源"
		a.mu.Unlock()
		a.requestRedraw()
		return
	}

	a.mu.Lock()
	a.siteChecking = true
	initial := make(map[string]cms.SiteCheckResult, len(sites))
	for _, s := range sites {
		initial[s.Key] = cms.SiteCheckResult{Key: s.Key, Status: cms.HealthChecking}
	}
	a.siteHealth = initial
	a.settingsMsg = fmt.Sprintf("正在监测 %d 个片源...", len(sites))
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		results := a.cms.CheckSites(ctx, sites, 6, 8*time.Second, func(res cms.SiteCheckResult) {
			a.mu.Lock()
			next := make(map[string]cms.SiteCheckResult, len(a.siteHealth)+1)
			for k, v := range a.siteHealth {
				next[k] = v
			}
			next[res.Key] = res
			a.siteHealth = next
			a.mu.Unlock()
			a.requestRedraw()
		})

		okCount, failCount := 0, 0
		for _, r := range results {
			if r.Status == cms.HealthOK {
				okCount++
			} else {
				failCount++
			}
		}
		a.mu.Lock()
		a.siteChecking = false
		a.settingsMsg = fmt.Sprintf("监测完成：可用 %d 个，失败 %d 个", okCount, failCount)
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) checkSingleSite(site cms.Site) {
	a.mu.Lock()
	next := make(map[string]cms.SiteCheckResult, len(a.siteHealth)+1)
	for k, v := range a.siteHealth {
		next[k] = v
	}
	next[site.Key] = cms.SiteCheckResult{Key: site.Key, Status: cms.HealthChecking}
	a.siteHealth = next
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		res := a.cms.CheckSite(ctx, site)
		a.mu.Lock()
		next := make(map[string]cms.SiteCheckResult, len(a.siteHealth)+1)
		for k, v := range a.siteHealth {
			next[k] = v
		}
		next[res.Key] = res
		a.siteHealth = next
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) failedActiveSiteCount() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	count := 0
	for _, s := range a.sites {
		if s.Active && a.siteHealth[s.Key].Status == cms.HealthFailed {
			count++
		}
	}
	return count
}

func (a *AppState) disableFailedSites() {
	a.mu.RLock()
	sites := append([]cms.Site{}, a.sites...)
	health := a.siteHealth
	selectedKey := a.selectedSiteKey
	a.mu.RUnlock()

	disabled := 0
	selectedDisabled := false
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
		a.mu.Lock()
		a.settingsMsg = "没有需要关闭的失败源"
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	a.reloadSites()
	a.mu.Lock()
	a.settingsMsg = fmt.Sprintf("已一键关闭 %d 个失败源", disabled)
	a.mu.Unlock()
	a.requestRedraw()
	if selectedDisabled {
		a.mu.Lock()
		a.selectedSiteKey = ""
		a.categories = nil
		a.videos = nil
		sites := a.sites
		a.mu.Unlock()
		for _, s := range sites {
			if s.Active {
				a.selectSite(s.Key)
				break
			}
		}
	}
}
