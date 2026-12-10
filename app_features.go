package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"zy-nsgo/internal/aria2"
	"zy-nsgo/internal/cms"
	"zy-nsgo/internal/player"
)

// GroupedSourceEntry represents one site's match for a grouped video title.
type GroupedSourceEntry struct {
	Site cms.Site
	Item cms.VodItem
}

// GroupedSearchItem merges identical video titles across multiple CMS sites.
type GroupedSearchItem struct {
	Name    string
	Pic     string
	Year    string
	Area    string
	Remarks string
	Sources []GroupedSourceEntry
}

func groupSearchResults(results []cms.SearchResult) []GroupedSearchItem {
	index := make(map[string]int)
	var out []GroupedSearchItem
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		for _, it := range r.Items {
			norm := strings.ToLower(strings.TrimSpace(it.Name))
			if norm == "" {
				continue
			}
			idx, ok := index[norm]
			if !ok {
				idx = len(out)
				index[norm] = idx
				out = append(out, GroupedSearchItem{
					Name:    strings.TrimSpace(it.Name),
					Pic:     it.Pic,
					Year:    it.Year,
					Area:    it.Area,
					Remarks: it.Remarks,
				})
			}
			if out[idx].Pic == "" && it.Pic != "" {
				out[idx].Pic = it.Pic
			}
			if out[idx].Year == "" && it.Year != "" {
				out[idx].Year = it.Year
			}
			if out[idx].Area == "" && it.Area != "" {
				out[idx].Area = it.Area
			}
			out[idx].Sources = append(out[idx].Sources, GroupedSourceEntry{
				Site: r.Site,
				Item: it,
			})
		}
	}
	return out
}

