package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"zy-nsgo/internal/cms"
	"zy-nsgo/internal/proxy"
	"zy-nsgo/internal/store"
)

func main() {
	px := proxy.NewServer(true)
	if err := px.Start(); err != nil {
		log.Fatalf("start local proxy: %v", err)
	}
	defer px.Close()

	st, err := openAppStore()
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	client := cms.NewClient()
	app := newAppState(client, st, px)

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "zy-mygo",
			Width:     1280,
			Height:    820,
			MinWidth:  920,
			MinHeight: 620,
			Content: ui.View(func(c *ui.Context) {
				// Every frame, hand the app a redraw trigger that worker
				// goroutines may call from anywhere (c.Services().Invalidate
				// is goroutine-safe).
				app.SetMainInvalidate(c.Services().Invalidate)
				RootView(c, app)
			}),
		})
		app.SetMainWindow(win)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func openAppStore() (*store.Store, error) {
	dbPath := resolveDBPath()
	st, err := store.Open(dbPath)
	if err != nil && dbPath != ":memory:" {
		return store.Open(":memory:")
	}
	return st, err
}

func resolveDBPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "zy-nsgo.db"
	}
	appDir := filepath.Join(dir, "zy-nsgo")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "zy-nsgo.db"
	}
	return filepath.Join(appDir, "data.db")
}
