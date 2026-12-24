package core

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ValidateProfileAndSettings validates untrusted IPC profile and settings before generating sing-box JSON.
func ValidateProfileAndSettings(profile ServerProfile, settings AppSettings) error {
	addr := strings.TrimSpace(profile.ServerAddress)
	if addr == "" || strings.HasPrefix(addr, "YOUR_") {
		return fmt.Errorf("profile %q does not have a valid server address configured", profile.Name)
	}
	if strings.ContainsAny(addr, " \t\r\n") {
		return fmt.Errorf("invalid server address")
	}
	if ip := net.ParseIP(addr); ip != nil && (ip.IsLoopback() || ip.IsUnspecified()) {
		return fmt.Errorf("refusing loopback or unspecified server address")
	}
	if profile.ServerPort < 1 || profile.ServerPort > 65535 {
		return fmt.Errorf("invalid server port: %d", profile.ServerPort)
	}
	switch profile.Protocol {
	case ProtoWireGuard, ProtoVLESSReality, ProtoHysteria2:
	default:
		return fmt.Errorf("unsupported protocol: %s", profile.Protocol)
	}
	if profile.Protocol == ProtoWireGuard && strings.TrimSpace(profile.LocalAddress) != "" {
		la := strings.TrimSpace(profile.LocalAddress)
		if _, _, err := net.ParseCIDR(la); err != nil && net.ParseIP(la) == nil {
			return fmt.Errorf("invalid WireGuard local address")
		}
	}
	dnsAddr := strings.TrimSpace(settings.DNSServer)
	if dnsAddr != "" {
		if strings.ContainsAny(dnsAddr, " \t\r\n") {
			return fmt.Errorf("invalid DNS server")
		}
		if net.ParseIP(dnsAddr) == nil {
			u, err := url.Parse(dnsAddr)
			if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil {
				return fmt.Errorf("DNS server must be a valid IP address or https:// DoH URL")
			}
		}
	}
	return nil
}

// BuildSingBoxConfig generates a cross-platform sing-box (>=1.14) JSON configuration
// supporting TCP + UDP over a Layer-3 TUN interface with DNS leak protection.
func BuildSingBoxConfig(profile ServerProfile, settings AppSettings, isLinux bool) ([]byte, error) {
	return BuildSingBoxConfigWithSecret(profile, settings, isLinux, "")
}

// BuildSingBoxConfigWithSecret generates the sing-box configuration with an optional
// per-session Clash API bearer secret to protect the local telemetry endpoint.
func BuildSingBoxConfigWithSecret(profile ServerProfile, settings AppSettings, isLinux bool, clashSecret string) ([]byte, error) {
	if err := ValidateProfileAndSettings(profile, settings); err != nil {
		return nil, err
	}
	profile.ServerAddress = strings.TrimSpace(profile.ServerAddress)

	rules := GetRuleSet(settings.ActiveMode)
	mtu := profile.MTU
	if mtu == 0 {
		if profile.Protocol == ProtoVLESSReality {
			mtu = 9000
		} else {
			mtu = 1280
		}
	}
	if profile.Protocol == ProtoWireGuard && mtu > 1280 {
		// Prevent Windows Winsock WSAEMSGSIZE (wsasendmsg) on WireGuard UDP encapsulation bursts.
		mtu = 1280
	}

	dnsAddr := strings.TrimSpace(settings.DNSServer)
	if dnsAddr == "" {
		dnsAddr = "1.1.1.1"
	}

	// Always assign IPv6 ULA on TUN so when BlockIPv6 is enabled, TUN captures IPv6
	// traffic and route rule ip_version=6 rejects it instead of leaking via ISP IPv6.
	tunAddresses := []string{"172.19.0.1/30", "fdfe:dcba:9876::1/126"}

	tunInbound := map[string]any{
		"type":           "tun",
		"tag":            "tun-in",
		"interface_name": "laggingvpn0",
		"address":        tunAddresses,
		"mtu":            mtu,
		"auto_route":     true,
		"strict_route":   settings.KillSwitch && rules.FullTunnel,
		"stack":          "mixed",
	}

	routeRules := []map[string]any{
		{"inbound": []string{"tun-in"}, "action": "sniff"},
		{"protocol": "dns", "action": "hijack-dns"},
		{"protocol": "bittorrent", "action": "reject"},
	}
	if settings.BlockIPv6 {
		routeRules = append(routeRules, map[string]any{
			"ip_version": 6,
			"action":     "reject",
		})
	}
	if isLinux && settings.BridgeRouting && rules.FullTunnel {
		// Ensure local container bridge subnet routes through tunnel instead of bypassing as private,
		// while still staying after sniff / hijack-dns / bittorrent reject.
		routeRules = append(routeRules, map[string]any{
			"source_ip_cidr": []string{"192.168.240.0/24"},
			"ip_is_private":  false,
			"outbound":       "proxy",
		})
	}
	routeRules = append(routeRules, map[string]any{
		"ip_is_private": true,
		"outbound":      "direct",
	})
	if profile.Protocol == ProtoVLESSReality {
		// Reject HTTP/3 QUIC (UDP 443) so browsers cleanly use zero-copy TCP TLS 1.3 (xtls-rprx-vision)
		// instead of suffering QUIC-over-TCP congestion/lag.
		routeRules = append(routeRules, map[string]any{
			"network": "udp",
			"port":    443,
			"action":  "reject",
		})
	}

	finalOutbound := "proxy"
	if !rules.FullTunnel {
		finalOutbound = "direct"
		if len(rules.Domains) > 0 {
			routeRules = append(routeRules, map[string]any{
				"domain_suffix": rules.Domains,
				"outbound":      "proxy",
			})
		}
		if len(rules.IPCIDRs) > 0 {
			routeRules = append(routeRules, map[string]any{
				"ip_cidr":  rules.IPCIDRs,
				"outbound": "proxy",
			})
		}
		if len(rules.Processes) > 0 {
			routeRules = append(routeRules, map[string]any{
				"process_name": rules.Processes,
				"outbound":     "proxy",
			})
		}
	}

	outbounds := []map[string]any{
		{"type": "direct", "tag": "direct"},
	}
	var endpoints []map[string]any

	if profile.Protocol == ProtoWireGuard {
		ep := buildWireGuardEndpoint(profile, mtu)
		endpoints = append(endpoints, ep)
	} else {
		outbound, err := buildOutbound(profile)
		if err != nil {
			return nil, err
		}
		outbounds = append([]map[string]any{outbound}, outbounds...)
	}

	dnsRules := []map[string]any{}
	dnsFinal := "remote-dns"
	if !rules.FullTunnel && len(rules.Domains) > 0 {
		dnsRules = append(dnsRules, map[string]any{
			"domain_suffix": rules.Domains,
			"server":        "remote-dns",
		})
		dnsFinal = "local-dns"
	}

	clashAPI := map[string]any{
		"external_controller": "127.0.0.1:19090",
	}
	if clashSecret != "" {
		clashAPI["secret"] = clashSecret
	}

	cfg := map[string]any{
		"log": map[string]any{
			"level":     "warn",
			"timestamp": true,
		},
		"experimental": map[string]any{
			"clash_api": clashAPI,
		},
		"dns": map[string]any{
			"servers": []map[string]any{
				buildRemoteDNSServer(dnsAddr),
				{"type": "local", "tag": "local-dns"},
			},
			"rules":    dnsRules,
			"final":    dnsFinal,
			"strategy": "ipv4_only",
		},
		"inbounds":  []map[string]any{tunInbound},
		"outbounds": outbounds,
		"route": map[string]any{
			"auto_detect_interface":   true,
			"default_domain_resolver": "local-dns",
			"rules":                   routeRules,
			"final":                   finalOutbound,
		},
	}
	if len(endpoints) > 0 {
		cfg["endpoints"] = endpoints
	}

	return json.MarshalIndent(cfg, "", "  ")
}

