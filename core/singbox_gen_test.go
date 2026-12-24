package core

import (
	"encoding/json"
	"testing"
)

func TestBuildSingBoxConfigModes(t *testing.T) {
	settings := DefaultSettings()
	profile := ServerProfile{
		ID:            "oracle-sg",
		Name:          "Oracle SG",
		Protocol:      ProtoWireGuard,
		ServerAddress: "1.2.3.4",
		ServerPort:    41820,
		PrivateKey:    "priv",
		PeerPublicKey: "pub",
	}

	// Roblox split-tunnel should produce direct final and proxy rule for roblox.com
	settings.ActiveMode = ModeRobloxSplit
	raw, err := BuildSingBoxConfig(profile, settings, false)
	if err != nil {
		t.Fatalf("Roblox split failed: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}
	route := parsed["route"].(map[string]any)
	if route["final"] != "direct" {
		t.Fatalf("Expected final=direct for roblox-split, got %v", route["final"])
	}

	// MS Rewards strict on Linux should set final=proxy and include Waydroid CIDR
	settings.ActiveMode = ModeMSRewardStrict
	rawLinux, err := BuildSingBoxConfig(profile, settings, true)
	if err != nil {
		t.Fatalf("MSReward Linux failed: %v", err)
	}
	var parsedLinux map[string]any
	if err := json.Unmarshal(rawLinux, &parsedLinux); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}
	routeLinux := parsedLinux["route"].(map[string]any)
	if routeLinux["final"] != "proxy" {
		t.Fatalf("Expected final=proxy for msreward-strict, got %v", routeLinux["final"])
	}
}

func TestValidateProfileAndSettingsRejectsBadInputs(t *testing.T) {
	base := ServerProfile{
		ID:            "test-1",
		Name:          "Test",
		Protocol:      ProtoWireGuard,
		ServerAddress: "1.2.3.4",
		ServerPort:    41820,
		PrivateKey:    "priv",
		PeerPublicKey: "pub",
		LocalAddress:  "10.8.0.2/32",
	}
	settings := DefaultSettings()

	if _, err := BuildSingBoxConfig(base, settings, false); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}

	badPort := base
	badPort.ServerPort = 0
	if _, err := BuildSingBoxConfig(badPort, settings, false); err == nil {
		t.Errorf("expected error for port 0")
	}
	badPort.ServerPort = 70000
	if _, err := BuildSingBoxConfig(badPort, settings, false); err == nil {
		t.Errorf("expected error for port 70000")
	}

	loopback := base
	loopback.ServerAddress = "127.0.0.1"
	if _, err := BuildSingBoxConfig(loopback, settings, false); err == nil {
		t.Errorf("expected error for loopback server")
	}

	emptyAddr := base
	emptyAddr.ServerAddress = ""
	if _, err := BuildSingBoxConfig(emptyAddr, settings, false); err == nil {
		t.Errorf("expected error for empty server")
	}

	badProto := base
	badProto.Protocol = "socks"
	if _, err := BuildSingBoxConfig(badProto, settings, false); err == nil {
		t.Errorf("expected error for unsupported protocol")
	}

	badDNS := settings
	badDNS.DNSServer = "http://evil.local/dns-query"
	if _, err := BuildSingBoxConfig(base, badDNS, false); err == nil {
		t.Errorf("expected error for non-HTTPS DNS URL")
	}
	badDNS.DNSServer = "not a valid dns"
	if _, err := BuildSingBoxConfig(base, badDNS, false); err == nil {
		t.Errorf("expected error for malformed DNS string")
	}
}

func TestBuildSingBoxConfigBlocksBitTorrent(t *testing.T) {
	profile := ServerProfile{
		ID:            "test-vless",
		Name:          "Test Edge",
		Protocol:      ProtoVLESSReality,
		ServerAddress: "1.2.3.4",
		ServerPort:    443,
		UUID:          "11111111-1111-1111-1111-111111111111",
		SNI:           "www.microsoft.com",
		RealityPub:    "public-key",
		ShortID:       "01234567",
	}

	modes := []TunnelMode{ModeFullTunnel, ModeRobloxSplit, ModeMSRewardStrict}
	for _, isLinux := range []bool{false, true} {
		for _, mode := range modes {
			settings := DefaultSettings()
			settings.ActiveMode = mode
			raw, err := BuildSingBoxConfig(profile, settings, isLinux)
			if err != nil {
				t.Fatalf("mode=%s isLinux=%v failed: %v", mode, isLinux, err)
			}
			var parsed map[string]any
			if err := json.Unmarshal(raw, &parsed); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			route := parsed["route"].(map[string]any)
			rules := route["rules"].([]any)

			btIdx := -1
			firstProxyIdx := -1
			for i, item := range rules {
				r := item.(map[string]any)
				if r["protocol"] == "bittorrent" && r["action"] == "reject" && btIdx == -1 {
					btIdx = i
				}
				if r["outbound"] == "proxy" && firstProxyIdx == -1 {
					firstProxyIdx = i
				}
			}
			if btIdx == -1 {
				t.Fatalf("mode=%s isLinux=%v: missing bittorrent reject rule", mode, isLinux)
			}
			if firstProxyIdx != -1 && btIdx > firstProxyIdx {
				t.Fatalf("mode=%s isLinux=%v: bittorrent reject rule (idx=%d) must precede proxy outbound rule (idx=%d)", mode, isLinux, btIdx, firstProxyIdx)
			}
		}
	}
}