// siteGroups returns sorted distinct non-empty group names among active sites.
func (a *AppState) siteGroups() []string {
	seen := make(map[string]bool)
	var groups []string
	for _, s := range a.activeSites() {
		g := strings.TrimSpace(s.Group)
		if g != "" && !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	sort.Strings(groups)
	return groups
}

// selectSearchGroup selects all active sites belonging to group (or clears selection when group == "").
func (a *AppState) selectSearchGroup(group string) {
	a.mu.Lock()
	a.searchGroupFilter = group
	if group == "" {
		a.searchSelectedKeys = map[string]bool{}
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	next := make(map[string]bool)
	for _, s := range a.activeSitesLocked() {
		if strings.TrimSpace(s.Group) == group {
			next[s.Key] = true
		}
	}
	a.searchSelectedKeys = next
	a.mu.Unlock()
	a.requestRedraw()
}

// activeSitesLocked is activeSites without taking a.mu (caller must hold at least RLock).
func (a *AppState) activeSitesLocked() []cms.Site {
	var out []cms.Site
	for _, s := range a.sites {
		if s.Active {
			out = append(out, s)
		}
	}
	return out
}

func (a *AppState) togglePlayerAlwaysOnTop() {
	a.mu.Lock()
	next := !a.playerAlwaysOnTop
	a.playerAlwaysOnTop = next
	w := a.playerWin
	if w == nil || w.IsDestroyed() {
		w = a.mainWin
	}
	a.mu.Unlock()
	if w != nil && !w.IsDestroyed() {
		w.SetAlwaysOnTop(next)
	}
	a.requestRedraw()
}

func (a *AppState) saveExternalPlayer() {
	a.mu.RLock()
	cmd := strings.TrimSpace(a.externalPlayer)
	a.mu.RUnlock()
	_ = a.store.SetSetting("external_player", cmd)
	if cmd == "" {
		a.mu.Lock()
		a.settingsMsg = "外部播放器已设为系统默认"
		a.mu.Unlock()
	} else {
		a.mu.Lock()
		a.settingsMsg = "外部播放器已保存: " + cmd
		a.mu.Unlock()
	}
	a.requestRedraw()
}

func (a *AppState) setPlayerNotice(msg string, autoDismiss time.Duration) {
	a.mu.Lock()
	a.downloadMsgSeq++
	seq := a.downloadMsgSeq
	a.downloadMsg = msg
	a.mu.Unlock()
	a.requestRedraw()
	if autoDismiss > 0 && msg != "" {
		time.AfterFunc(autoDismiss, func() {
			a.mu.Lock()
			if a.downloadMsgSeq == seq {
				a.downloadMsg = ""
			}
			a.mu.Unlock()
			a.requestRedraw()
		})
	}
}

// currentEpisode returns the active detail's sources and the active episode.
func (a *AppState) currentEpisode() (*cms.VodDetail, cms.Episode, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.detail == nil {
		return nil, cms.Episode{}, false
	}
	li, ei := a.activeLineIdx, a.activeEpIdx
	if li < 0 || li >= len(a.detail.Sources) {
		return a.detail, cms.Episode{}, false
	}
	if ei < 0 || ei >= len(a.detail.Sources[li].Episodes) {
		return a.detail, cms.Episode{}, false
	}
	return a.detail, a.detail.Sources[li].Episodes[ei], true
}

func (a *AppState) openInExternalPlayer() {
	det, ep, ok := a.currentEpisode()
	if det == nil {
		a.setPlayerNotice("当前没有可播放的影片", 3*time.Second)
		return
	}
	if !ok {
		a.setPlayerNotice("请先选择剧集", 3*time.Second)
		return
	}
	a.mu.RLock()
	useProxy := a.useProxy
	px := a.proxy
	a.mu.RUnlock()
	streamURL := ep.URL
	if useProxy && px != nil {
		streamURL = player.ResolvePlayURL(player.PlayRequest{URL: ep.URL, UseProxy: true}, px)
	}
	a.player.Stop()
	cmd := strings.TrimSpace(a.externalPlayerNow())
	if err := player.LaunchExternalPlayer(cmd, streamURL); err != nil {
		a.setPlayerNotice("启动外部播放器失败: "+err.Error(), 4*time.Second)
		return
	}
	a.setPlayerNotice("已调用外部播放器打开: "+ep.Name, 3*time.Second)
}

func (a *AppState) externalPlayerNow() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.externalPlayer
}

func (a *AppState) downloadAllEpisodes() {
	a.mu.RLock()
	det := a.detail
	li := a.activeLineIdx
	a.mu.RUnlock()
	if det == nil {
		a.setPlayerNotice("当前没有可下载的影片", 3*time.Second)
		return
	}
	if li < 0 || li >= len(det.Sources) || len(det.Sources[li].Episodes) == 0 {
		a.setPlayerNotice("当前线路没有可下载的剧集", 3*time.Second)
		return
	}
	eps := det.Sources[li].Episodes
	cfg := a.aria2Config()
	a.setPlayerNotice(fmt.Sprintf("正在批量推送 %d 集至 Aria2...", len(eps)), 0)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		okCount := 0
		var lastErr error
		for _, ep := range eps {
			filename := aria2.SanitizeFilename(det.Name, ep.Name, ep.URL)
			if _, err := a.aria2.AddURI(ctx, cfg, ep.URL, filename); err != nil {
				lastErr = err
			} else {
				okCount++
			}
		}
		if okCount == 0 && lastErr != nil {
			a.setPlayerNotice("批量推送失败: "+lastErr.Error(), 4*time.Second)
			return
		}
		a.setPlayerNotice(fmt.Sprintf("批量推送完成：成功 %d / %d 集", okCount, len(eps)), 3*time.Second)
	}()
}

func (a *AppState) refreshDownloadTasks() {
	cfg := a.aria2Config()
	a.mu.Lock()
	a.downloadsBusy = true
	a.downloadsErr = ""
	a.mu.Unlock()
	a.requestRedraw()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		tasks, err := a.aria2.ListTasks(ctx, cfg)
		a.mu.Lock()
		a.downloadsBusy = false
		if err != nil {
			a.downloadsErr = "获取 Aria2 任务失败: " + err.Error()
		} else {
			a.downloadTasks = tasks
			a.downloadsErr = ""
		}
		a.mu.Unlock()
		a.requestRedraw()
	}()
}

