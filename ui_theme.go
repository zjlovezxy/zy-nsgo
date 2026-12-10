package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// Appearance modes persisted in the store's "appearance" setting.
const (
	appearanceDark   = "dark"
	appearanceLight  = "light"
	appearanceSystem = "system"
)

// applyAppearance is called by AppState.setAppearance; actual theme tokens are
// applied per-frame in applyLobeTheme(c, snap.Appearance).
func applyAppearance(mode string) {
	_ = mode
}

// applyLobeTheme applies the Lobe MyGo theme to c according to appearance mode
// ("dark", "light", or "system") and returns the active theme Tokens.
func applyLobeTheme(c *ui.Context, mode string) *theme.Tokens {
	switch mode {
	case appearanceLight:
		t := theme.Light()
		c.SetTheme(t.Theme())
		return t
	case appearanceDark:
		t := theme.Dark()
		c.SetTheme(t.Theme())
		return t
	default:
		theme.Apply(c)
		return theme.TokensOf(c)
	}
}

// --- Async poster image cache ---

type posterState int

const (
	posterIdle posterState = iota
	posterLoading
	posterReady
	posterFailed
)

type posterEntry struct {
	state posterState
	src   ui.ImageSource
}

type posterImageCache struct {
	mu      sync.RWMutex
	entries map[string]*posterEntry
	sem     chan struct{}
	client  *http.Client
}

var globalPosterCache = &posterImageCache{
	entries: make(map[string]*posterEntry),
	sem:     make(chan struct{}, 8),
	client:  &http.Client{Timeout: 8 * time.Second},
}

func (pc *posterImageCache) get(rawURL string, onReady func()) (ui.ImageSource, posterState) {
	u := strings.TrimSpace(rawURL)
	if u == "" || (!strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://")) {
		return nil, posterFailed
	}

	pc.mu.RLock()
	ent, ok := pc.entries[u]
	if ok {
		st, src := ent.state, ent.src
		pc.mu.RUnlock()
		return src, st
	}
	pc.mu.RUnlock()

	pc.mu.Lock()
	if ent, ok := pc.entries[u]; ok {
		st, src := ent.state, ent.src
		pc.mu.Unlock()
		return src, st
	}
	// Cap cache size to avoid unbounded memory growth.
	if len(pc.entries) > 400 {
		pc.entries = make(map[string]*posterEntry)
	}
	ent = &posterEntry{state: posterLoading}
	pc.entries[u] = ent
	pc.mu.Unlock()

	go pc.fetch(u, ent, onReady)
	return nil, posterLoading
}

