//go:build !windows

package main

import (
	"github.com/wailsapp/wails/v2/pkg/options"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func acquireSingleInstance() (func(), bool) {
	return func() {}, false
}

func singleInstanceLockOption(app *App) *options.SingleInstanceLock {
	return &options.SingleInstanceLock{
		UniqueId: "com.laggingvpn.desktop",
		OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
			if app != nil && app.ctx != nil {
				wailsruntime.WindowShow(app.ctx)
				wailsruntime.WindowUnminimise(app.ctx)
			}
		},
	}
}
