package core

import "time"

// TunnelMode defines how traffic is routed through the VPN TUN interface.
type TunnelMode string

const (
	ModeRobloxSplit    TunnelMode = "game-lane"
	ModeMSRewardStrict TunnelMode = "strict-shield"
	ModeFullTunnel     TunnelMode = "full-warp"
)

// ProtocolType identifies the outbound transport protocol supported by sing-box.
type ProtocolType string

const (
	ProtoWireGuard     ProtocolType = "wireguard"
	ProtoVLESSReality  ProtocolType = "vless"
	ProtoHysteria2     ProtocolType = "hysteria2"
)

// ConnectionState represents the current lifecycle state of the VPN daemon.
type ConnectionState string

const (
	StateDisconnected ConnectionState = "disconnected"
	StateConnecting   ConnectionState = "connecting"
	StateConnected    ConnectionState = "connected"
	StateError        ConnectionState = "error"
)

// ServerProfile holds endpoint credentials and protocol parameters for a VPN server.
type ServerProfile struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Region        string       `json:"region"`
	CountryCode   string       `json:"countryCode"`
	Protocol      ProtocolType `json:"protocol"`
	ServerAddress string       `json:"serverAddress"`
	ServerPort    int          `json:"serverPort"`
	Purpose       string       `json:"purpose"` // "roblox", "msreward", "general"

	// WireGuard fields
	PrivateKey   string `json:"privateKey,omitempty"`
	PeerPublicKey string `json:"peerPublicKey,omitempty"`
	PreSharedKey string `json:"preSharedKey,omitempty"`
	LocalAddress string `json:"localAddress,omitempty"` // e.g. "10.8.0.2/32"
	MTU          int    `json:"mtu,omitempty"`

	// VLESS-Reality / Hysteria2 fields
	UUID        string `json:"uuid,omitempty"`
	Password    string `json:"password,omitempty"`
	SNI         string `json:"sni,omitempty"`
	RealityPub  string `json:"realityPublicKey,omitempty"`
	ShortID     string `json:"shortId,omitempty"`
	UpMbps      int    `json:"upMbps,omitempty"`
	DownMbps    int    `json:"downMbps,omitempty"`
}

// AppSettings stores client preferences enforced by the daemon.
type AppSettings struct {
	ActiveProfileID string     `json:"activeProfileId"`
	ActiveMode      TunnelMode `json:"activeMode"`
	KillSwitch      bool       `json:"killSwitch"`
	DNSServer       string     `json:"dnsServer"` // e.g. "https://1.1.1.1/dns-query" or "1.1.1.1"
	BlockIPv6       bool       `json:"blockIpv6"`
	BridgeRouting   bool       `json:"bridgeRouting"` // Route container subnet (e.g. 192.168.240.0/24) on Linux
}

// TunnelStatus is returned over IPC to both the Desktop UI and CLI callers (e.g., msreward).
type TunnelStatus struct {
	State         ConnectionState `json:"state"`
	ProfileID     string          `json:"profileId"`
	ProfileName   string          `json:"profileName"`
	Mode          TunnelMode      `json:"mode"`
	ExitIP        string          `json:"exitIp"`
	ExitCountry   string          `json:"exitCountry"`
	LatencyMs     int64           `json:"latencyMs"`
	RxBytesPerSec uint64          `json:"rxBytesPerSec"`
	TxBytesPerSec uint64          `json:"txBytesPerSec"`
	TotalRxBytes  uint64          `json:"totalRxBytes"`
	TotalTxBytes  uint64          `json:"totalTxBytes"`
	ConnectedAt   *time.Time      `json:"connectedAt,omitempty"`
	LastError     string          `json:"lastError,omitempty"`
}

// IPCRequest is sent from Desktop UI or CLI to the privileged daemon.
type IPCRequest struct {
	Action    string         `json:"action"` // "status", "connect", "disconnect", "logs", "check_ip"
	Profile   *ServerProfile `json:"profile,omitempty"`
	Settings  *AppSettings   `json:"settings,omitempty"`
}

// IPCResponse is returned by the privileged daemon.
type IPCResponse struct {
	OK      bool          `json:"ok"`
	Message string        `json:"message,omitempty"`
	Status  *TunnelStatus `json:"status,omitempty"`
	Logs    []string      `json:"logs,omitempty"`
}
