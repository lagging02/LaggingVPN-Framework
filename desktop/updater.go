package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	AppVersion                  = "0.3.3"
	frameworkUpdatesEnabled     = false
	defaultUpdateManifestURL    = "https://github.com/example-org/example-vpn-releases/releases/latest/download/latest.json"
	defaultUpdateRepoPathPrefix = "/example-org/example-vpn-releases/releases/"
	releaseSigningPubKeyB64     = "x0mWXUb3nXujivEEPE9y4AqkVN3SfUxGWFysr4jse4c="
	maxManifestBytes            = 64 * 1024
	maxInstallerBytes           = 150 * 1024 * 1024
)

var allowedReleaseCDNHosts = map[string]bool{
	"objects.githubusercontent.com":        true,
	"release-assets.githubusercontent.com": true,
}

// UpdateManifest is the JSON schema published in latest.json on GitHub Releases.
type UpdateManifest struct {
	Version     string `json:"version"`
	DownloadURL string `json:"downloadUrl"`
	SHA256      string `json:"sha256"`
	Signature   string `json:"sig"`
	Notes       string `json:"notes,omitempty"`
}

// UpdateCheckResult is returned to the Wails frontend.
type UpdateCheckResult struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	Available      bool   `json:"available"`
	DownloadURL    string `json:"downloadUrl,omitempty"`
	SHA256         string `json:"sha256,omitempty"`
	Notes          string `json:"notes,omitempty"`
	Error          string `json:"error,omitempty"`
}

func (a *App) GetAppVersion() string {
	return AppVersion
}

func validateUpdateOriginURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid update URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return fmt.Errorf("refusing non-HTTPS update URL")
	}
	if u.User != nil {
		return fmt.Errorf("refusing update URL with userinfo")
	}
	host := strings.ToLower(u.Hostname())
	if host != "github.com" {
		return fmt.Errorf("refusing untrusted update host: %s", host)
	}
	escPath := u.EscapedPath()
	if strings.Contains(u.Path, "..") || strings.Contains(escPath, "..") {
		return fmt.Errorf("refusing update URL with path traversal")
	}
	if !strings.HasPrefix(escPath, defaultUpdateRepoPathPrefix) {
		return fmt.Errorf("refusing update URL outside pinned repository")
	}
	return nil
}

func validateUpdateRedirectURL(raw string) error {
	if err := validateUpdateOriginURL(raw); err == nil {
		return nil
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid redirect URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return fmt.Errorf("refusing non-HTTPS redirect URL")
	}
	if u.User != nil {
		return fmt.Errorf("refusing redirect URL with userinfo")
	}
	host := strings.ToLower(u.Hostname())
	if !allowedReleaseCDNHosts[host] {
		return fmt.Errorf("refusing untrusted redirect host: %s", host)
	}
	return nil
}

func validateUpdateURL(raw string) error {
	return validateUpdateOriginURL(raw)
}

func newSecureUpdateHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return validateUpdateRedirectURL(req.URL.String())
		},
	}
}

func canonicalManifestPayload(version, downloadURL, sha256Hex string) []byte {
	v := strings.TrimPrefix(strings.TrimSpace(version), "v")
	u := strings.TrimSpace(downloadURL)
	h := strings.ToLower(strings.TrimSpace(sha256Hex))
	return []byte("laggingvpn-release-v1\n" + v + "\n" + u + "\n" + h)
}

func releaseSigningPublicKey() (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(releaseSigningPubKeyB64))
	if err != nil {
		return nil, fmt.Errorf("decode release signing key: %w", err)
	}
	if len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid release signing key length: %d", len(b))
	}
	return ed25519.PublicKey(b), nil
}

func verifyManifestSignature(m UpdateManifest, pub ed25519.PublicKey) error {
	if len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid Ed25519 public key")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(m.Signature))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("invalid or missing update manifest signature")
	}
	payload := canonicalManifestPayload(m.Version, m.DownloadURL, m.SHA256)
	if !ed25519.Verify(pub, payload, sig) {
		return fmt.Errorf("update manifest signature verification failed")
	}
	return nil
}

func parseSemver(v string) ([3]int, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(clean, "-+"); idx != -1 {
		clean = clean[:idx]
	}
	parts := strings.Split(clean, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return [3]int{}, fmt.Errorf("invalid semver %q", v)
	}
	var out [3]int
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return [3]int{}, fmt.Errorf("invalid semver component %q", parts[i])
		}
		out[i] = n
	}
	return out, nil
}

