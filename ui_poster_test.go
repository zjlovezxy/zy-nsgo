package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func makeTestPNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 232, G: 111, B: 58, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func TestPosterCacheFetchScaleAndLRU(t *testing.T) {
	pngBytes := makeTestPNG(800, 1200)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBytes)
	}))
	defer srv.Close()

	posted := make(chan func(), 16)
	cache := NewPosterCache(func(fn func()) {
		posted <- fn
	}, 2)

	if sig := cache.Get("", 360); sig.Get() != nil {
		t.Fatalf("expected nil image for empty url")
	}
	if sig := cache.Get("ftp://invalid.example.com/a.png", 360); sig.Get() != nil {
		t.Fatalf("expected nil image for non-http url")
	}

	sig1 := cache.Get(srv.URL+"/p1.png", 360)
	select {
	case fn := <-posted:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for poster decode")
	}
	if sig1.Get() == nil {
		t.Fatal("expected decoded ImageSource in signal")
	}

	// Second call for same URL must hit LRU without fetching again.
	sig1Again := cache.Get(srv.URL+"/p1.png", 360)
	if sig1Again != sig1 {
		t.Fatal("expected cache hit to return identical signal")
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("expected 1 HTTP fetch, got %d", got)
	}

	// Fill past maxEntries=2 and verify eviction + bounded map size.
	_ = cache.Get(srv.URL+"/p2.png", 360)
	_ = cache.Get(srv.URL+"/p3.png", 360)
	for i := 0; i < 2; i++ {
		select {
		case fn := <-posted:
			fn()
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for extra poster decode")
		}
	}

	cache.mu.Lock()
	nEntries := len(cache.entries)
	nLRU := cache.lru.Len()
	cache.mu.Unlock()
	if nEntries != 2 || nLRU != 2 {
		t.Fatalf("expected LRU bounded to 2, got entries=%d lru=%d", nEntries, nLRU)
	}
}
