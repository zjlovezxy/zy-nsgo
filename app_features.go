package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/aria2"
	"zy-nsgo/internal/cms"
	"zy-nsgo/internal/player"
)

func appearanceToIdx(mode string) int {
	switch mode {
	case appearanceLight:
		return 1
	case appearanceSystem:
		return 2
	default:
		return 0
	}
}

func (a *AppState) applyAppearance(mode string) {
	if mode != appearanceDark && mode != appearanceLight && mode != appearanceSystem {
		mode = appearanceDark
	}
	a.appearance.Set(mode)
	a.appearanceIdx.Set(appearanceToIdx(mode))
	_ = a.store.SetSetting("appearance", mode)
	switch mode {
	case appearanceLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case appearanceSystem:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	default:
		mygo.Theme.SetSource(mygo.ThemeDark)
	}
}

func (a *AppState) applyAppearanceByIndex(idx int) {
	switch idx {
	case 1:
		a.applyAppearance(appearanceLight)
	case 2:
		a.applyAppearance(appearanceSystem)
	default:
		a.applyAppearance(appearanceDark)
	}
}

func (a *AppState) activeTheme() *ui.Theme {
	switch a.appearance.Get() {
	case appearanceLight:
		return themeLight
	case appearanceSystem:
		if a.systemDark.Get() {
			return themeDark
		}
		return themeLight
	default:
		return themeDark
	}
}

func skipLabelFromSeconds(sec int) string {
	if sec <= 0 {
		return "不跳过"
	}
	return fmt.Sprintf("%d 秒", sec)
}

func skipSecondsFromLabel(label string) int {
	switch strings.TrimSpace(label) {
	case "30 秒":
		return 30
	case "60 秒":
		return 60
	case "90 秒":
		return 90
	case "120 秒":
		return 120
	case "150 秒":
		return 150
	default:
		return 0
	}
}

func rateFromLabel(label string) float64 {
	switch strings.TrimSpace(label) {
	case "1.25x":
		return 1.25
	case "1.5x":
		return 1.5
	case "2.0x":
		return 2.0
	default:
		return 1.0
	}
}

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

func (a *AppState) selectSearchGroup(group string) {
	a.searchGroupFilter.Set(group)
	if group == "" {
		a.searchSelectedKeys.Set(map[string]bool{})
		return
	}
	next := make(map[string]bool)
	for _, s := range a.activeSites() {
		if strings.TrimSpace(s.Group) == group {
			next[s.Key] = true
		}
	}
	a.searchSelectedKeys.Set(next)
}

func (a *AppState) togglePlayerAlwaysOnTop() {
	next := !a.playerAlwaysOnTop.Get()
	a.playerAlwaysOnTop.Set(next)
	if a.playerWin != nil && !a.playerWin.IsDestroyed() {
		a.playerWin.SetAlwaysOnTop(next)
	}
}

func (a *AppState) togglePlayerFullScreen() {
	if a.playerWin != nil && !a.playerWin.IsDestroyed() {
		a.playerWin.ToggleFullScreen()
	}
}

func (a *AppState) saveExternalPlayer() {
	cmd := strings.TrimSpace(a.externalPlayer.Get())
	_ = a.store.SetSetting("external_player", cmd)
	if cmd == "" {
		a.settingsMsg.Set("外部播放器已设为系统默认")
	} else {
		a.settingsMsg.Set("外部播放器已保存: " + cmd)
	}
}

func (a *AppState) setPlayerNotice(msg string, autoDismiss time.Duration) {
	a.downloadMsgSeq++
	seq := a.downloadMsgSeq
	a.downloadMsg.Set(msg)
	if autoDismiss > 0 && msg != "" {
		time.AfterFunc(autoDismiss, func() {
			a.post(func() {
				if a.downloadMsgSeq == seq {
					a.downloadMsg.Set("")
				}
			})
		})
	}
}

func (a *AppState) openInExternalPlayer() {
	det := a.detail.Get()
	if det == nil {
		a.setPlayerNotice("当前没有可播放的影片", 3*time.Second)
		return
	}
	li := a.activeLineIdx.Get()
	ei := a.activeEpIdx.Get()
	if li < 0 || li >= len(det.Sources) || ei < 0 || ei >= len(det.Sources[li].Episodes) {
		a.setPlayerNotice("请先选择剧集", 3*time.Second)
		return
	}
	ep := det.Sources[li].Episodes[ei]
	streamURL := ep.URL
	if a.useProxy.Get() && a.proxy != nil {
		streamURL = player.ResolvePlayURL(player.PlayRequest{URL: ep.URL, UseProxy: true}, a.proxy)
	}
	a.player.Pause()
	cmd := strings.TrimSpace(a.externalPlayer.Get())
	if err := player.LaunchExternalPlayer(cmd, streamURL); err != nil {
		a.setPlayerNotice("启动外部播放器失败: "+err.Error(), 4*time.Second)
		return
	}
	a.setPlayerNotice("已调用外部播放器打开: "+ep.Name, 3*time.Second)
}

