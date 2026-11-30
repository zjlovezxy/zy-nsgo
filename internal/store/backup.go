package store

import (
	"encoding/json"
	"fmt"
	"time"

	"zy-nsgo/internal/cms"
)

// BackupData holds a full export of sites, favorites, history, and settings.
type BackupData struct {
	Version    int               `json:"version"`
	ExportedAt int64             `json:"exported_at"`
	Sites      []cms.Site        `json:"sites"`
	Favorites  []FavoriteRecord  `json:"favorites"`
	History    []HistoryRecord   `json:"history"`
	Settings   map[string]string `json:"settings"`
}

// ExportBackupJSON serializes all store tables to formatted JSON.
func (s *Store) ExportBackupJSON() ([]byte, error) {
	sites, err := s.ListSites()
	if err != nil {
		return nil, fmt.Errorf("export sites: %w", err)
	}
	favs, err := s.ListFavorites()
	if err != nil {
		return nil, fmt.Errorf("export favorites: %w", err)
	}
	hist, err := s.ListHistory(1000)
	if err != nil {
		return nil, fmt.Errorf("export history: %w", err)
	}
	settings, err := s.listAllSettings()
	if err != nil {
		return nil, fmt.Errorf("export settings: %w", err)
	}

	b := BackupData{
		Version:    1,
		ExportedAt: time.Now().Unix(),
		Sites:      sites,
		Favorites:  favs,
		History:    hist,
		Settings:   settings,
	}
	return json.MarshalIndent(b, "", "  ")
}

// ImportBackupJSON restores sites, favorites, history, and settings from a backup JSON payload.
func (s *Store) ImportBackupJSON(data []byte) (BackupData, error) {
	var b BackupData
	if err := json.Unmarshal(data, &b); err != nil {
		return b, fmt.Errorf("解析备份 JSON 失败: %w", err)
	}
	for i, site := range b.Sites {
		if err := s.UpsertSite(site, i); err != nil {
			return b, fmt.Errorf("恢复片源 %q 失败: %w", site.Key, err)
		}
	}
	for _, fav := range b.Favorites {
		if err := s.AddFavorite(fav); err != nil {
			return b, fmt.Errorf("恢复收藏失败: %w", err)
		}
	}
	for _, h := range b.History {
		if err := s.SaveProgress(h); err != nil {
			return b, fmt.Errorf("恢复历史失败: %w", err)
		}
	}
	for k, v := range b.Settings {
		if err := s.SetSetting(k, v); err != nil {
			return b, fmt.Errorf("恢复设置 %q 失败: %w", k, err)
		}
	}
	return b, nil
}

func (s *Store) listAllSettings() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}