func (pc *posterImageCache) fetch(u string, ent *posterEntry, onReady func()) {
	pc.sem <- struct{}{}
	defer func() { <-pc.sem }()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		pc.finish(ent, nil, posterFailed, onReady)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := pc.client.Do(req)
	if err != nil {
		pc.finish(ent, nil, posterFailed, onReady)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		pc.finish(ent, nil, posterFailed, onReady)
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil || len(data) == 0 {
		pc.finish(ent, nil, posterFailed, onReady)
		return
	}
	src, err := ui.DecodeImage(data)
	if err != nil || src == nil {
		pc.finish(ent, nil, posterFailed, onReady)
		return
	}
	pc.finish(ent, src, posterReady, onReady)
}

func (pc *posterImageCache) finish(ent *posterEntry, src ui.ImageSource, st posterState, onReady func()) {
	pc.mu.Lock()
	ent.src = src
	ent.state = st
	pc.mu.Unlock()
	if onReady != nil {
		onReady()
	}
}

// --- Reusable Lobe-style business components ---

// pageHeader renders a consistent page header with title, optional subtitle,
// and right-aligned action controls.
func pageHeader(c *ui.Context, title, subtitle string, right func()) {
	ui.Row(c).Gap(12).AlignItems(ui.Center).FillWidth().Children(func() {
		ui.Column(c).Gap(2).Grow(1).Children(func() {
			display.Text(c, title, display.TextProps{Heading: 4, Strong: true})
			if subtitle != "" {
				display.Text(c, subtitle, display.TextProps{
					Type:     display.TextSecondary,
					FontSize: 12,
				})
			}
		})
		if right != nil {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(right)
		}
	})
	layout.Divider(c, layout.DividerProps{})
}

// vodPosterCard renders a clickable Lobe-styled video poster card with async
// image loading, skeleton shimmer, graceful fallback, and metadata tags.
func vodPosterCard(c *ui.Context, title, subtitle, remarks, picURL string, onReady func(), onClick func()) {
	tok := theme.TokensOf(c)
	src, st := globalPosterCache.get(picURL, onReady)

	card := layout.Block(c, layout.BlockProps{
		Variant:   layout.BlockOutlined,
		Clickable: true,
	}).FillWidth().Padding(0).Radius(tok.BorderRadiusLG).Children(func() {
		// Poster area
		ui.Box(c).FillWidth().Height(210).Background(tok.FillTertiary).Radius(tok.BorderRadiusLG).Children(func() {
			switch st {
			case posterReady:
				ui.Image(c, src).FillWidth().Height(210).Radius(tok.BorderRadiusLG)
			case posterLoading:
				display.Skeleton(c, display.SkeletonProps{
					Height:    210,
					Animation: display.SkeletonFade,
				}).FillWidth()
			default:
				ui.Column(c).FillWidth().Height(210).Justify(ui.Center).AlignItems(ui.Center).Gap(6).Children(func() {
					display.Icon(c, lucide.Film(), display.IconProps{
						Size: display.IconLarge,
					})
					display.Text(c, "暂无封面", display.TextProps{
						Type:     display.TextSecondary,
						FontSize: 11,
					})
				})
			}
		})

		// Metadata area
		ui.Column(c).Padding(10).Gap(6).FillWidth().Children(func() {
			display.Text(c, title, display.TextProps{
				Strong:   true,
				FontSize: 13,
				Rows:     1,
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).FillWidth().Children(func() {
				if remarks != "" {
					display.Tag(c, remarks, display.TagProps{
						Variant: display.TagFilled,
						Color:   display.TagInfo,
						Size:    theme.Small,
					})
				}
				if subtitle != "" {
					display.Text(c, subtitle, display.TextProps{
						Type:     display.TextSecondary,
						FontSize: 11,
						Rows:     1,
					}).Grow(1)
				}
			})
		})
	})

	if card.Clicked() && onClick != nil {
		onClick()
	}
}

// skeletonPosterGrid renders a responsive grid of skeleton cards while loading.
func skeletonPosterGrid(c *ui.Context, count int) {
	tok := theme.TokensOf(c)
	layout.Grid(c, layout.GridProps{
		MaxItemWidth: 170,
		MaxColumns:   6,
		Gap:          14,
	}).FillWidth().Children(func() {
		for i := 0; i < count; i++ {
			layout.Block(c, layout.BlockProps{
				Variant: layout.BlockOutlined,
			}).FillWidth().Padding(0).Radius(tok.BorderRadiusLG).Children(func() {
				display.Skeleton(c, display.SkeletonProps{
					Height:    210,
					Animation: display.SkeletonFade,
				}).FillWidth()
				ui.Column(c).Padding(10).Gap(6).FillWidth().Children(func() {
					display.Skeleton(c, display.SkeletonProps{
						Height:    14,
						Animation: display.SkeletonFade,
					}).FillWidth()
					display.Skeleton(c, display.SkeletonProps{
						Width:     80,
						Height:    12,
						Animation: display.SkeletonFade,
					})
				})
			})
		}
	})
}

// emptyState renders a centered Lobe Empty state with optional action button.
func emptyState(c *ui.Context, icon *ui.SVG, title, desc string, actionFn func()) {
	ui.Column(c).FillWidth().Padding(40).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		display.Empty(c, display.EmptyProps{
			Icon:        icon,
			Title:       title,
			Description: desc,
			Action:      actionFn,
		})
	})
}