func isNewerVersion(current, latest string) bool {
	c, err1 := parseSemver(current)
	l, err2 := parseSemver(latest)
	if err1 != nil || err2 != nil {
		return false
	}
	for i := 0; i < 3; i++ {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func isValidSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// CheckForUpdates fetches latest.json over HTTPS, validates pinned repo + Ed25519 signature, and compares versions.
func (a *App) CheckForUpdates() UpdateCheckResult {
	a.mu.Lock()
	a.verifiedUpdate = nil
	a.mu.Unlock()

	res := UpdateCheckResult{CurrentVersion: AppVersion}
	if !frameworkUpdatesEnabled {
		res.Error = "Automatic updates are disabled in this framework edition."
		return res
	}
	manifestURL := defaultUpdateManifestURL
	if err := validateUpdateOriginURL(manifestURL); err != nil {
		res.Error = err.Error()
		return res
	}

	client := newSecureUpdateHTTPClient(10 * time.Second)
	req, err := http.NewRequest(http.MethodGet, manifestURL, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "LaggingVPN/"+AppVersion)

	resp, err := client.Do(req)
	if err != nil {
		res.Error = "Unable to reach update server"
		return res
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		res.LatestVersion = AppVersion
		return res
	}
	if resp.StatusCode != http.StatusOK {
		res.Error = fmt.Sprintf("Update server returned HTTP %d", resp.StatusCode)
		return res
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBytes))
	if err != nil {
		res.Error = "Failed to read update manifest"
		return res
	}

	var manifest UpdateManifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		res.Error = "Invalid update manifest format"
		return res
	}

	res.LatestVersion = strings.TrimPrefix(strings.TrimSpace(manifest.Version), "v")
	res.Notes = strings.TrimSpace(manifest.Notes)

	if isNewerVersion(AppVersion, res.LatestVersion) {
		if err := validateUpdateOriginURL(manifest.DownloadURL); err != nil {
			res.Error = err.Error()
			return res
		}
		sha := strings.ToLower(strings.TrimSpace(manifest.SHA256))
		if !isValidSHA256Hex(sha) {
			res.Error = "Update manifest missing valid SHA-256 checksum"
			return res
		}
		pubKey, err := releaseSigningPublicKey()
		if err != nil {
			res.Error = err.Error()
			return res
		}
		manifest.Version = res.LatestVersion
		manifest.DownloadURL = strings.TrimSpace(manifest.DownloadURL)
		manifest.SHA256 = sha
		if err := verifyManifestSignature(manifest, pubKey); err != nil {
			res.Error = "Update manifest signature verification failed"
			return res
		}

		verifiedCopy := manifest
		a.mu.Lock()
		a.verifiedUpdate = &verifiedCopy
		a.mu.Unlock()

		res.Available = true
		res.DownloadURL = manifest.DownloadURL
		res.SHA256 = sha
	}
	return res
}

func prepareUpdateStagingDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil || strings.TrimSpace(base) == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "LaggingVPN", "Updates")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasPrefix(e.Name(), "LaggingVPN-Update-") && strings.HasSuffix(e.Name(), ".exe") {
				_ = os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
	return dir, nil
}

// DownloadAndInstallUpdate downloads the installer from the backend-verified manifest,
// enforces strict SHA-256 + Ed25519 verification, disconnects the tunnel, launches the installer, and quits.
func (a *App) DownloadAndInstallUpdate(downloadURL, expectedSHA256 string) error {
	if !frameworkUpdatesEnabled {
		return fmt.Errorf("Automatic updates are disabled in this framework edition.")
	}
	if runtime.GOOS != "windows" {
		return fmt.Errorf("in-app NSIS auto-update is only supported on Windows")
	}

	a.mu.Lock()
	var verified *UpdateManifest
	if a.verifiedUpdate != nil {
		cp := *a.verifiedUpdate
		verified = &cp
	}
	a.mu.Unlock()

	if verified == nil {
		return fmt.Errorf("no verified update available — please check for updates first")
	}
	if strings.TrimSpace(downloadURL) != strings.TrimSpace(verified.DownloadURL) ||
		subtle.ConstantTimeCompare(
			[]byte(strings.ToLower(strings.TrimSpace(expectedSHA256))),
			[]byte(strings.ToLower(strings.TrimSpace(verified.SHA256))),
		) != 1 {
		return fmt.Errorf("update parameters do not match verified manifest")
	}

	if err := validateUpdateOriginURL(verified.DownloadURL); err != nil {
		return err
	}
	expected := strings.ToLower(strings.TrimSpace(verified.SHA256))
	if !isValidSHA256Hex(expected) {
		return fmt.Errorf("invalid SHA-256 checksum")
	}
	pubKey, err := releaseSigningPublicKey()
	if err != nil {
		return err
	}
	if err := verifyManifestSignature(*verified, pubKey); err != nil {
		return err
	}

	client := newSecureUpdateHTTPClient(5 * time.Minute)
	req, err := http.NewRequest(http.MethodGet, verified.DownloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "LaggingVPN/"+AppVersion)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download server returned HTTP %d", resp.StatusCode)
	}

	stagingDir, err := prepareUpdateStagingDir()
	if err != nil {
		return fmt.Errorf("prepare update staging directory: %w", err)
	}

	randBuf := make([]byte, 8)
	_, _ = rand.Read(randBuf)
	tmpPath := filepath.Join(stagingDir, fmt.Sprintf("LaggingVPN-Update-%s.exe", hex.EncodeToString(randBuf)))

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create staged installer: %w", err)
	}

	hasher := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(f, hasher), io.LimitReader(resp.Body, maxInstallerBytes+1))
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed while saving update installer")
	}
	if written > maxInstallerBytes {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("installer exceeds maximum allowed size")
	}

	actual := hex.EncodeToString(hasher.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) != 1 {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("SHA-256 verification failed — installer discarded")
	}

	// Disconnect active tunnel cleanly before launching NSIS upgrade
	_ = a.Disconnect()

	if err := launchVerifiedInstaller(tmpPath); err != nil {
		return err
	}

	go func() {
		time.Sleep(350 * time.Millisecond)
		stopSystemTray()
		if a.ctx != nil {
			wailsruntime.Quit(a.ctx)
		}
	}()
	return nil
}
