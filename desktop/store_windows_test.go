//go:build windows

package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreDPAPIV2RoundtripAndMigration(t *testing.T) {
	dir := t.TempDir()
	sample := []byte(`{"profiles":[{"id":"loc-1","serverAddress":"1.2.3.4"}]}`)

	// 1. V2 write + read roundtrip
	v2Path := filepath.Join(dir, "nodes-v2.json")
	if err := writeStoreFile(v2Path, sample); err != nil {
		t.Fatalf("writeStoreFile V2 failed: %v", err)
	}
	rawV2, err := os.ReadFile(v2Path)
	if err != nil {
		t.Fatalf("ReadFile V2 failed: %v", err)
	}
	if !bytes.HasPrefix(rawV2, dpapiMagicV2) {
		t.Fatalf("expected V2 magic header")
	}

	gotV2, migratedV2, err := readStoreFile(v2Path)
	if err != nil {
		t.Fatalf("readStoreFile V2 failed: %v", err)
	}
	if migratedV2 {
		t.Errorf("expected migrated=false for V2 store")
	}
	if !bytes.Equal(gotV2, sample) {
		t.Errorf("V2 plaintext mismatch: got %q, want %q", gotV2, sample)
	}

	// 2. V2 ciphertext cannot be decrypted without V2 entropy
	cipherV2, err := base64.StdEncoding.DecodeString(string(bytes.TrimSpace(rawV2[len(dpapiMagicV2):])))
	if err != nil {
		t.Fatalf("decode V2 base64 failed: %v", err)
	}
	if _, err := dpapiUnprotect(cipherV2, nil); err == nil {
		t.Errorf("expected error when decrypting V2 ciphertext without optional entropy")
	}

	// 3. V1 store reads and requests migration to V2
	v1Path := filepath.Join(dir, "nodes-v1.json")
	encV1, err := dpapiProtect(sample, nil)
	if err != nil {
		t.Fatalf("dpapiProtect V1 failed: %v", err)
	}
	v1Payload := append([]byte{}, dpapiMagicV1...)
	v1Payload = append(v1Payload, []byte(base64.StdEncoding.EncodeToString(encV1))...)
	if err := os.WriteFile(v1Path, v1Payload, 0o600); err != nil {
		t.Fatalf("WriteFile V1 failed: %v", err)
	}
	gotV1, migratedV1, err := readStoreFile(v1Path)
	if err != nil {
		t.Fatalf("readStoreFile V1 failed: %v", err)
	}
	if !migratedV1 {
		t.Errorf("expected migrated=true for V1 store")
	}
	if !bytes.Equal(gotV1, sample) {
		t.Errorf("V1 plaintext mismatch: got %q, want %q", gotV1, sample)
	}

	// 4. Legacy plaintext JSON reads and requests migration to V2
	plainPath := filepath.Join(dir, "nodes-plain.json")
	if err := os.WriteFile(plainPath, sample, 0o600); err != nil {
		t.Fatalf("WriteFile plain failed: %v", err)
	}
	gotPlain, migratedPlain, err := readStoreFile(plainPath)
	if err != nil {
		t.Fatalf("readStoreFile plain failed: %v", err)
	}
	if !migratedPlain {
		t.Errorf("expected migrated=true for plaintext store")
	}
	if !bytes.Equal(gotPlain, sample) {
		t.Errorf("plain mismatch: got %q, want %q", gotPlain, sample)
	}
}
