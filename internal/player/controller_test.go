package player

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/proxy"
	"zy-nsgo/internal/store"
)

func TestResolvePlayURL(t *testing.T) {
	px := proxy.NewServer(true)
	if err := px.Start(); err != nil {
		t.Fatalf("proxy Start failed: %v", err)
	}
	defer px.Close()

	direct := ResolvePlayURL(PlayRequest{
		URL:      "https://cdn.example.com/movie.m3u8",
		UseProxy: false,
	}, px)
	if direct != "https://cdn.example.com/movie.m3u8" {
		t.Fatalf("expected direct URL, got %q", direct)
	}

	proxiedHLS := ResolvePlayURL(PlayRequest{
		URL:      "https://cdn.example.com/movie.m3u8",
		UseProxy: true,
	}, px)
	if !strings.HasPrefix(proxiedHLS, px.BaseURL()+"/playlist.m3u8?") {
		t.Fatalf("expected proxied m3u8 URL, got %q", proxiedHLS)
	}

	directMP4 := ResolvePlayURL(PlayRequest{
		URL:      "https://cdn.example.com/movie.mp4",
		UseProxy: true,
	}, px)
	if directMP4 != "https://cdn.example.com/movie.mp4" {
		t.Fatalf("expected direct MP4 when no custom headers, got %q", directMP4)
	}

	proxiedMP4WithHeaders := ResolvePlayURL(PlayRequest{
		URL:      "https://cdn.example.com/movie.mp4",
		Headers:  map[string]string{"Referer": "https://ref.example.com"},
		UseProxy: true,
	}, px)
	if !strings.HasPrefix(proxiedMP4WithHeaders, px.BaseURL()+"/segment.ts?") {
		t.Fatalf("expected proxied seg URL for MP4 with headers, got %q", proxiedMP4WithHeaders)
	}
}

func TestComputeResumePosition(t *testing.T) {
	epURL := "https://cdn.example.com/1.m3u8"
	if got := computeResumePosition(&store.HistoryRecord{EpisodeURL: epURL, PositionMS: 2000, DurationMS: 60000}, epURL); got != 0 {
		t.Fatalf("expected 0 for <=3s position, got %v", got)
	}
	if got := computeResumePosition(&store.HistoryRecord{EpisodeURL: epURL, PositionMS: 57000, DurationMS: 60000}, epURL); got != 0 {
		t.Fatalf("expected 0 near end of episode, got %v", got)
	}
	if got := computeResumePosition(&store.HistoryRecord{EpisodeURL: "https://cdn.example.com/2.m3u8", PositionMS: 20000, DurationMS: 60000}, epURL); got != 0 {
		t.Fatalf("expected 0 for different episode URL, got %v", got)
	}
	if got := computeResumePosition(&store.HistoryRecord{EpisodeURL: epURL, PositionMS: 25000, DurationMS: 60000}, epURL); got != 25*time.Second {
		t.Fatalf("expected 25s, got %v", got)
	}
}

func TestClampSeekTarget(t *testing.T) {
	if got := clampSeekTarget(5*time.Second, 60*time.Second, -10*time.Second); got != 0 {
		t.Fatalf("expected clamp to 0, got %v", got)
	}
	if got := clampSeekTarget(55*time.Second, 60*time.Second, 10*time.Second); got != 60*time.Second {
		t.Fatalf("expected clamp to duration, got %v", got)
	}
	if got := clampSeekTarget(20*time.Second, 60*time.Second, 10*time.Second); got != 30*time.Second {
		t.Fatalf("expected 30s, got %v", got)
	}
}

func TestParseSavedVolume(t *testing.T) {
	if got := parseSavedVolume(""); got != 1.0 {
		t.Fatalf("expected 1.0 for empty, got %v", got)
	}
	if got := parseSavedVolume("0.45"); got != 0.45 {
		t.Fatalf("expected 0.45, got %v", got)
	}
	if got := parseSavedVolume("1.5"); got != 1.0 {
		t.Fatalf("expected clamp to 1.0, got %v", got)
	}
	if got := parseSavedVolume("-0.2"); got != 1.0 {
		t.Fatalf("expected fallback 1.0 for negative, got %v", got)
	}
}

func openMemoryStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open in-memory store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func failingOpener(err error) func(string) (*ui.VideoPlayer, error) {
	return func(string) (*ui.VideoPlayer, error) { return nil, err }
}

func TestPlayErrorPath(t *testing.T) {
	st := openMemoryStore(t)
	wantErr := errors.New("no media framework")
	var capturedURL string
	c := NewController(st, nil, func(raw string) (*ui.VideoPlayer, error) {
		capturedURL = raw
		return nil, wantErr
	})
	err := c.Play(PlayRequest{SiteKey: "s1", VodID: "v1", URL: "https://cdn.example.com/a.mp4"})
	if err == nil {
		t.Fatal("expected Play to return the opener error")
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected wrapped opener error, got %v", err)
	}
	if capturedURL != "https://cdn.example.com/a.mp4" {
		t.Fatalf("opener received %q", capturedURL)
	}
	snap := c.Snapshot()
	if snap.HasPlayer || snap.Ready {
		t.Fatal("expected no player after failed open")
	}
	if snap.Source != "https://cdn.example.com/a.mp4" {
		t.Fatalf("expected source set to resolved URL, got %q", snap.Source)
	}
	if !strings.Contains(snap.Error, "no media framework") {
		t.Fatalf("expected error message in snapshot, got %q", snap.Error)
	}
	if !snap.Paused {
		t.Fatal("expected paused state after failed open")
	}
}

func TestSyncFrameWithoutPlayerIsNoop(t *testing.T) {
	c := NewController(nil, nil, failingOpener(errors.New("x")))
	c.SyncFrame() // must not panic
	snap := c.Snapshot()
	if snap.HasPlayer {
		t.Fatal("expected no player")
	}
}

func TestSkipSettingsPersist(t *testing.T) {
	st := openMemoryStore(t)
	c := NewController(st, nil, failingOpener(errors.New("x")))
	c.SetSkipIntro(12)
	c.SetSkipOutro(-5) // clamped to 0
	v, err := st.GetSetting("skip_intro_sec")
	if err != nil || v != "12" {
		t.Fatalf("expected persisted skip_intro_sec=12, got %q err=%v", v, err)
	}
	v, _ = st.GetSetting("skip_outro_sec")
	if v != "0" {
		t.Fatalf("expected persisted skip_outro_sec=0, got %q", v)
	}
	snap := c.Snapshot()
	if snap.SkipIntroSec != 12 || snap.SkipOutroSec != 0 {
		t.Fatalf("unexpected snapshot skips: %+v", snap)
	}
}

func TestVolumeZeroBecomesMuted(t *testing.T) {
	st := openMemoryStore(t)
	c := NewController(st, nil, failingOpener(errors.New("x")))
	c.SetVolume(0)
	snap := c.Snapshot()
	if !snap.Muted {
		t.Fatal("expected muted after SetVolume(0)")
	}
	v, _ := st.GetSetting("player_muted")
	if v != "true" {
		t.Fatalf("expected persisted player_muted=true, got %q", v)
	}
	c.SetVolume(0.5)
	snap = c.Snapshot()
	if snap.Muted || snap.Volume != 0.5 {
		t.Fatalf("expected unmuted 0.5 volume, got %+v", snap)
	}
}

func TestCloseClearsState(t *testing.T) {
	st := openMemoryStore(t)
	c := NewController(st, nil, failingOpener(errors.New("x")))
	_ = c.Play(PlayRequest{SiteKey: "s1", VodID: "v1", URL: "https://cdn.example.com/a.mp4"})
	c.Close()
	snap := c.Snapshot()
	if snap.HasPlayer || snap.Source != "" || snap.Error != "" {
		t.Fatalf("expected cleared snapshot after Close, got %+v", snap)
	}
}
