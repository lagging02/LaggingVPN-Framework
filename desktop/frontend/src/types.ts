export type TunnelMode = "game-lane" | "strict-shield" | "full-warp";
export type ConnectionState = "disconnected" | "connecting" | "connected" | "error";
export type ThemeMode = "dark" | "light";

export interface PublicLocation {
  id: string;
  name: string;
  region: string;
  countryCode: string;
  configured: boolean;
}

export interface PublicMode {
  id: TunnelMode;
  label: string;
}

export interface AppSettings {
  activeProfileId: string;
  activeMode: TunnelMode;
  killSwitch: boolean;
  dnsServer: string;
  blockIpv6: boolean;
  bridgeRouting: boolean;
}

export interface ClientCatalog {
  locations: PublicLocation[];
  modes: PublicMode[];
  settings: AppSettings;
  storeWarning?: string;
}

export interface TunnelStatus {
  state: ConnectionState;
  profileId: string;
  profileName: string;
  mode: TunnelMode;
  exitIp: string;
  exitCountry: string;
  latencyMs: number;
  rxBytesPerSec: number;
  txBytesPerSec: number;
  totalRxBytes: number;
  totalTxBytes: number;
  connectedAt?: string;
  lastError?: string;
}

export interface IPCResponse {
  ok: boolean;
  message?: string;
  status?: TunnelStatus;
  logs?: string[];
}

export interface UpdateCheckResult {
  currentVersion: string;
  latestVersion: string;
  available: boolean;
  downloadUrl?: string;
  sha256?: string;
  notes?: string;
  error?: string;
}