func (a *AppState) pauseDownloadTask(gid string) {
	cfg := a.aria2Config()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.aria2.Pause(ctx, cfg, gid); err != nil {
			a.mu.Lock()
			a.downloadsErr = "暂停失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		a.refreshDownloadTasks()
	}()
}

func (a *AppState) unpauseDownloadTask(gid string) {
	cfg := a.aria2Config()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.aria2.Unpause(ctx, cfg, gid); err != nil {
			a.mu.Lock()
			a.downloadsErr = "恢复失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		a.refreshDownloadTasks()
	}()
}

func (a *AppState) removeDownloadTask(gid string) {
	cfg := a.aria2Config()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.aria2.Remove(ctx, cfg, gid); err != nil {
			a.mu.Lock()
			a.downloadsErr = "移除失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		a.refreshDownloadTasks()
	}()
}

func (a *AppState) syncSubscription() {
	a.mu.RLock()
	rawURL := strings.TrimSpace(a.subURL)
	selectedKey := a.selectedSiteKey
	a.mu.RUnlock()
	if rawURL == "" {
		a.mu.Lock()
		a.subMsg = "请填写远程订阅 JSON 地址"
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	_ = a.store.SetSetting("sub_url", rawURL)
	a.mu.Lock()
	a.subMsg = "正在拉取远程订阅源..."
	a.mu.Unlock()
	a.requestRedraw()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			a.mu.Lock()
			a.subMsg = "订阅地址无效: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			a.mu.Lock()
			a.subMsg = "拉取失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			a.mu.Lock()
			a.subMsg = fmt.Sprintf("拉取失败: HTTP %d", resp.StatusCode)
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			a.mu.Lock()
			a.subMsg = "读取响应失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		n, err := a.store.ImportSitesJSON(body)
		if err != nil {
			a.mu.Lock()
			a.subMsg = "解析订阅失败: " + err.Error()
			a.mu.Unlock()
			a.requestRedraw()
			return
		}
		a.mu.Lock()
		a.subMsg = fmt.Sprintf("同步成功，已导入/更新 %d 个片源", n)
		a.mu.Unlock()
		a.reloadSites()
		if selectedKey == "" {
			for _, s := range a.activeSites() {
				a.selectSite(s.Key)
				break
			}
		}
	}()
}

func (a *AppState) exportBackup() {
	data, err := a.store.ExportBackupJSON()
	if err != nil {
		a.mu.Lock()
		a.backupMsg = "导出失败: " + err.Error()
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	a.mu.Lock()
	a.backupJSON = string(data)
	a.backupMsg = "已生成完整备份 JSON（包含片源、收藏、历史与设置），可复制保存"
	a.mu.Unlock()
	a.requestRedraw()
}

func (a *AppState) importBackup() {
	a.mu.RLock()
	raw := strings.TrimSpace(a.backupJSON)
	a.mu.RUnlock()
	if raw == "" {
		a.mu.Lock()
		a.backupMsg = "请先粘贴备份 JSON 内容"
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	b, err := a.store.ImportBackupJSON([]byte(raw))
	if err != nil {
		a.mu.Lock()
		a.backupMsg = "恢复失败: " + err.Error()
		a.mu.Unlock()
		a.requestRedraw()
		return
	}
	a.reloadSites()
	a.reloadFavorites()
	a.reloadHistory()

	a.mu.Lock()
	if v, err := a.store.GetSetting("aria2_rpc_url"); err == nil && v != "" {
		a.aria2RPCURL = v
	}
	if v, err := a.store.GetSetting("aria2_secret"); err == nil {
		a.aria2Secret = v
	}
	if v, err := a.store.GetSetting("aria2_dir"); err == nil {
		a.aria2Dir = v
	}
	if v, err := a.store.GetSetting("sub_url"); err == nil {
		a.subURL = v
	}
	if v, err := a.store.GetSetting("external_player"); err == nil {
		a.externalPlayer = v
	}
	a.backupMsg = fmt.Sprintf("恢复成功：%d 个片源，%d 条收藏，%d 条历史", len(b.Sites), len(b.Favorites), len(b.History))
	a.mu.Unlock()
	a.requestRedraw()
}
