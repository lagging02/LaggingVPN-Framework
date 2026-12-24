//go:build !windows

package main

import "os"

func writeStoreFile(path string, plainJSON []byte) error {
	return writeStoreAtomic(path, plainJSON)
}

func readStoreFile(path string) ([]byte, bool, error) {
	b, err := os.ReadFile(path)
	return b, false, err
}