func (a *AppState) downloadAllEpisodes() {
	det := a.detail.Get()
	if det == nil {
		a.setPlayerNotice("当前没有可下载的影片", 3*time.Second)
		return
	}
	li := a.activeLineIdx.Get()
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
		a.post(func() {
			if okCount == 0 && lastErr != nil {
				a.setPlayerNotice("批量推送失败: "+lastErr.Error(), 4*time.Second)
				return
			}
			a.setPlayerNotice(fmt.Sprintf("批量推送完成：成功 %d / %d 集", okCount, len(eps)), 3*time.Second)
		})
	}()
}

func (a *AppState) refreshDownloadTasks() {
	cfg := a.aria2Config()
	a.downloadsBusy.Set(true)
	a.downloadsErr.Set("")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		tasks, err := a.aria2.ListTasks(ctx, cfg)
		a.post(func() {
			a.downloadsBusy.Set(false)
			if err != nil {
				a.downloadsErr.Set("获取 Aria2 任务失败: " + err.Error())
				return
			}
			a.downloadTasks.Set(tasks)
		})
	}()
}

func (a *AppState) pauseDownloadTask(gid string) {
	cfg := a.aria2Config()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.aria2.Pause(ctx, cfg, gid); err != nil {
			a.post(func() { a.downloadsErr.Set("暂停失败: " + err.Error()) })
			return
		}
		a.post(a.refreshDownloadTasks)
	}()
}

func (a *AppState) unpauseDownloadTask(gid string) {
	cfg := a.aria2Config()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.aria2.Unpause(ctx, cfg, gid); err != nil {
			a.post(func() { a.downloadsErr.Set("恢复失败: " + err.Error()) })
			return
		}
		a.post(a.refreshDownloadTasks)
	}()
}

func (a *AppState) removeDownloadTask(gid string) {
	cfg := a.aria2Config()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.aria2.Remove(ctx, cfg, gid); err != nil {
			a.post(func() { a.downloadsErr.Set("移除失败: " + err.Error()) })
			return
		}
		a.post(a.refreshDownloadTasks)
	}()
}

func (a *AppState) syncSubscription() {
	rawURL := strings.TrimSpace(a.subURL.Get())
	if rawURL == "" {
		a.subMsg.Set("请填写远程订阅 JSON 地址")
		return
	}
	_ = a.store.SetSetting("sub_url", rawURL)
	a.subMsg.Set("正在拉取远程订阅源...")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			a.post(func() { a.subMsg.Set("订阅地址无效: " + err.Error()) })
			return
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			a.post(func() { a.subMsg.Set("拉取失败: " + err.Error()) })
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			a.post(func() { a.subMsg.Set(fmt.Sprintf("拉取失败: HTTP %d", resp.StatusCode)) })
			return
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			a.post(func() { a.subMsg.Set("读取响应失败: " + err.Error()) })
			return
		}
		n, err := a.store.ImportSitesJSON(body)
		a.post(func() {
			if err != nil {
				a.subMsg.Set("解析订阅失败: " + err.Error())
				return
			}
			a.subMsg.Set(fmt.Sprintf("同步成功，已导入/更新 %d 个片源", n))
			a.reloadSites()
			if a.selectedSiteKey.Get() == "" {
				for _, s := range a.sites.Get() {
					if s.Active {
						a.selectSite(s.Key)
						break
					}
				}
			}
		})
	}()
}

func (a *AppState) exportBackup() {
	data, err := a.store.ExportBackupJSON()
	if err != nil {
		a.backupMsg.Set("导出失败: " + err.Error())
		return
	}
	a.backupJSON.Set(string(data))
	a.backupMsg.Set("已生成完整备份 JSON（包含片源、收藏、历史与设置），可复制保存")
}

func (a *AppState) importBackup() {
	raw := strings.TrimSpace(a.backupJSON.Get())
	if raw == "" {
		a.backupMsg.Set("请先粘贴备份 JSON 内容")
		return
	}
	b, err := a.store.ImportBackupJSON([]byte(raw))
	if err != nil {
		a.backupMsg.Set("恢复失败: " + err.Error())
		return
	}
	a.reloadSites()
	a.reloadFavorites()
	a.reloadHistory()
	if v, err := a.store.GetSetting("aria2_rpc_url"); err == nil && v != "" {
		a.aria2RPCURL.Set(v)
	}
	if v, err := a.store.GetSetting("aria2_secret"); err == nil {
		a.aria2Secret.Set(v)
	}
	if v, err := a.store.GetSetting("aria2_dir"); err == nil {
		a.aria2Dir.Set(v)
	}
	if v, err := a.store.GetSetting("sub_url"); err == nil {
		a.subURL.Set(v)
	}
	if v, err := a.store.GetSetting("external_player"); err == nil {
		a.externalPlayer.Set(v)
	}
	a.backupMsg.Set(fmt.Sprintf("恢复成功：%d 个片源，%d 条收藏，%d 条历史", len(b.Sites), len(b.Favorites), len(b.History)))
}
