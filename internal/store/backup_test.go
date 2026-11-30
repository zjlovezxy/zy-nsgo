package store

import (
	"testing"

	"zy-nsgo/internal/cms"
)

func TestBackupExportAndImport(t *testing.T) {
	src, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open src: %v", err)
	}
	defer src.Close()

	_ = src.UpsertSite(cms.Site{Key: "lz", Name: "量子", API: "https://example.com/api", Group: "综合", Active: true}, 0)
	_ = src.AddFavorite(FavoriteRecord{SiteKey: "lz", VodID: "1", VodName: "测试影片"})
	_ = src.SaveProgress(HistoryRecord{SiteKey: "lz", VodID: "1", VodName: "测试影片", PositionMS: 12000})
	_ = src.SetSetting("aria2_rpc_url", "http://127.0.0.1:6800/jsonrpc")

	raw, err := src.ExportBackupJSON()
	if err != nil {
		t.Fatalf("ExportBackupJSON: %v", err)
	}

	dst, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open dst: %v", err)
	}
	defer dst.Close()

	restored, err := dst.ImportBackupJSON(raw)
	if err != nil {
		t.Fatalf("ImportBackupJSON: %v", err)
	}
	if len(restored.Sites) != 1 || restored.Sites[0].Group != "综合" {
		t.Fatalf("unexpected restored sites: %+v", restored.Sites)
	}
	sites, _ := dst.ListSites()
	if len(sites) != 1 || sites[0].Group != "综合" {
		t.Fatalf("dst sites mismatch: %+v", sites)
	}
	val, _ := dst.GetSetting("aria2_rpc_url")
	if val != "http://127.0.0.1:6800/jsonrpc" {
		t.Fatalf("dst setting mismatch: %q", val)
	}
}
