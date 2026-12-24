import {
  AppSettings,
  ClientCatalog,
  IPCResponse,
  PublicLocation,
  ThemeMode,
  TunnelMode,
  UpdateCheckResult,
} from "./types";

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetClientCatalog(): Promise<ClientCatalog>;
          SaveSettings(s: AppSettings): Promise<void>;
          ImportTunnelConf(
            displayName: string,
            countryCode: string,
            rawConf: string
          ): Promise<PublicLocation[]>;
          GetDaemonStatus(): Promise<IPCResponse>;
          GetDaemonLogs(): Promise<IPCResponse>;
          Connect(locationID: string, mode: TunnelMode): Promise<IPCResponse>;
          Disconnect(): Promise<IPCResponse>;
          GetAppVersion(): Promise<string>;
          CheckForUpdates(): Promise<UpdateCheckResult>;
          DownloadAndInstallUpdate(downloadURL: string, expectedSHA256: string): Promise<void>;
        };
      };
    };
    LaggingAndroid?: {
      getClientCatalog(): string;
      saveSettings(settingsJson: string): void;
      importTunnelConf(displayName: string, countryCode: string, rawConf: string): string;
      getStatus(): string;
      getLogs(): string;
      connect(locationID: string, mode: string): string;
      disconnect(): string;
    };
  }
}

const PREFS_KEY = "laggingvpn_client_prefs_v1";
const THEME_KEY = "laggingvpn_theme_v1";

// Frontend only holds opaque IDs and generic display labels — zero backend IPs or keys.
const PREVIEW_CATALOG: ClientCatalog = {
  locations: [
    {
      id: "loc-sg-1",
      name: "Singapore · Edge 01",
      region: "Asia Pacific",
      countryCode: "SG",
      configured: true,
    },
    {
      id: "loc-sg-2",
      name: "Singapore · Edge 02",
      region: "Asia Pacific",
      countryCode: "SG",
      configured: true,
    },
    {
      id: "loc-us-1",
      name: "United States · Edge 01",
      region: "North America",
      countryCode: "US",
      configured: true,
    },
  ],
  modes: [
    { id: "game-lane", label: "Low-Latency Split (TCP + UDP)" },
    { id: "strict-shield", label: "Stealth Guard (Strict GeoIP)" },
    { id: "full-warp", label: "Full Tunnel (All Traffic & DNS)" },
  ],
  settings: {
    activeProfileId: "loc-sg-1",
    activeMode: "game-lane",
    killSwitch: true,
    dnsServer: "1.1.1.1",
    blockIpv6: true,
    bridgeRouting: true,
  },
};

function hasWails(): boolean {
  return Boolean(window.go?.main?.App);
}

function hasAndroid(): boolean {
  return Boolean(window.LaggingAndroid);
}

function hasNativeBackend(): boolean {
  return hasWails() || hasAndroid();
}

function readPreviewSettings(): AppSettings {
  try {
    const raw = localStorage.getItem(PREFS_KEY);
    if (raw) return JSON.parse(raw) as AppSettings;
  } catch {
    // ignore storage errors
  }
  return PREVIEW_CATALOG.settings;
}

export function getSavedTheme(): ThemeMode {
  try {
    const t = localStorage.getItem(THEME_KEY);
    if (t === "light" || t === "dark") return t;
  } catch {
    // ignore
  }
  return "dark";
}

export function saveTheme(theme: ThemeMode): void {
  try {
    localStorage.setItem(THEME_KEY, theme);
  } catch {
    // ignore
  }
}

