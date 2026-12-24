import { useEffect, useMemo, useState } from "react";
import {
  Activity,
  ChevronDown,
  FileUp,
  Globe,
  Info,
  Moon,
  Network,
  PanelLeftClose,
  PanelLeftOpen,
  RefreshCw,
  Settings,
  Sun,
  Terminal,
} from "lucide-react";
import { getSavedTheme, saveTheme, vpnApi } from "./api";
import {
  AppSettings,
  PublicLocation,
  ThemeMode,
  TunnelStatus,
} from "./types";

type NavSection = "home" | "connectivity" | "settings" | "about";
type SettingsSubTab = "general" | "access" | "logs";

function formatRate(bps: number): string {
  if (bps < 1024) return `${bps} B/s`;
  if (bps < 1024 * 1024) return `${(bps / 1024).toFixed(1)} KB/s`;
  return `${(bps / (1024 * 1024)).toFixed(2)} MB/s`;
}

function formatDuration(connectedAt?: string): string {
  if (!connectedAt) return "00:00:00";
  const sec = Math.max(0, Math.floor((Date.now() - new Date(connectedAt).getTime()) / 1000));
  const h = String(Math.floor(sec / 3600)).padStart(2, "0");
  const m = String(Math.floor((sec % 3600) / 60)).padStart(2, "0");
  const s = String(sec % 60).padStart(2, "0");
  return `${h}:${m}:${s}`;
}

/** Original geometric prism-lattice emblem (distinct from third-party cloud logos). */
function LaggingEmblem({
  size = 24,
  active = false,
  connecting = false,
  isDark = true,
}: {
  size?: number;
  active?: boolean;
  connecting?: boolean;
  isDark?: boolean;
}) {
  const strokeMain = active
    ? isDark
      ? "#22d3ee"
      : "#0891b2"
    : connecting
      ? "#0ea5e9"
      : isDark
        ? "#38bdf8"
        : "#0284c7";
  const strokeAccent = active
    ? isDark
      ? "#34d399"
      : "#059669"
    : isDark
      ? "#22d3ee"
      : "#0891b2";
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="lagPrismGrad" x1="8" y1="6" x2="56" y2="58" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor={strokeMain} />
          <stop offset="100%" stopColor={strokeAccent} />
        </linearGradient>
      </defs>
      {/* Outer faceted hexagon shield */}
      <path
        d="M32 5L54 17.5V41.5C54 49 43.5 55.8 32 59C20.5 55.8 10 49 10 41.5V17.5L32 5Z"
        stroke="url(#lagPrismGrad)"
        strokeWidth="3.2"
        strokeLinejoin="round"
        fill="url(#lagPrismGrad)"
        fillOpacity={active ? "0.2" : isDark ? "0.08" : "0.14"}
      />
      {/* Inner geometric lattice crest */}
      <path
        d="M32 14L45 21.5V36.5L32 44L19 36.5V21.5L32 14Z"
        stroke="url(#lagPrismGrad)"
        strokeWidth="2.2"
        strokeLinejoin="round"
      />
      {/* Interlocking twin tunnel arcs */}
      <path
        d="M24 27.5C27 24.5 31.5 24.5 34.5 27.5C37.5 30.5 40 30.5 42 28.5"
        stroke="url(#lagPrismGrad)"
        strokeWidth="2.6"
        strokeLinecap="round"
      />
      <path
        d="M22 33.5C24.5 31.5 27 31.5 30 34.5C33 37.5 37.5 37.5 40.5 34.5"
        stroke="url(#lagPrismGrad)"
        strokeWidth="2.6"
        strokeLinecap="round"
      />
      {/* Center anchor node */}
      <circle cx="32" cy="14" r="2.2" fill={strokeAccent} />
      <circle cx="32" cy="44" r="2.2" fill={strokeMain} />
    </svg>
  );
}

