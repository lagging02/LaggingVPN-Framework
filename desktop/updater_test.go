package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		cur, lat string
		want     bool
	}{
		{"0.3.0", "0.3.1", true},
		{"0.3.1", "v0.4.0", true},
		{"0.3.1", "0.3.1", false},
		{"0.3.2", "0.3.1", false},
		{"0.3.1", "1.0.0", true},
		{"0.3.1", "invalid", false},
	}
	for _, tc := range cases {
		if got := isNewerVersion(tc.cur, tc.lat); got != tc.want {
			t.Errorf("isNewerVersion(%q, %q) = %v, want %v", tc.cur, tc.lat, got, tc.want)
		}
	}
}

func TestValidateUpdateOriginURL(t *testing.T) {
	valid := []string{
		"https://github.com/example-org/example-vpn-releases/releases/latest/download/latest.json",
		"https://github.com/example-org/example-vpn-releases/releases/download/v0.3.2/LaggingVPN-Setup-0.3.2.exe",
	}
	for _, u := range valid {
		if err := validateUpdateOriginURL(u); err != nil {
			t.Errorf("expected valid pinned URL %q, got error: %v", u, err)
		}
	}

	invalid := []string{
		"http://github.com/example-org/example-vpn-releases/releases/latest/download/latest.json",
		"https://github.com/attacker/malware/releases/download/v1.0.0/evil.exe",
		"https://raw.githubusercontent.com/example-org/example-vpn-releases/main/evil.exe",
		"https://github.com/example-org/example-vpn-releases/releases/../../attacker/evil.exe",
		"https://objects.githubusercontent.com/github-production-release-asset/foo.exe",
		"https://user:pass@github.com/example-org/example-vpn-releases/releases/latest/download/latest.json",
		"https://evil.example.com/setup.exe",
		"file:///C:/Windows/System32/cmd.exe",
	}
	for _, u := range invalid {
		if err := validateUpdateOriginURL(u); err == nil {
			t.Errorf("expected error for untrusted origin URL %q", u)
		}
	}
}

func TestValidateUpdateRedirectURL(t *testing.T) {
	valid := []string{
		"https://github.com/example-org/example-vpn-releases/releases/download/v0.3.2/LaggingVPN-Setup-0.3.2.exe",
		"https://objects.githubusercontent.com/github-production-release-asset/foo.exe",
		"https://release-assets.githubusercontent.com/foo.exe",
	}
	for _, u := range valid {
		if err := validateUpdateRedirectURL(u); err != nil {
			t.Errorf("expected valid redirect URL %q, got error: %v", u, err)
		}
	}

	invalid := []string{
		"https://raw.githubusercontent.com/example-org/example-vpn-releases/main/foo.exe",
		"https://evil.example.com/setup.exe",
		"http://objects.githubusercontent.com/foo.exe",
	}
	for _, u := range invalid {
		if err := validateUpdateRedirectURL(u); err == nil {
			t.Errorf("expected error for untrusted redirect URL %q", u)
		}
	}
}

func TestVerifyManifestSignature(t *testing.T) {
	embeddedPub, err := releaseSigningPublicKey()
	if err != nil || len(embeddedPub) != ed25519.PublicKeySize {
		t.Fatalf("embedded releaseSigningPublicKey invalid: %v", err)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}

	m := UpdateManifest{
		Version:     "0.3.3",
		DownloadURL: "https://github.com/example-org/example-vpn-releases/releases/download/v0.3.3/LaggingVPN-Setup-0.3.3.exe",
		SHA256:      strings.Repeat("a", 64),
	}
	sig := ed25519.Sign(priv, canonicalManifestPayload(m.Version, m.DownloadURL, m.SHA256))
	m.Signature = base64.StdEncoding.EncodeToString(sig)

	if err := verifyManifestSignature(m, pub); err != nil {
		t.Fatalf("expected valid signature, got error: %v", err)
	}

	tamperedSHA := m
	tamperedSHA.SHA256 = strings.Repeat("b", 64)
	if err := verifyManifestSignature(tamperedSHA, pub); err == nil {
		t.Errorf("expected failure for tampered SHA256")
	}

	tamperedVersion := m
	tamperedVersion.Version = "9.9.9"
	if err := verifyManifestSignature(tamperedVersion, pub); err == nil {
		t.Errorf("expected failure for tampered version")
	}

	tamperedURL := m
	tamperedURL.DownloadURL = "https://github.com/attacker/evil/releases/download/v1/x.exe"
	if err := verifyManifestSignature(tamperedURL, pub); err == nil {
		t.Errorf("expected failure for tampered downloadUrl")
	}

	missingSig := m
	missingSig.Signature = ""
	if err := verifyManifestSignature(missingSig, pub); err == nil {
		t.Errorf("expected failure for missing signature")
	}
}

func TestDownloadAndInstallRequiresVerifiedManifest(t *testing.T) {
	app := &App{}
	validURL := "https://github.com/example-org/example-vpn-releases/releases/download/v0.3.3/LaggingVPN-Setup-0.3.3.exe"
	validSHA := strings.Repeat("a", 64)

	if err := app.DownloadAndInstallUpdate(validURL, validSHA); err == nil {
		t.Fatalf("expected error when verifiedUpdate is nil")
	}

	app.verifiedUpdate = &UpdateManifest{
		Version:     "0.3.3",
		DownloadURL: validURL,
		SHA256:      validSHA,
		Signature:   "invalid",
	}

	if err := app.DownloadAndInstallUpdate(validURL+"?x=1", validSHA); err == nil {
		t.Fatalf("expected error for mismatched downloadURL")
	}
	if err := app.DownloadAndInstallUpdate(validURL, strings.Repeat("b", 64)); err == nil {
		t.Fatalf("expected error for mismatched SHA256")
	}
	if err := app.DownloadAndInstallUpdate(validURL, validSHA); err == nil {
		t.Fatalf("expected error for invalid signature on verifiedUpdate")
	}
}