export const vpnApi = {
  isDesktopRuntime: hasWails,
  isAndroidRuntime: hasAndroid,
  isNativeRuntime: hasNativeBackend,

  async getCatalog(): Promise<ClientCatalog> {
    if (hasWails()) return window.go!.main!.App!.GetClientCatalog();
    if (hasAndroid()) return JSON.parse(window.LaggingAndroid!.getClientCatalog()) as ClientCatalog;
    return {
      ...PREVIEW_CATALOG,
      settings: readPreviewSettings(),
    };
  },

  async saveSettings(settings: AppSettings): Promise<void> {
    if (hasWails()) return window.go!.main!.App!.SaveSettings(settings);
    if (hasAndroid()) {
      window.LaggingAndroid!.saveSettings(JSON.stringify(settings));
      return;
    }
    try {
      localStorage.setItem(PREFS_KEY, JSON.stringify(settings));
    } catch {
      // ignore
    }
  },

  async importConfig(
    displayName: string,
    countryCode: string,
    rawConf: string
  ): Promise<PublicLocation[]> {
    if (hasWails()) {
      return window.go!.main!.App!.ImportTunnelConf(
        displayName,
        countryCode,
        rawConf
      );
    }
    if (hasAndroid()) {
      return JSON.parse(
        window.LaggingAndroid!.importTunnelConf(displayName, countryCode, rawConf)
      ) as PublicLocation[];
    }
    return PREVIEW_CATALOG.locations;
  },

  async getDaemonStatus(): Promise<IPCResponse> {
    if (hasWails()) return window.go!.main!.App!.GetDaemonStatus();
    if (hasAndroid()) return JSON.parse(window.LaggingAndroid!.getStatus()) as IPCResponse;
    return { ok: false };
  },

  async getDaemonLogs(): Promise<IPCResponse> {
    if (hasWails()) return window.go!.main!.App!.GetDaemonLogs();
    if (hasAndroid()) return JSON.parse(window.LaggingAndroid!.getLogs()) as IPCResponse;
    return {
      ok: true,
      logs: [
        "[client] Tunnel engine standing by",
        "[client] Split-tunnel & strict-guard profiles loaded",
      ],
    };
  },

  async connect(locationId: string, mode: TunnelMode): Promise<IPCResponse> {
    if (hasWails()) return window.go!.main!.App!.Connect(locationId, mode);
    if (hasAndroid()) return JSON.parse(window.LaggingAndroid!.connect(locationId, mode)) as IPCResponse;
    const loc = PREVIEW_CATALOG.locations.find((l) => l.id === locationId);
    return {
      ok: true,
      status: {
        state: "connected",
        profileId: locationId,
        profileName: loc?.name ?? locationId,
        mode,
        exitIp: "Protected",
        exitCountry: loc?.countryCode ?? "SG",
        latencyMs: 36,
        rxBytesPerSec: 142600,
        txBytesPerSec: 38400,
        totalRxBytes: 5120000,
        totalTxBytes: 1120000,
      },
    };
  },

  async disconnect(): Promise<IPCResponse> {
    if (hasWails()) return window.go!.main!.App!.Disconnect();
    if (hasAndroid()) return JSON.parse(window.LaggingAndroid!.disconnect()) as IPCResponse;
    return {
      ok: true,
      status: {
        state: "disconnected",
        profileId: "",
        profileName: "",
        mode: "game-lane",
        exitIp: "",
        exitCountry: "",
        latencyMs: 0,
        rxBytesPerSec: 0,
        txBytesPerSec: 0,
        totalRxBytes: 0,
        totalTxBytes: 0,
      },
    };
  },

  async getAppVersion(): Promise<string> {
    if (hasWails() && window.go?.main?.App?.GetAppVersion) {
      return window.go.main.App.GetAppVersion();
    }
    return "0.3.3";
  },

  async checkForUpdates(): Promise<UpdateCheckResult> {
    if (hasWails() && window.go?.main?.App?.CheckForUpdates) {
      return window.go.main.App.CheckForUpdates();
    }
    return {
      currentVersion: "0.3.3",
      latestVersion: "0.3.3",
      available: false,
    };
  },

  async downloadAndInstallUpdate(downloadUrl: string, sha256: string): Promise<void> {
    if (hasWails() && window.go?.main?.App?.DownloadAndInstallUpdate) {
      return window.go.main.App.DownloadAndInstallUpdate(downloadUrl, sha256);
    }
    throw new Error("Auto-update is only available in the Windows desktop client.");
  },
};
