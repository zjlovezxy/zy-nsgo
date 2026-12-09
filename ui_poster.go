package main

import (
	"container/list"
	"context"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp"
)

var emptyPosterSig = ui.NewSignalFunc[ui.ImageSource](nil, func(a, b ui.ImageSource) bool { return a == b })

type posterEntry struct {
	key string
	sig *ui.Signal[ui.ImageSource]
}

// PosterCache asynchronously downloads and downscales remote poster artwork with LRU eviction,
// bounded concurrency, and zero-overhead signal binding per card.
type PosterCache struct {
	mu         sync.Mutex
	maxEntries int
	lru        *list.List
	entries    map[string]*list.Element
	sem        chan struct{}
	client     *http.Client
	post       func(func())
}

// NewPosterCache creates a bounded LRU poster loader that posts decoded bitmaps via post.
func NewPosterCache(post func(func()), maxEntries int) *PosterCache {
	if maxEntries <= 0 {
		maxEntries = 180
	}
	if post == nil {
		post = func(fn func()) { fn() }
	}
	return &PosterCache{
		maxEntries: maxEntries,
		lru:        list.New(),
		entries:    make(map[string]*list.Element, maxEntries),
		sem:        make(chan struct{}, 6),
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        32,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     60 * time.Second,
			},
		},
		post: post,
	}
}

func normalizePosterURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return ""
	}
	if strings.HasPrefix(u, "//") {
		u = "https:" + u
	}
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return ""
	}
	return u
}

// Get returns a reactive ImageSource signal for rawURL scaled down to at most maxSide pixels.
func (c *PosterCache) Get(rawURL string, maxSide int) *ui.Signal[ui.ImageSource] {
	norm := normalizePosterURL(rawURL)
	if norm == "" || c == nil {
		return emptyPosterSig
	}
	if maxSide <= 0 {
		maxSide = 360
	}
	key := fmt.Sprintf("%d|%s", maxSide, norm)

	c.mu.Lock()
	if elem, ok := c.entries[key]; ok {
		c.lru.MoveToFront(elem)
		sig := elem.Value.(*posterEntry).sig
		c.mu.Unlock()
		return sig
	}

	sig := ui.NewSignalFunc[ui.ImageSource](nil, func(a, b ui.ImageSource) bool { return a == b })
	elem := c.lru.PushFront(&posterEntry{key: key, sig: sig})
	c.entries[key] = elem

	for c.lru.Len() > c.maxEntries {
		tail := c.lru.Back()
		if tail == nil {
			break
		}
		ev := c.lru.Remove(tail).(*posterEntry)
		delete(c.entries, ev.key)
	}
	c.mu.Unlock()

	go c.fetchAndDecode(norm, maxSide, sig)
	return sig
}

func (c *PosterCache) fetchAndDecode(imgURL string, maxSide int, sig *ui.Signal[ui.ImageSource]) {
	c.sem <- struct{}{}
	defer func() { <-c.sem }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imgURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "image/webp,image/jpeg,image/png,image/gif,*/*")
	if parsed, err := url.Parse(imgURL); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		req.Header.Set("Referer", parsed.Scheme+"://"+parsed.Host+"/")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil || len(data) == 0 {
		return
	}

	bmp, err := ui.DecodeBitmapScaled(data, maxSide)
	if err != nil || bmp == nil {
		return
	}

	c.post(func() {
		sig.Set(bmp)
	})
}

func posterBox(cache *PosterCache, picURL string, maxSide int, w, h s.Length, aspect float32, radius float32, remarks, topLeftTag string, hoverPlay bool) ui.Element {
	sizeAttr := s.Of(s.Width(w), s.Height(h))
	if aspect > 0 {
		sizeAttr = s.Of(s.Width(s.Fill), s.AspectRatio(aspect))
	}

	return ui.ZStack().Style(
		sizeAttr,
		s.Radius(radius),
		s.Overflow(s.Clip),
		ui.GradientFill(gradPosterFallback),
	).Children(func() {
		// Layer 1: Centered film icon fallback
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			svgIcon(icFilm, 28, colFaint)
		})

		// Layer 2: Async decoded poster image with fade transition
		if normalizePosterURL(picURL) != "" {
			ui.Image(cache.Get(picURL, maxSide)).
				Fit(ui.Cover).
				ContentTransition(ui.ContentTransition{}).
				Style(s.Width(s.Fill), s.Height(s.Fill))
		}

		// Layer 3: Dark bottom gradient vignette for legible tags
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), ui.GradientFill(gradPosterVignette))

		// Layer 4: Hover center play badge
		if hoverPlay {
			ui.Box().Style(
				s.Width(44),
				s.Height(44),
				s.Radius(999),
				s.Background(s.RGBA(232, 111, 58, 0.94)),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Shadow(shadowCard),
				s.Opacity(0),
				s.GroupHover(s.Opacity(1)),
			).Children(func() {
				svgIcon(icPlay, 18, colWhite)
			})
		}

		// Layer 5: Top-left tag
		if topLeftTag != "" {
			ui.Box().Style(s.Position(s.Absolute), s.Top(8), s.Left(8), s.MaxWidth(s.Percent(82))).Children(func() {
				lobeTag(topLeftTag, tagGlass)
			})
		}

		// Layer 6: Bottom-right remarks tag
		if remarks != "" {
			ui.Box().Style(s.Position(s.Absolute), s.Bottom(8), s.Right(8), s.MaxWidth(s.Percent(84))).Children(func() {
				lobeTag(remarks, tagGlass)
			})
		}
	})
}

func posterCard(cache *PosterCache, pic, title, remarks, meta, topLeftTag string, onClick func(), footerExtra func()) {
	ui.Column().Group().OnClick(onClick).Style(
		s.Width(s.Fill),
		s.Gap(8),
		s.Padding(6),
		s.Radius(12),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Radius(10),
			s.BorderWidth(1),
			s.BorderColor(colLine),
			s.Shadow(shadowCard),
			s.GroupHover(s.BorderColor(s.Palette.Accent), s.Shadow(shadowCardHover)),
		).Children(func() {
			posterBox(cache, pic, 360, s.Fill, 0, 2.0/3.0, 9, remarks, topLeftTag, true)
		})

		ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.Padding(0, 2)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(13.5),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.MaxLines(1),
				s.Ellipsis("…"),
			)
			if meta != "" {
				ui.Text(meta).Style(
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(1),
					s.Ellipsis("…"),
				)
			}
			if footerExtra != nil {
				ui.Box().Style(s.PaddingTop(4), s.Width(s.Fill)).Children(footerExtra)
			}
		})
	})
}

func posterSkeletonGrid(count int) {
	ui.Box().Style(
		s.Width(s.Fill),
		s.Columns(s.RepeatAutoFill(s.Fr(1).Min(164))),
		s.Gap(16),
	).Children(func() {
		for range count {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(6)).Children(func() {
				ui.Box().Style(
					s.Width(s.Fill),
					s.AspectRatio(2.0/3.0),
					s.Radius(10),
					s.Background(colInsetBg),
					s.BorderWidth(1),
					s.BorderColor(colLine),
				)
				ui.Box().Style(s.Width(s.Percent(82)), s.Height(13), s.Radius(4), s.Background(colInsetBg))
				ui.Box().Style(s.Width(s.Percent(54)), s.Height(10), s.Radius(4), s.Background(colInsetBg))
			})
		}
	})
}
