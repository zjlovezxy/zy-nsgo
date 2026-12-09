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

func openDataStore() (*store.Store, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	appDir := filepath.Join(cfgDir, "zy-mygo")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return nil, err
	}
	return store.Open(filepath.Join(appDir, "zy.db"))
}

func main() {
	st, err := openDataStore()
	if err != nil {
		log.Fatalf("open sqlite store: %v", err)
	}
	defer st.Close()

	px := proxy.NewServer(true)
	if err := px.Start(); err != nil {
		log.Printf("start local proxy failed (continuing without proxy): %v", err)
	} else {
		defer px.Close()
	}

	client := cms.NewClient()
	app := newAppState(client, st, px)

	mygo.App.WhenReady(func() {
		app.applyAppearance(app.appearance.Get())
		app.systemDark.Set(mygo.Theme.IsDark())
		mygo.Theme.OnUpdated(func() {
			app.post(func() {
				app.systemDark.Set(mygo.Theme.IsDark())
			})
		})

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:         "ZyMyGo - 影视聚合播放器",
			Width:         1320,
			Height:        840,
			MinWidth:      960,
			MinHeight:     620,
			TitleBarStyle: mygo.TitleBarHiddenInset,
			Content:       ui.View(func() { RootView(app) }),
		})
		app.mainWin = win
		win.OnClosed(func() {
			app.closePlayerWindow()
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
