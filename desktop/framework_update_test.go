package main

import "testing"

func TestFrameworkDoesNotContactUpdateFeed(t *testing.T) {
	got := (&App{}).CheckForUpdates()
	if got.Available || got.Error != "Automatic updates are disabled in this framework edition." {
		t.Fatalf("unexpected framework update status: %+v", got)
	}
}

func TestFrameworkCannotInstallUpdates(t *testing.T) {
	if err := (&App{}).DownloadAndInstallUpdate("https://example.invalid/installer.exe", ""); err == nil || err.Error() != "Automatic updates are disabled in this framework edition." {
		t.Fatalf("unexpected framework installer status: %v", err)
	}
}
