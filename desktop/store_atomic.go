package main

import (
	"os"
	"path/filepath"
)

// Write a complete replacement in the same directory before replacing the store.
// A failed write or rename cannot truncate the existing profile store.
func writeStoreAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".nodes-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
