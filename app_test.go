package main

import (
	"sync"
	"sync/atomic"
	"testing"

	"zy-nsgo/internal/cms"
	"zy-nsgo/internal/store"
)

func newTestAppState(t *testing.T) *AppState {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return newAppState(cms.NewClient(), st, nil)
}

func TestDualWindowInvalidate(t *testing.T) {
	app := newTestAppState(t)

	var mainCalls, playerCalls atomic.Int32
	app.SetMainInvalidate(func() { mainCalls.Add(1) })
	app.SetPlayerInvalidate(func() { playerCalls.Add(1) })

	app.requestRedraw()
	if mainCalls.Load() != 1 || playerCalls.Load() != 1 {
		t.Fatalf("expected both windows invalidated once, got main=%d player=%d", mainCalls.Load(), playerCalls.Load())
	}

	// cleanupPlayerWindow should clear playerInvalidate but preserve mainInvalidate,
	// and trigger a redraw on main window.
	app.cleanupPlayerWindow(nil)
	if mainCalls.Load() < 2 {
		t.Fatalf("expected main window to be invalidated on cleanup, got main=%d", mainCalls.Load())
	}
	playerAfterCleanup := playerCalls.Load()

	app.requestRedraw()
	if playerCalls.Load() != playerAfterCleanup {
		t.Fatalf("expected playerInvalidate to be nil after cleanup, got calls %d -> %d", playerAfterCleanup, playerCalls.Load())
	}
}

func TestInvalidateConcurrent(t *testing.T) {
	app := newTestAppState(t)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if id%2 == 0 {
					app.SetMainInvalidate(func() {})
				} else {
					app.SetPlayerInvalidate(func() {})
				}
				app.requestRedraw()
			}
		}(i)
	}
	wg.Wait()
}

func TestRemoveFavorite(t *testing.T) {
	app := newTestAppState(t)

	if err := app.store.AddFavorite(store.FavoriteRecord{
		SiteKey: "site1",
		VodID:   "v1",
		VodName: "Movie 1",
	}); err != nil {
		t.Fatalf("add favorite: %v", err)
	}
	if err := app.store.AddFavorite(store.FavoriteRecord{
		SiteKey: "site1",
		VodID:   "v2",
		VodName: "Movie 2",
	}); err != nil {
		t.Fatalf("add favorite 2: %v", err)
	}
	app.reloadFavorites()

	app.mu.Lock()
	app.detailSite = cms.Site{Key: "site1"}
	app.detail = &cms.VodDetail{VodItem: cms.VodItem{ID: "v1", Name: "Movie 1"}}
	app.isFav = true
	app.mu.Unlock()

	var redraws atomic.Int32
	app.SetMainInvalidate(func() { redraws.Add(1) })

	app.removeFavorite("site1", "v1")

	snap := app.Snap()
	if len(snap.Favorites) != 1 || snap.Favorites[0].VodID != "v2" {
		t.Fatalf("unexpected favorites after remove: %+v", snap.Favorites)
	}
	if snap.IsFav {
		t.Fatalf("expected isFav to be false after removing current detail favorite")
	}
	if redraws.Load() == 0 {
		t.Fatalf("expected requestRedraw to be called")
	}
}

func TestDeleteAndClearHistory(t *testing.T) {
	app := newTestAppState(t)

	recs := []store.HistoryRecord{
		{SiteKey: "site1", VodID: "v1", VodName: "Show 1", PositionMS: 10000, DurationMS: 60000, UpdatedAt: 1000},
		{SiteKey: "site1", VodID: "v2", VodName: "Show 2", PositionMS: 20000, DurationMS: 60000, UpdatedAt: 2000},
		{SiteKey: "site2", VodID: "v3", VodName: "Show 3", PositionMS: 30000, DurationMS: 60000, UpdatedAt: 3000},
	}
	for _, r := range recs {
		if err := app.store.SaveProgress(r); err != nil {
			t.Fatalf("save progress: %v", err)
		}
	}
	app.reloadHistory()
	if got := len(app.Snap().History); got != 3 {
		t.Fatalf("expected 3 history records, got %d", got)
	}

	var redraws atomic.Int32
	app.SetMainInvalidate(func() { redraws.Add(1) })

	app.deleteHistory("site1", "v2")
	snap := app.Snap()
	if len(snap.History) != 2 {
		t.Fatalf("expected 2 history records after delete, got %d", len(snap.History))
	}
	for _, h := range snap.History {
		if h.SiteKey == "site1" && h.VodID == "v2" {
			t.Fatalf("deleted record still present in history")
		}
	}
	if redraws.Load() == 0 {
		t.Fatalf("expected requestRedraw on deleteHistory")
	}

	redraws.Store(0)
	app.clearHistory()
	if got := len(app.Snap().History); got != 0 {
		t.Fatalf("expected 0 history records after clearHistory, got %d", got)
	}
	if redraws.Load() == 0 {
		t.Fatalf("expected requestRedraw on clearHistory")
	}
}
