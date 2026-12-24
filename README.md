# LaggingVPN — Framework Edition
Windows/Linux VPN client framework written in Go, Wails v2, React and TypeScript, using a separate privileged sing-box TUN daemon.

## Architecture
- core: profile schema, routing and generated sing-box configurations.
- daemon: Windows service / Linux systemd, IPC, tunnel lifecycle.
- desktop: Wails GUI, user-imported profiles, protected Windows profile storage and atomic writes.
- scripts: local build and packaging.

## Security boundary
This source-only portfolio candidate starts with **zero configured nodes**. No real endpoint, client access key, signing private key, payment QR, live state, or release artifact is included. Automatic update checks and installation are disabled at both the desktop UI and backend. No operational update feed is configured. The source retains the manifest signature and download validation implementation for review; it is not connected to a public release feed by this candidate. No claim of a production service or independent security audit.

## Development
Use Go, Node/npm and Wails v2 with versions supported by the dependencies. From the project root:
```sh
cd desktop/frontend
npm ci
npm run build
cd ../../
cd core
go test ./...
cd ../daemon
go test ./...
cd ../desktop
go test ./...
```
Install sing-box/Wintun from their authorized distribution sources when building an installer; no bundled binaries are included. Use a disposable environment for privileged service or VPN integration testing. For Windows packaging, see scripts/build-windows.ps1 (NSIS and required runtime binaries are prerequisites). For Linux packaging, see scripts/build-linux.sh.

## Status
0.3.3 framework QA candidate from the local source after the profile preservation fix. Stable installed 0.3.2 and commercial source are separate. No public release or upgrade test is implied. Source is published for portfolio review; no additional license to redistribute the author’s code is granted. Third-party dependencies remain subject to their respective licenses.
