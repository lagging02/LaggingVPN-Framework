package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	releaseLock, alreadyRunning := acquireSingleInstance()
	if alreadyRunning {
		os.Exit(0)
	}
	defer releaseLock()

	app := NewApp()

	err := wails.Run(&options.App{
		Title:         "LaggingVPN",
		Width:         780,
		Height:        580,
		MinWidth:      380,
		MinHeight:     540,
		DisableResize: false,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour:   &options.RGBA{R: 11, G: 15, B: 23, A: 1},
		HideWindowOnClose:  true,
		SingleInstanceLock: singleInstanceLockOption(app),
		OnStartup:          app.startup,
		OnShutdown:         app.shutdown,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