export default function App() {
  const [theme, setTheme] = useState<ThemeMode>(() => getSavedTheme());
  const [nav, setNav] = useState<NavSection>("home");
  const [settingsTab, setSettingsTab] = useState<SettingsSubTab>("general");
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(false);

  const [locations, setLocations] = useState<PublicLocation[]>([]);
  const [settings, setSettings] = useState<AppSettings>({
    activeProfileId: "",
    activeMode: "full-warp",
    killSwitch: true,
    dnsServer: "1.1.1.1",
    blockIpv6: true,
    bridgeRouting: true,
  });
  const [status, setStatus] = useState<TunnelStatus>({
    state: "disconnected",
    profileId: "",
    profileName: "",
    mode: "full-warp",
    exitIp: "",
    exitCountry: "",
    latencyMs: 0,
    rxBytesPerSec: 0,
    txBytesPerSec: 0,
    totalRxBytes: 0,
    totalTxBytes: 0,
  });
  const [logs, setLogs] = useState<string[]>([]);
  const [errorMsg, setErrorMsg] = useState<string>("");
  const [storeWarning, setStoreWarning] = useState<string>("");
  const [importName, setImportName] = useState<string>("");
  const [importCode, setImportCode] = useState<string>("SG");
  const [importRaw, setImportRaw] = useState<string>("");
  const [importNotice, setImportNotice] = useState<string>("");
  const [appVersion, setAppVersion] = useState<string>("0.3.3");
  const [, setTick] = useState<number>(0);

  const isDark = theme === "dark";

  useEffect(() => {
    (async () => {
      const cat = await vpnApi.getCatalog();
      setLocations(cat.locations);
      setStoreWarning(cat.storeWarning ?? "");
      setSettings(cat.settings);
      const ver = await vpnApi.getAppVersion();
      setAppVersion(ver);
      const st = await vpnApi.getDaemonStatus();
      if (st.ok && st.status) setStatus(st.status);
    })();
  }, []);

  useEffect(() => {
    const id = setInterval(async () => {
      if (status.state === "connected") setTick((t) => t + 1);
      if (!vpnApi.isNativeRuntime()) return;
      const st = await vpnApi.getDaemonStatus();
      if (st.ok && st.status) setStatus(st.status);
      if (nav === "settings" && settingsTab === "logs") {
        const lg = await vpnApi.getDaemonLogs();
        if (lg.ok && lg.logs) setLogs(lg.logs);
      }
    }, 1000);
    return () => clearInterval(id);
  }, [nav, settingsTab, status.state]);

  const dropdownLocations = useMemo(() => {
    const configured = locations.filter((l) => l.configured);
    return configured.length > 0 ? configured : locations;
  }, [locations]);

  const activeLocation = useMemo(
    () =>
      dropdownLocations.find((l) => l.id === settings.activeProfileId) ??
      locations.find((l) => l.id === settings.activeProfileId) ??
      dropdownLocations[0],
    [dropdownLocations, locations, settings.activeProfileId]
  );

  const isSplitMode = settings.activeMode === "game-lane";

  const isConnected = status.state === "connected";
  const isConnecting = status.state === "connecting";

  const toggleTheme = () => {
    const next: ThemeMode = isDark ? "light" : "dark";
    setTheme(next);
    saveTheme(next);
  };

  const handleToggle = async () => {
    setErrorMsg("");
    if (isConnected || isConnecting) {
      const res = await vpnApi.disconnect();
      if (res.status) setStatus(res.status);
      if (!res.ok && res.message) setErrorMsg(res.message);
      return;
    }
    if (storeWarning) { setErrorMsg(storeWarning); return; }
    if (!activeLocation?.configured) { setNav("settings"); setSettingsTab("access"); return; }
    setStatus((s) => ({ ...s, state: "connecting" }));
    const res = await vpnApi.connect(activeLocation.id, settings.activeMode);
    if (res.ok && res.status) {
      setStatus({
        ...res.status,
        connectedAt: res.status.connectedAt ?? new Date().toISOString(),
      });
    } else {
      setStatus((s) => ({ ...s, state: "error" }));
      setErrorMsg(res.message || "Unable to reach background tunnel service.");
    }
  };

  const updateSettings = async (patch: Partial<AppSettings>) => {
    const next = { ...settings, ...patch };
    try {
      await vpnApi.saveSettings(next);
      setSettings(next);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Could not save settings.");
    }
  };

  const handleImportConf = async () => {
    setImportNotice("");
    if (!importRaw.trim()) return;
    try {
      const updated = await vpnApi.importConfig(importName, importCode, importRaw);
      setLocations(updated);
      const cat = await vpnApi.getCatalog();
      setLocations(cat.locations);
      setSettings(cat.settings);
      setStoreWarning(cat.storeWarning ?? "");
      setImportRaw("");
      setImportName("");
      setImportNotice("Imported cleanly into secure local backend store.");
    } catch (err) {
      setImportNotice(err instanceof Error ? err.message : "Import failed");
    }
  };

  const isDesktop = vpnApi.isDesktopRuntime();
  const isAndroid = vpnApi.isAndroidRuntime();
  const isNative = isDesktop || isAndroid;
  const handleToggleSidebar = () => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      const wailsRuntime = (window as unknown as { runtime?: { WindowSetSize?: (w: number, h: number) => void } }).runtime;
      if (isDesktop && wailsRuntime?.WindowSetSize) {
        wailsRuntime.WindowSetSize(next ? 412 : 760, 580);
      }
      return next;
    });
  };

  // Theme tokens (Cerulean / Cyan / Emerald cool palette)
  const bgOuter = isDark ? "bg-[#060a12] text-slate-100" : "bg-[#d5e3f0] text-slate-900";
  const shellStyle = isDark
    ? "border-cyan-500/15 bg-[#0b121e] shadow-[0_24px_60px_-15px_rgba(6,182,212,0.18)]"
    : "border-sky-300/90 bg-[#f1f6fb] shadow-[0_24px_60px_-15px_rgba(2,132,199,0.18)]";
  const sidebarStyle = isDark
    ? "border-white/10 bg-[#080d17]"
    : "border-sky-200/90 bg-[#dfeaf5]";
  const stageStyle = isDark ? "bg-[#0d1626]" : "bg-[#f1f6fb]";
  const cardStyle = isDark
    ? "border-cyan-400/15 bg-[#121e33]"
    : "border-sky-200/90 bg-[#f8fbfe]";
  const selectStyle = isDark
    ? "border-cyan-400/20 bg-[#132036] text-slate-100 hover:border-cyan-400/40 focus:border-cyan-400"
    : "border-sky-300/90 bg-[#f8fbfe] text-slate-800 hover:border-sky-400 focus:border-sky-500";
  const mutedText = isDark ? "text-slate-400" : "text-slate-500";

  return (
    <div
      style={{ colorScheme: isDark ? "dark" : "light" }}
      className={`flex min-h-screen w-full transition-colors duration-300 select-none ${
        isNative
          ? isDark
            ? "bg-[#0b121e] text-slate-100"
            : "bg-[#f1f6fb] text-slate-900"
          : `sm:items-center sm:justify-center ${bgOuter}`
      }`}
    >
      {/* In native Desktop/Android: fills viewport 100%. In browser: responsive mobile full-screen (<640px) or centered desktop frame (>=640px) */}
      <div className={isNative ? "flex h-screen w-full" : "flex w-full sm:w-[760px] sm:max-w-full sm:items-center sm:justify-start sm:px-2"}>
        <div
          className={`flex overflow-hidden transition-[width,background-color,border-color] duration-250 ease-out ${
            isNative
              ? "h-full w-full"
              : `h-screen w-full sm:h-[560px] sm:max-h-screen sm:rounded-2xl sm:border ${shellStyle} ${sidebarCollapsed ? "sm:w-[412px]" : "sm:w-[760px]"}`
          }`}
        >
          {/* Left Navigation Sidebar — hidden on mobile (<640px), collapses from outer-left inward on desktop */}
          <aside
            className={`hidden sm:flex shrink-0 flex-col border-r transition-[width] duration-250 ease-out ${sidebarStyle} ${
              sidebarCollapsed ? "w-14" : "w-52"
            }`}
          >
            {/* Top Header: Collapse toggle anchored at outer-left wall */}
            <div className="flex items-center gap-2.5 px-3 py-3.5">
              <button
                type="button"
                aria-label="Toggle sidebar"
                onClick={handleToggleSidebar}
                className={`flex h-8 w-8 shrink-0 items-center justify-center rounded-lg transition ${
                  isDark
                    ? "text-slate-400 hover:bg-white/5 hover:text-cyan-300"
                    : "text-slate-500 hover:bg-sky-200/60 hover:text-sky-700"
                }`}
              >
                {sidebarCollapsed ? (
                  <PanelLeftOpen className="h-4 w-4" />
                ) : (
                  <PanelLeftClose className="h-4 w-4" />
                )}
              </button>

              {!sidebarCollapsed && (
                <div className="flex items-center gap-2 overflow-hidden">
                  <LaggingEmblem size={22} active={isConnected} connecting={isConnecting} isDark={isDark} />
                  <span className="truncate text-sm font-semibold tracking-tight">
                    LaggingVPN
                  </span>
                </div>
              )}
            </div>

            <nav className="flex-1 space-y-1 px-2 pt-1">
              {(
                [
                  { id: "home", icon: Globe, label: "Home" },
                  { id: "connectivity", icon: Network, label: "Connectivity" },
                  { id: "settings", icon: Settings, label: "Settings" },
                  { id: "about", icon: Info, label: "About" },
                ] as const
              ).map((item) => {
                const Icon = item.icon;
                const active = nav === item.id;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => setNav(item.id)}
                    title={item.label}
                    className={`flex w-full items-center gap-3 rounded-xl px-2.5 py-2 text-[13px] font-medium transition ${
                      active
                        ? isDark
                          ? "bg-cyan-500/15 text-cyan-300 ring-1 ring-cyan-400/25"
                          : "bg-sky-500/15 text-sky-700 ring-1 ring-sky-400/30"
                        : isDark
                          ? "text-slate-400 hover:bg-white/5 hover:text-slate-100"
                          : "text-slate-600 hover:bg-sky-200/50 hover:text-slate-900"
                    } ${sidebarCollapsed ? "justify-center" : ""}`}
                  >
                    <span className="relative shrink-0">
                      <Icon className="h-4 w-4" />
                    </span>
                    {!sidebarCollapsed && <span className="truncate">{item.label}</span>}
                  </button>
                );
              })}
            </nav>

            {/* Footer status dot */}
            <div className={`border-t px-3 py-3 ${isDark ? "border-white/5" : "border-sky-200/70"}`}>
              <div
                className={`flex items-center gap-2 text-[11px] ${mutedText} ${
                  sidebarCollapsed ? "justify-center" : ""
                }`}
              >
                <span
                  className={`h-2 w-2 shrink-0 rounded-full ${
                    isConnected
                      ? "bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.8)]"
                      : isConnecting
                        ? "animate-pulse bg-cyan-400"
                        : isDark
                          ? "bg-slate-600"
                          : "bg-slate-400"
                  }`}
                />
                {!sidebarCollapsed && (
                  <span className="truncate">
                    {isConnected ? activeLocation?.name : "Standby"}
                  </span>
                )}
              </div>
            </div>
          </aside>

          {/* Main Stage */}
          <main className={`relative flex flex-1 flex-col overflow-hidden transition-colors duration-300 ${stageStyle}`}>
            {/* Top Bar with Mobile Brand + Dark / Light Toggle Switch (Nút gạt) */}
            <div className="relative z-10 flex items-center justify-between px-5 pt-3.5">
              <div className="flex items-center gap-2">
                <div className="flex items-center gap-2 sm:hidden">
                  <LaggingEmblem size={20} active={isConnected} connecting={isConnecting} isDark={isDark} />
                  <span className="text-sm font-semibold tracking-tight">LaggingVPN</span>
                </div>
                <span className={`hidden sm:inline text-[11px] font-medium uppercase tracking-wider ${mutedText}`}>
                  {nav === "home" ? "Encrypted Client" : nav}
                </span>
              </div>

              <button
                type="button"
                role="switch"
                aria-checked={isDark}
                aria-label="Toggle dark or light theme"
                onClick={toggleTheme}
                className={`relative inline-flex h-6 w-12 items-center rounded-full p-0.5 transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-400 ${
                  isDark
                    ? "bg-[#1a2942] ring-1 ring-cyan-400/30"
                    : "bg-sky-200 ring-1 ring-sky-400/40"
                }`}
              >
                <span
                  className={`flex h-5 w-5 items-center justify-center rounded-full shadow-sm transition-transform duration-200 ${
                    isDark
                      ? "translate-x-6 bg-cyan-400 text-[#07101e]"
                      : "translate-x-0 bg-white text-sky-600"
                  }`}
                >
                  {isDark ? <Moon className="h-3 w-3" /> : <Sun className="h-3 w-3" />}
                </span>
              </button>
            </div>

            {nav === "home" && (
              <div className="relative flex flex-1 flex-col items-center justify-between px-6 pb-6 pt-3">
                {/* Ambient cool cerulean aura */}
                <div
                  className={`pointer-events-none absolute top-0 left-1/2 h-52 w-72 -translate-x-1/2 rounded-full blur-3xl transition-opacity duration-500 ${
                    isConnected
                      ? "bg-gradient-to-b from-cyan-400/25 to-emerald-400/15 opacity-100"
                      : isDark
                        ? "bg-sky-500/10 opacity-70"
                        : "bg-sky-300/25 opacity-80"
                  }`}
                />

                <div className="h-1" />

                {/* Center Emblem + Status + Connect CTA */}
                <div className="relative z-10 flex flex-col items-center text-center">
                  <div className="relative mb-4 flex h-28 w-28 items-center justify-center">
                    {/* Contrast-adaptive aura: brighter cyan halo in Dark mode, deeper cerulean medallion glow in Light mode */}
                    <span
                      className={`pointer-events-none absolute -inset-3 rounded-full blur-xl transition-all duration-500 ${
                        isConnected
                          ? isDark
                            ? "bg-gradient-to-tr from-cyan-400/35 via-emerald-400/25 to-sky-400/30 opacity-100"
                            : "bg-gradient-to-tr from-sky-500/35 via-teal-500/30 to-cyan-500/30 opacity-100"
                          : isConnecting
                            ? "bg-sky-400/35 opacity-95"
                            : isDark
                              ? "bg-gradient-to-b from-cyan-400/25 to-sky-500/15 opacity-90"
                              : "bg-gradient-to-b from-sky-500/30 to-cyan-600/20 opacity-90"
                      }`}
                    />

                    {/* Outer orbital ring */}
                    <span
                      className={`absolute inset-0 rounded-full border transition-all duration-500 ${
                        isConnected
                          ? isDark
                            ? "scale-100 border-emerald-300/50 shadow-[0_0_24px_rgba(34,211,238,0.28)]"
                            : "scale-100 border-teal-600/55 shadow-[0_6px_22px_rgba(8,145,178,0.28)]"
                          : isConnecting
                            ? "animate-ping border-cyan-400/60"
                            : isDark
                              ? "scale-95 border-cyan-300/30 shadow-[0_0_20px_rgba(56,189,248,0.18)]"
                              : "scale-95 border-sky-500/45 shadow-[0_6px_20px_rgba(2,132,199,0.20)]"
                      }`}
                    />
                    {/* Inner contrast medallion */}
                    <span
                      className={`absolute inset-2.5 rounded-full border transition-all duration-500 ${
                        isConnected
                          ? isDark
                            ? "border-cyan-300/55 bg-gradient-to-b from-cyan-400/20 to-emerald-400/15"
                            : "border-cyan-600/60 bg-gradient-to-b from-sky-200/90 to-teal-100/90"
                          : isDark
                            ? "border-cyan-300/30 bg-gradient-to-b from-cyan-400/15 to-sky-500/10"
                            : "border-sky-500/45 bg-gradient-to-b from-sky-200/85 to-cyan-100/80"
                      }`}
                    />
                    <div className="relative z-10">
                      <LaggingEmblem size={46} active={isConnected} connecting={isConnecting} isDark={isDark} />
                    </div>
                  </div>

                  <h1 className="text-[26px] font-bold tracking-tight">
                    {isConnected
                      ? "Protected"
                      : isConnecting
                        ? "Connecting..."
                        : "Disconnected"}
                  </h1>
                  <p className={`mt-1 text-xs ${mutedText}`}>
                    {isConnected
                      ? "Your traffic is routed through an encrypted tunnel."
                      : isConnecting
                        ? "Negotiating session keys..."
                        : "Your connection is currently direct."}
                  </p>

                  <button
                    type="button"
                    onClick={handleToggle}
                    className={`mt-5 min-w-[132px] rounded-xl px-6 py-2.5 text-xs font-semibold tracking-wide transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-400 ${
                      isConnected
                        ? isDark
                          ? "bg-white/10 text-slate-100 hover:bg-white/15 ring-1 ring-white/15"
                          : "bg-slate-200 text-slate-800 hover:bg-slate-300"
                        : isConnecting
                          ? "bg-cyan-600 text-white"
                          : "bg-gradient-to-r from-sky-500 to-cyan-500 text-white shadow-[0_8px_24px_-6px_rgba(14,165,233,0.65)] hover:from-sky-400 hover:to-cyan-400"
                    }`}
                  >
                    {isConnected ? "Disconnect" : isConnecting ? "Cancel" : activeLocation?.configured ? "Connect" : "Import profile"}
                  </button>

                  {(storeWarning || errorMsg) && (
                    <p className="mt-2.5 max-w-[290px] text-[11px] text-amber-400">
                      {storeWarning || errorMsg}
                    </p>
                  )}
                </div>

                {/* Bottom Clean Exit Selector (WARP simplicity, Proton routing in Settings) */}
                <div className="relative z-10 w-full max-w-[300px] space-y-2.5">
                  <div>
                    <label
                      htmlFor="vpn-location-select"
                      className={`mb-1 block text-[11px] font-medium ${mutedText}`}
                    >
                      Exit Region
                    </label>
                    <div className="relative">
                      <select
                        id="vpn-location-select"
                        value={activeLocation?.id ?? settings.activeProfileId}
                        onChange={(e) =>
                          updateSettings({ activeProfileId: e.target.value })
                        }
                        className={`w-full appearance-none rounded-xl border px-3 py-2 pr-8 text-xs font-medium outline-none transition ${selectStyle}`}
                      >
                        {dropdownLocations.length === 0 && <option value="">No profiles — import a config</option>}
                        {dropdownLocations.map((loc) => (
                          <option key={loc.id} value={loc.id}>
                            {loc.name} ({loc.countryCode})
                          </option>
                        ))}
                      </select>
                      <ChevronDown className={`pointer-events-none absolute right-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 ${mutedText}`} />
                    </div>
                  </div>

                  <p className={`pt-1 text-center text-[10px] ${mutedText}`}>
                    {isSplitMode ? "Split Tunnel" : "Full Tunnel"} · v{appVersion} · LaggingVPN Client
                  </p>
                </div>
              </div>
            )}

            {nav === "connectivity" && (
              <div className="flex-1 overflow-y-auto p-6 space-y-4">
                <div className="flex items-center gap-2">
                  <Activity className="h-4 w-4 text-cyan-400" />
                  <h2 className="text-sm font-semibold">Tunnel Telemetry</h2>
                </div>

                <div className="grid grid-cols-2 gap-3 text-xs">
                  <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                    <p className={`text-[11px] ${mutedText}`}>State</p>
                    <p className="mt-1 font-semibold capitalize">{status.state}</p>
                  </div>
                  <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                    <p className={`text-[11px] ${mutedText}`}>Session Uptime</p>
                    <p className="mt-1 font-mono font-semibold">
                      {isConnected ? formatDuration(status.connectedAt) : "00:00:00"}
                    </p>
                  </div>
                  <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                    <p className={`text-[11px] ${mutedText}`}>Exit Region</p>
                    <p className="mt-1 font-semibold">
                      {isConnected
                        ? `${activeLocation?.name ?? "--"} (${status.exitCountry || "--"})`
                        : "Direct Local"}
                    </p>
                  </div>
                  <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                    <p className={`text-[11px] ${mutedText}`}>Latency</p>
                    <p className="mt-1 font-semibold">
                      {isConnected && status.latencyMs > 0 ? `${status.latencyMs} ms` : "--"}
                    </p>
                  </div>
                  <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                    <p className={`text-[11px] ${mutedText}`}>Download (TCP/UDP)</p>
                    <p className="mt-1 font-mono font-semibold text-emerald-500">
                      {isConnected ? formatRate(status.rxBytesPerSec) : "0 B/s"}
                    </p>
                  </div>
                  <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                    <p className={`text-[11px] ${mutedText}`}>Upload (TCP/UDP)</p>
                    <p className="mt-1 font-mono font-semibold text-sky-500">
                      {isConnected ? formatRate(status.txBytesPerSec) : "0 B/s"}
                    </p>
                  </div>
                </div>
              </div>
            )}

            {nav === "settings" && (
              <div className="flex flex-1 flex-col overflow-hidden">
                <div className={`flex items-center gap-2 border-b px-6 py-3 text-xs ${isDark ? "border-white/10" : "border-sky-200"}`}>
                  {(
                    [
                      { id: "general", label: "Security" },
                      { id: "access", label: "Import Config" },
                      { id: "logs", label: "Logs" },
                    ] as const
                  ).map((t) => (
                    <button
                      key={t.id}
                      type="button"
                      onClick={() => setSettingsTab(t.id)}
                      className={`rounded-lg px-3 py-1.5 font-medium transition ${
                        settingsTab === t.id
                          ? isDark
                            ? "bg-cyan-500/20 text-cyan-300"
                            : "bg-sky-500/15 text-sky-700"
                          : mutedText
                      }`}
                    >
                      {t.label}
                    </button>
                  ))}
                </div>

                <div className="flex-1 overflow-y-auto p-6 text-xs">
                  {settingsTab === "general" && (
                    <div className="space-y-3">
                      <label
                        className={`flex cursor-pointer items-center justify-between rounded-xl border p-3.5 ${cardStyle}`}
                      >
                        <div className="pr-4">
                          <p className="font-medium">Split Tunneling</p>
                          <p className={`mt-0.5 text-[11px] ${mutedText}`}>
                            Route only targeted apps and domains through the tunnel while keeping local traffic direct.
                          </p>
                        </div>
                        <input
                          type="checkbox"
                          checked={isSplitMode}
                          onChange={(e) =>
                            updateSettings({
                              activeMode: e.target.checked ? "game-lane" : "full-warp",
                            })
                          }
                          className="h-4 w-4 accent-cyan-500"
                        />
                      </label>

                      {[
                        {
                          key: "killSwitch" as const,
                          title: "Strict Kill-Switch",
                          desc: "Block outside traffic if the encrypted tunnel drops.",
                        },
                        {
                          key: "blockIpv6" as const,
                          title: "IPv6 Leak Protection",
                          desc: "Prevent unencrypted IPv6 fallback routes.",
                        },
                        {
                          key: "bridgeRouting" as const,
                          title: "Container Bridge Routing (Linux)",
                          desc: "Include local container bridges in strict tunnel mode.",
                        },
                      ].map((item) => (
                        <label
                          key={item.key}
                          className={`flex cursor-pointer items-center justify-between rounded-xl border p-3.5 ${cardStyle}`}
                        >
                          <div className="pr-4">
                            <p className="font-medium">{item.title}</p>
                            <p className={`mt-0.5 text-[11px] ${mutedText}`}>{item.desc}</p>
                          </div>
                          <input
                            type="checkbox"
                            checked={settings[item.key]}
                            onChange={(e) =>
                              updateSettings({ [item.key]: e.target.checked })
                            }
                            className="h-4 w-4 accent-cyan-500"
                          />
                        </label>
                      ))}

                      <div className={`rounded-xl border p-3.5 ${cardStyle}`}>
                        <p className="font-medium">Encrypted Tunnel DNS</p>
                        <input
                          value={settings.dnsServer}
                          onChange={(e) => updateSettings({ dnsServer: e.target.value })}
                          className={`mt-2 w-full rounded-lg border px-3 py-1.5 font-mono text-xs outline-none ${selectStyle}`}
                        />
                      </div>
                    </div>
                  )}

                  {settingsTab === "access" && (
                    <div className="space-y-3">
                      <p className={`text-[11px] ${mutedText}`}>
                        Import a tunnel configuration directly into the encrypted backend store. Keys and endpoints are never retained in the UI.
                      </p>
                      <div className="grid grid-cols-3 gap-2">
                        <input
                          value={importName}
                          onChange={(e) => setImportName(e.target.value)}
                          placeholder="Label (e.g. Singapore · Edge 03)"
                          className={`col-span-2 rounded-lg border px-3 py-1.5 outline-none ${selectStyle}`}
                        />
                        <input
                          value={importCode}
                          onChange={(e) => setImportCode(e.target.value.toUpperCase())}
                          placeholder="SG"
                          className={`rounded-lg border px-3 py-1.5 outline-none ${selectStyle}`}
                        />
                      </div>
                      <textarea
                        rows={4}
                        value={importRaw}
                        onChange={(e) => setImportRaw(e.target.value)}
                        placeholder="[Interface] ... [Peer] ..."
                        className={`w-full rounded-lg border p-2.5 font-mono text-[11px] outline-none ${selectStyle}`}
                      />
                      <div className="flex items-center justify-between">
                        <span className="text-[11px] text-cyan-500">{importNotice}</span>
                        <button
                          type="button"
                          onClick={handleImportConf}
                          className="inline-flex items-center gap-1.5 rounded-lg bg-sky-500 px-3.5 py-1.5 font-semibold text-white hover:bg-sky-400"
                        >
                          <FileUp className="h-3.5 w-3.5" /> Import to Backend
                        </button>
                      </div>
                    </div>
                  )}

                  {settingsTab === "logs" && (
                    <div className="space-y-2">
                      <div className="flex items-center justify-between">
                        <span className={`flex items-center gap-1.5 font-medium ${mutedText}`}>
                          <Terminal className="h-3.5 w-3.5" /> Service Output
                        </span>
                        <button
                          type="button"
                          onClick={async () => {
                            const res = await vpnApi.getDaemonLogs();
                            if (res.logs) setLogs(res.logs);
                          }}
                          className="text-sky-500 hover:underline"
                        >
                          Refresh
                        </button>
                      </div>
                      <div className={`h-80 overflow-y-auto rounded-xl border p-3 font-mono text-[11px] ${cardStyle}`}>
                        {logs.length === 0 ? "No daemon logs yet." : logs.map((l, i) => <div key={i}>{l}</div>)}
                      </div>
                    </div>
                  )}
                </div>
              </div>
            )}

            {nav === "about" && (
              <div className="flex flex-1 flex-col items-center overflow-y-auto p-6 text-center text-xs">
                <LaggingEmblem size={44} active={isConnected} isDark={isDark} />
                <h2 className="mt-2.5 text-base font-semibold">LaggingVPN</h2>
                <p className={`mt-1 max-w-xs ${mutedText}`}>
                  Cross-platform encrypted TCP & UDP tunnel client built with isolated backend routing.
                </p>
                <p className={`mt-2 font-mono text-[11px] ${mutedText}`}>
                  v{appVersion} · Windows & Linux
                </p>

                <div className={`mt-4 w-full max-w-[340px] rounded-2xl border p-3.5 text-left ${cardStyle}`}>
                  <p className="text-xs font-semibold">Framework edition</p>
                  <p className={`mt-1 text-[11px] ${mutedText}`}>Automatic updates are disabled. Import your own authorized VPN configuration.</p>
                </div>

              </div>
            )}

            {/* Mobile Portrait Bottom Navigation Bar (hidden on Desktop >= 640px) */}
            <nav
              className={`sm:hidden relative z-10 grid grid-cols-4 border-t py-1.5 ${
                isDark ? "border-white/10 bg-[#080d17]" : "border-sky-200/90 bg-[#dfeaf5]"
              }`}
            >
              {(
                [
                  { id: "home", icon: Globe, label: "Home" },
                  { id: "connectivity", icon: Network, label: "Stats" },
                  { id: "settings", icon: Settings, label: "Settings" },
                  { id: "about", icon: Info, label: "About" },
                ] as const
              ).map((item) => {
                const Icon = item.icon;
                const active = nav === item.id;
                return (
                  <button
                    key={item.id}
                    type="button"
                    onClick={() => setNav(item.id)}
                    className={`flex flex-col items-center gap-0.5 py-1 text-[10px] font-medium transition ${
                      active
                        ? isDark
                          ? "text-cyan-300"
                          : "text-sky-700"
                        : mutedText
                    }`}
                  >
                    <Icon className="h-4 w-4" />
                    <span>{item.label}</span>
                  </button>
                );
              })}
            </nav>
          </main>
        </div>
      </div>
    </div>
  );
}
