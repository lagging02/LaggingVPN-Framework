#!/usr/bin/env bash
set -euo pipefail

if [[ $EUID -ne 0 ]]; then
  echo "Run as root: sudo $0 /path/to/lagging-vpnd"
  exit 1
fi

BIN_PATH="${1:-/usr/local/bin/lagging-vpnd}"
if [[ ! -x "$BIN_PATH" ]]; then
  echo "Binary not executable: $BIN_PATH"
  exit 1
fi

groupadd -f laggingvpn

cat <<EOF >/etc/systemd/system/lagging-vpnd.service
[Unit]
Description=LaggingVPN Privileged Tunnel Daemon
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$BIN_PATH serve
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now lagging-vpnd.service
systemctl status lagging-vpnd.service --no-pager
echo "Note: add desktop user to group 'laggingvpn' for IPC access: sudo usermod -aG laggingvpn \$SUDO_USER"
