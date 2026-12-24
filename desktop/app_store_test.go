package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"laggingvpn/core"
)

func TestProfileLoadFailureDoesNotOverwriteExistingStore(t *testing.T) {
	for _, raw := range [][]byte{[]byte("LVPN-DPAPI-V2\nnot-base64!"), []byte(`{"settings":{}}`)} {
		path := filepath.Join(t.TempDir(), "nodes.json")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		app := &App{storePath: path, data: StoreData{Profiles: core.DefaultProfiles(), Settings: core.DefaultSettings()}}
		app.loadStore()
		if app.storeReadErr == nil {
			t.Fatal("expected failed read guard")
		}
		if app.GetClientCatalog().StoreWarning == "" {
			t.Fatal("expected visible warning")
		}
		if err := app.SaveSettings(core.DefaultSettings()); err == nil {
			t.Fatal("expected settings write blocked")
		}
		if err := app.saveStore(); err == nil {
			t.Fatal("expected store write blocked")
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(raw, got) {
			t.Fatal("existing corrupt store was overwritten")
		}
	}
}

func TestProfileMigrationPreservesImportedProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nodes.json")
	source := StoreData{Profiles: []core.ServerProfile{{ID: "private-test", Name: "Test profile", ServerAddress: "192.0.2.1"}}, Settings: core.DefaultSettings()}
	source.Settings.ActiveProfileID = "private-test"
	b, err := json.Marshal(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	app := &App{storePath: path, data: StoreData{Profiles: core.DefaultProfiles(), Settings: core.DefaultSettings()}}
	app.loadStore()
	if app.storeReadErr != nil {
		t.Fatal(app.storeReadErr)
	}
	if len(app.data.Profiles) != 1 || app.data.Profiles[0].ID != "private-test" || app.data.Settings.ActiveProfileID != "private-test" {
		t.Fatal("loss of existing profile or selection")
	}
	got, _, err := readStoreFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var persisted StoreData
	if err := json.Unmarshal(got, &persisted); err != nil {
		t.Fatal(err)
	}
	if len(persisted.Profiles) != 1 || persisted.Profiles[0].ServerAddress != "192.0.2.1" {
		t.Fatal("incorrect persisted profile")
	}
}

func TestNewStoreOnlyWhenMissingAndEmptyStorePreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nodes.json")
	app := &App{storePath: path, data: StoreData{Profiles: core.DefaultProfiles(), Settings: core.DefaultSettings()}}
	app.loadStore()
	if app.storeReadErr != nil {
		t.Fatal(app.storeReadErr)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	empty := StoreData{Profiles: []core.ServerProfile{}, Settings: core.DefaultSettings()}
	b, _ := json.Marshal(empty)
	if err := writeStoreFile(path, b); err != nil {
		t.Fatal(err)
	}
	app = &App{storePath: path, data: StoreData{Profiles: core.DefaultProfiles(), Settings: core.DefaultSettings()}}
	app.loadStore()
	if app.storeReadErr != nil || len(app.data.Profiles) != 0 {
		t.Fatal("valid empty store was not preserved")
	}
}

func TestPrivatePlaceholderMergeDoesNotDropUnrelatedProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nodes.json")
	src := StoreData{Profiles: []core.ServerProfile{{ID: "placeholder"}, {ID: "other-custom"}}, Settings: core.DefaultSettings()}
	b, _ := json.Marshal(src)
	if err := writeStoreFile(path, b); err != nil {
		t.Fatal(err)
	}
	bundles := []core.ServerProfile{{ID: "new-bundle", ServerAddress: "192.0.2.2"}}
	app := &App{storePath: path, data: StoreData{Profiles: bundles, Settings: core.DefaultSettings()}}
	app.loadStore()
	if app.storeReadErr != nil || len(app.data.Profiles) != 3 || app.data.Settings.ActiveProfileID != "new-bundle" {
		t.Fatal("merge lost old records or failed to select configured node")
	}
}

func TestStoreAtomicFailedReplacementDoesNotDeleteTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nodes.json")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := writeStoreAtomic(target, []byte("test")); err == nil {
		t.Fatal("expected replacement failure")
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		t.Fatal("target altered")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatal("temporary file not cleaned")
	}
}
