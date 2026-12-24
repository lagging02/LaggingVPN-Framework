package core

// SplitRuleSet defines domains and process names targeted by a TunnelMode.
type SplitRuleSet struct {
	Mode        TunnelMode `json:"mode"`
	Label       string     `json:"label"`
	Description string     `json:"description"`
	Domains     []string   `json:"domains"`
	IPCIDRs     []string   `json:"ipCidrs,omitempty"`
	Processes   []string   `json:"processes"`
	FullTunnel  bool       `json:"fullTunnel"`
}

// GetRuleSet returns the routing rules for a given TunnelMode.
func GetRuleSet(mode TunnelMode) SplitRuleSet {
	switch mode {
	case ModeRobloxSplit:
		return SplitRuleSet{
			Mode:        ModeRobloxSplit,
			Label:       "Low-Latency Split (TCP + UDP)",
			Description: "Selective split-tunnel routing for low-latency web & UDP traffic.",
			Domains: []string{
				"roblox.com",
				"rbxcdn.com",
				"arkoselabs.com",
				"funcaptcha.com",
			},
			IPCIDRs: []string{
				"128.116.0.0/17",
			},
			Processes: []string{
				"RobloxPlayerBeta.exe",
				"RobloxStudioBeta.exe",
				"RobloxPlayerLauncher.exe",
			},
			FullTunnel: false,
		}
	case ModeMSRewardStrict:
		return SplitRuleSet{
			Mode:        ModeMSRewardStrict,
			Label:       "Stealth Guard (Strict GeoIP)",
			Description: "Strict full tunnel with Kill-Switch, IPv6 block, and bridge routing.",
			Domains: []string{
				"bing.com",
				"live.com",
				"microsoft.com",
				"msn.com",
				"ip-api.com",
			},
			Processes: []string{
				"msedge.exe",
				"msedge",
			},
			FullTunnel: true,
		}
	default:
		return SplitRuleSet{
			Mode:        ModeFullTunnel,
			Label:       "Full Tunnel (All Traffic & DNS)",
			Description: "Routes all TCP, UDP, and DNS traffic across the encrypted tunnel.",
			FullTunnel:  true,
		}
	}
}

// DefaultSettings returns safe baseline client preferences.
func DefaultSettings() AppSettings {
	return AppSettings{
		ActiveProfileID: "loc-sg-1",
		ActiveMode:      ModeFullTunnel,
		KillSwitch:      true,
		DNSServer:       "1.1.1.1",
		BlockIPv6:       true,
		BridgeRouting:   true,
	}
}

// DefaultProfiles provides backend-only server profiles mapped to generic client labels.
func DefaultProfiles() []ServerProfile {
	return []ServerProfile{
		{
			ID:            "loc-sg-1",
			Name:          "Singapore · Edge 01",
			Region:        "Asia Pacific",
			CountryCode:   "SG",
			Protocol:      ProtoWireGuard,
			ServerAddress: "",
			ServerPort:    41820,
			Purpose:       "game-lane",
			LocalAddress:  "10.8.0.2/32",
			MTU:           1280,
		},
		{
			ID:            "loc-sg-2",
			Name:          "Singapore · Edge 02",
			Region:        "Asia Pacific",
			CountryCode:   "SG",
			Protocol:      ProtoHysteria2,
			ServerAddress: "",
			ServerPort:    443,
			Purpose:       "general",
			SNI:           "bing.com",
			UpMbps:        50,
			DownMbps:      50,
		},
		{
			ID:            "loc-us-1",
			Name:          "United States · Edge 01",
			Region:        "North America",
			CountryCode:   "US",
			Protocol:      ProtoVLESSReality,
			ServerAddress: "",
			ServerPort:    443,
			Purpose:       "strict-shield",
			SNI:           "www.microsoft.com",
		},
	}
}
