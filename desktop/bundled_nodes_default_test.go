//go:build !prodnodes

package main

import (
	"laggingvpn/core"
	"path/filepath"
	"testing"
)

func TestFrameworkStartsWithNoProfiles(t *testing.T) {
	p := bundledProfiles()
	if p == nil || len(p) != 0 {
		t.Fatal("framework must ship an empty profile list")
	}
	settings := core.DefaultSettings()
	settings.ActiveProfileID = ""
	app := &App{storePath: filepath.Join(t.TempDir(), "nodes.json"), data: StoreData{Profiles: p, Settings: settings}}
	app.loadStore()
	c := app.GetClientCatalog()
	if c.StoreWarning != "" || len(c.Locations) != 0 || c.Settings.ActiveProfileID != "" {
		t.Fatal("fresh framework seeded a profile")
	}
}
