package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"laggingvpn/core"
)

// PublicLocation is the sanitized location DTO exposed to the frontend.
// It intentionally omits serverAddress, serverPort, protocol, and keys.
type PublicLocation struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Region      string `json:"region"`
	CountryCode string `json:"countryCode"`
	Configured  bool   `json:"configured"`
}

// PublicMode is the sanitized mode DTO exposed to the frontend.
type PublicMode struct {
	ID    core.TunnelMode `json:"id"`
	Label string          `json:"label"`
}

// ClientCatalog contains only non-sensitive metadata for rendering the client UI.
type ClientCatalog struct {
	Locations    []PublicLocation `json:"locations"`
	Modes        []PublicMode     `json:"modes"`
	Settings     core.AppSettings `json:"settings"`
	StoreWarning string           `json:"storeWarning,omitempty"`
}

type StoreData struct {
	Profiles []core.ServerProfile `json:"profiles"`
	Settings core.AppSettings     `json:"settings"`
}

type App struct {
	ctx            context.Context
	mu             sync.Mutex
	storePath      string
	data           StoreData
	verifiedUpdate *UpdateManifest
	storeReadErr   error
}

func NewApp() *App {
	cfgDir, _ := os.UserConfigDir()
	if cfgDir == "" {
		cfgDir = "."
	}
	storeDir := filepath.Join(cfgDir, "LaggingVPN")
	_ = os.MkdirAll(storeDir, 0o700)

	initialProfiles := bundledProfiles()
	initialSettings := core.DefaultSettings()
	initialSettings.ActiveProfileID = ""
	if len(initialProfiles) > 0 {
		initialSettings.ActiveProfileID = initialProfiles[0].ID
	}

	app := &App{
		storePath: filepath.Join(storeDir, "nodes.json"),
		data: StoreData{
			Profiles: initialProfiles,
			Settings: initialSettings,
		},
	}
	app.loadStore()
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	startSystemTray(a)
}

func (a *App) shutdown(ctx context.Context) {
	stopSystemTray()
}

// QuitAll disconnects the tunnel, terminates the background daemon, and exits the app.
func (a *App) QuitAll() {
	_ = a.sendIPC(core.IPCRequest{Action: "shutdown"})
	stopSystemTray()
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
}

func hasConfiguredProfile(profiles []core.ServerProfile) bool {
	for _, p := range profiles {
		if p.ServerAddress != "" && !strings.HasPrefix(p.ServerAddress, "YOUR_") {
			return true
		}
	}
	return false
}

func (a *App) loadStore() {
	b, migrated, err := readStoreFile(a.storePath)
	if errors.Is(err, os.ErrNotExist) {
		// Only a genuinely new installation may create a new store.
		if err := a.saveStore(); err != nil {
			a.storeReadErr = fmt.Errorf("Could not create the profile store; check local storage and restart.")
		}
		return
	}
	if err != nil {
		a.blockStoreWrites()
		return
	}
	var loaded StoreData
	if json.Unmarshal(b, &loaded) != nil || loaded.Profiles == nil {
		a.blockStoreWrites()
		return
	}
	// A valid saved store, including explicit empty lists, is authoritative.
	// A private build may refresh only matching legacy placeholder IDs; never
	// replace an imported profile or silently install nodes from a public build.
	if len(loaded.Profiles) > 0 && !hasConfiguredProfile(loaded.Profiles) && hasConfiguredProfile(a.data.Profiles) {
		firstConfigured := ""
		activeConfigured := false
		for _, bundled := range a.data.Profiles {
			if !hasConfiguredProfile([]core.ServerProfile{bundled}) {
				continue
			}
			if firstConfigured == "" {
				firstConfigured = bundled.ID
			}
			if loaded.Settings.ActiveProfileID == bundled.ID {
				activeConfigured = true
			}
			found := false
			for i := range loaded.Profiles {
				if loaded.Profiles[i].ID == bundled.ID {
					loaded.Profiles[i] = bundled
					found = true
					break
				}
			}
			if !found {
				loaded.Profiles = append(loaded.Profiles, bundled)
			}
			migrated = true
		}
		if !activeConfigured && firstConfigured != "" {
			loaded.Settings.ActiveProfileID = firstConfigured
		}
	}
	a.data = loaded
	if migrated {
		if err := a.saveStore(); err != nil {
			a.storeReadErr = fmt.Errorf("Profile migration could not be saved; original store preserved. Restart after checking storage.")
		}
	}
}

func (a *App) blockStoreWrites() {
	a.storeReadErr = fmt.Errorf("Saved profiles could not be read. Existing data was preserved; restore the store or restart with the original Windows account.")
	a.data.Profiles = nil
	a.data.Settings.ActiveProfileID = ""
}

func (a *App) saveStore() error {
	if a.storeReadErr != nil {
		return a.storeReadErr
	}
	b, err := json.MarshalIndent(a.data, "", "  ")
	if err != nil {
		return err
	}
	return writeStoreFile(a.storePath, b)
}

func sanitizeLocations(profiles []core.ServerProfile) []PublicLocation {
	out := make([]PublicLocation, 0, len(profiles))
	for _, p := range profiles {
		configured := p.ServerAddress != "" && !strings.HasPrefix(p.ServerAddress, "YOUR_")
		out = append(out, PublicLocation{
			ID:          p.ID,
			Name:        p.Name,
			Region:      p.Region,
			CountryCode: p.CountryCode,
			Configured:  configured,
		})
	}
	return out
}

func availableModes() []PublicMode {
	modes := []core.TunnelMode{
		core.ModeRobloxSplit,
		core.ModeMSRewardStrict,
		core.ModeFullTunnel,
	}
	out := make([]PublicMode, 0, len(modes))
	for _, m := range modes {
		rs := core.GetRuleSet(m)
		out = append(out, PublicMode{ID: m, Label: rs.Label})
	}
	return out
}