func buildRemoteDNSServer(dnsAddr string) map[string]any {
	if strings.HasPrefix(dnsAddr, "https://") {
		if u, err := url.Parse(dnsAddr); err == nil && u.Hostname() != "" {
			path := u.Path
			if path == "" {
				path = "/dns-query"
			}
			return map[string]any{
				"type":        "https",
				"tag":         "remote-dns",
				"server":      u.Hostname(),
				"server_port": 443,
				"path":        path,
				"detour":      "proxy",
			}
		}
	}
	return map[string]any{
		"type":   "udp",
		"tag":    "remote-dns",
		"server": dnsAddr,
		"detour": "proxy",
	}
}

func buildWireGuardEndpoint(p ServerProfile, mtu int) map[string]any {
	localAddr := p.LocalAddress
	if localAddr == "" {
		localAddr = "10.8.0.2/32"
	}
	peer := map[string]any{
		"address":                     p.ServerAddress,
		"port":                        p.ServerPort,
		"public_key":                  p.PeerPublicKey,
		"allowed_ips":                 []string{"0.0.0.0/0"},
		"persistent_keepalive_interval": 25,
	}
	if p.PreSharedKey != "" {
		peer["pre_shared_key"] = p.PreSharedKey
	}
	ep := map[string]any{
		"type":        "wireguard",
		"tag":         "proxy",
		"mtu":         mtu,
		"address":     []string{localAddr},
		"private_key": p.PrivateKey,
		"peers":       []map[string]any{peer},
	}
	if !strings.Contains(localAddr, ":") {
		// Prevent dual-stack udp6 [::] bind failures on Windows hosts with IPv6 disabled.
		ep["inet4_bind_address"] = "0.0.0.0"
	}
	return ep
}

func buildOutbound(p ServerProfile) (map[string]any, error) {
	switch p.Protocol {
	case ProtoHysteria2:
		up := p.UpMbps
		if up == 0 {
			up = 50
		}
		down := p.DownMbps
		if down == 0 {
			down = 50
		}
		return map[string]any{
			"type":        "hysteria2",
			"tag":         "proxy",
			"server":      p.ServerAddress,
			"server_port": p.ServerPort,
			"up_mbps":     up,
			"down_mbps":   down,
			"password":    p.Password,
			"tls": map[string]any{
				"enabled":     true,
				"server_name": p.SNI,
			},
		}, nil
	case ProtoVLESSReality:
		return map[string]any{
			"type":        "vless",
			"tag":         "proxy",
			"server":      p.ServerAddress,
			"server_port": p.ServerPort,
			"uuid":        p.UUID,
			"flow":        "xtls-rprx-vision",
			"tls": map[string]any{
				"enabled":     true,
				"server_name": p.SNI,
				"utls":        map[string]any{"enabled": true, "fingerprint": "chrome"},
				"reality": map[string]any{
					"enabled":    true,
					"public_key": p.RealityPub,
					"short_id":   p.ShortID,
				},
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", p.Protocol)
	}
}