// GetClientCatalog returns sanitized locations, mode labels, and client settings.
func (a *App) GetClientCatalog() ClientCatalog {
	a.mu.Lock()
	defer a.mu.Unlock()
	warning := ""
	if a.storeReadErr != nil {
		warning = a.storeReadErr.Error()
	}
	return ClientCatalog{
		Locations:    sanitizeLocations(a.data.Profiles),
		Modes:        availableModes(),
		Settings:     a.data.Settings,
		StoreWarning: warning,
	}
}

func (a *App) SaveSettings(settings core.AppSettings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.storeReadErr != nil {
		return a.storeReadErr
	}
	old := a.data.Settings
	a.data.Settings = settings
	if err := a.saveStore(); err != nil {
		a.data.Settings = old
		return err
	}
	return nil
}

// ImportTunnelConf parses a tunnel .conf in the backend and saves it to nodes.json
// without returning private keys or endpoint IPs back to the frontend.
func (a *App) ImportTunnelConf(displayName, countryCode, rawConf string) ([]PublicLocation, error) {
	if len(rawConf) > 32*1024 {
		return nil, fmt.Errorf("configuration payload exceeds 32KB limit")
	}
	fields := map[string]string{}
	for _, line := range strings.Split(rawConf, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "[") {
			continue
		}
		if k, v, ok := strings.Cut(trimmed, "="); ok {
			fields[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}

	endpoint := fields["endpoint"]
	host, portStr, err := net.SplitHostPort(endpoint)
	if err != nil || host == "" {
		return nil, fmt.Errorf("invalid WireGuard Endpoint")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		port = 51820
	}
	if fields["privatekey"] == "" || fields["publickey"] == "" {
		return nil, fmt.Errorf("missing PrivateKey or PublicKey")
	}

	if displayName == "" {
		displayName = "Custom Edge"
	}
	if countryCode == "" {
		countryCode = "SG"
	}
	localAddr := strings.Split(fields["address"], ",")[0]
	if localAddr == "" {
		localAddr = "10.8.0.2/32"
	}

	randBytes := make([]byte, 4)
	_, _ = rand.Read(randBytes)
	profile := core.ServerProfile{
		ID:            "loc-" + hex.EncodeToString(randBytes),
		Name:          displayName,
		Region:        "Custom Node",
		CountryCode:   strings.ToUpper(countryCode),
		Protocol:      core.ProtoWireGuard,
		ServerAddress: host,
		ServerPort:    port,
		Purpose:       "general",
		PrivateKey:    fields["privatekey"],
		PeerPublicKey: fields["publickey"],
		PreSharedKey:  fields["presharedkey"],
		LocalAddress:  strings.TrimSpace(localAddr),
		MTU:           1280,
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	if a.storeReadErr != nil {
		return nil, a.storeReadErr
	}
	old := a.data
	a.data.Profiles = append(a.data.Profiles, profile)
	a.data.Settings.ActiveProfileID = profile.ID
	if err := a.saveStore(); err != nil {
		a.data = old
		return nil, err
	}
	return sanitizeLocations(a.data.Profiles), nil
}

func (a *App) GetDaemonStatus() core.IPCResponse {
	return a.sendIPC(core.IPCRequest{Action: "status"})
}

func (a *App) GetDaemonLogs() core.IPCResponse {
	return a.sendIPC(core.IPCRequest{Action: "logs"})
}

func (a *App) Connect(locationID string, mode core.TunnelMode) core.IPCResponse {
	if err := ensureDaemonRunning(); err != nil {
		return core.IPCResponse{OK: false, Message: err.Error()}
	}

	a.mu.Lock()
	if a.storeReadErr != nil {
		err := a.storeReadErr
		a.mu.Unlock()
		return core.IPCResponse{OK: false, Message: err.Error()}
	}
	var chosen *core.ServerProfile
	for _, p := range a.data.Profiles {
		if p.ID == locationID {
			cp := p
			chosen = &cp
			break
		}
	}
	if chosen == nil {
		a.mu.Unlock()
		return core.IPCResponse{OK: false, Message: "Location not found"}
	}
	old := a.data.Settings
	a.data.Settings.ActiveProfileID = locationID
	a.data.Settings.ActiveMode = mode
	if err := a.saveStore(); err != nil {
		a.data.Settings = old
		a.mu.Unlock()
		return core.IPCResponse{OK: false, Message: "Could not save profile selection."}
	}
	settings := a.data.Settings
	a.mu.Unlock()

	return a.sendIPC(core.IPCRequest{
		Action:   "connect",
		Profile:  chosen,
		Settings: &settings,
	})
}

func (a *App) Disconnect() core.IPCResponse {
	return a.sendIPC(core.IPCRequest{Action: "disconnect"})
}

func (a *App) sendIPC(req core.IPCRequest) core.IPCResponse {
	conn, err := dialDaemonIPC()
	if err != nil {
		return core.IPCResponse{
			OK:      false,
			Message: "Background tunnel service offline (" + err.Error() + ")",
		}
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	b, _ := json.Marshal(req)
	if _, err := conn.Write(append(b, '\n')); err != nil {
		return core.IPCResponse{OK: false, Message: err.Error()}
	}
	respBytes, err := bufio.NewReader(io.LimitReader(conn, 256*1024)).ReadBytes('\n')
	if err != nil {
		return core.IPCResponse{OK: false, Message: err.Error()}
	}
	var resp core.IPCResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return core.IPCResponse{OK: false, Message: err.Error()}
	}
	return resp
}
