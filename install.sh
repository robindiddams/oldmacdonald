#!/usr/bin/env bash
# Install oldmacdonald on the gateway as a systemd service.
#
# Usage:
#   sudo ./install.sh                                  # build from source
#   sudo ./install.sh --binary ./oldmacdonald-linux-arm64
#   sudo ./install.sh --uninstall
#
# Options (environment variables in parentheses):
#   --prefix DIR    install prefix (PREFIX, default /usr/local)
#   --data-dir DIR  state directory (DATA_DIR, default /var/lib/oldmacdonald)
#   --user USER     service user (SERVICE_USER, default: invoking user)
#   --binary PATH   install a prebuilt binary instead of building
#   --no-systemd    install files only; don't create or start the service
#   --uninstall     stop the service and remove binary + unit (keeps data)
set -euo pipefail
cd "$(dirname "$0")"

PREFIX="${PREFIX:-/usr/local}"
DATA_DIR="${DATA_DIR:-/var/lib/oldmacdonald}"
SERVICE_USER="${SERVICE_USER:-}"
BINARY=""
NO_SYSTEMD=0
UNINSTALL=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --prefix)     PREFIX="$2"; shift 2 ;;
    --data-dir)   DATA_DIR="$2"; shift 2 ;;
    --user)       SERVICE_USER="$2"; shift 2 ;;
    --binary)     BINARY="$2"; shift 2 ;;
    --no-systemd) NO_SYSTEMD=1; shift ;;
    --uninstall)  UNINSTALL=1; shift ;;
    -h|--help)    sed -n '2,15p' "$0"; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done

SUDO=""
if [[ $EUID -ne 0 ]]; then
  command -v sudo >/dev/null || { echo "run as root or install sudo" >&2; exit 1; }
  SUDO="sudo"
fi

BIN_PATH="$PREFIX/bin/oldmacdonald"
UNIT_PATH="/etc/systemd/system/oldmacdonald.service"
has_systemd() { command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]]; }

if [[ $UNINSTALL -eq 1 ]]; then
  echo "==> stopping and removing oldmacdonald"
  if has_systemd; then
    $SUDO systemctl disable --now oldmacdonald 2>/dev/null || true
    $SUDO rm -f "$UNIT_PATH"
    $SUDO systemctl daemon-reload || true
  fi
  $SUDO rm -f "$BIN_PATH"
  echo "==> removed $BIN_PATH (data in $DATA_DIR was kept)"
  exit 0
fi

if [[ -z "$SERVICE_USER" ]]; then
  SERVICE_USER="${SUDO_USER:-$(id -un)}"
fi

if [[ -z "$BINARY" ]]; then
  command -v go >/dev/null || {
    echo "Go is required to build from source (or pass --binary PATH)." >&2
    exit 1
  }
  echo "==> building"
  go build -o oldmacdonald .
  BINARY="$PWD/oldmacdonald"
fi
[[ -f "$BINARY" ]] || { echo "binary not found: $BINARY" >&2; exit 1; }

echo "==> installing $BIN_PATH"
$SUDO install -D -m 0755 "$BINARY" "$BIN_PATH"

# Ports 53 and 80 need privilege; grant just that capability instead of
# running the service as root.
if command -v setcap >/dev/null 2>&1; then
  $SUDO setcap cap_net_bind_service=+ep "$BIN_PATH" || \
    echo "warning: setcap failed; the service may need to run as root" >&2
else
  echo "warning: setcap not found; the service may need to run as root" >&2
fi

echo "==> preparing $DATA_DIR (service user: $SERVICE_USER)"
$SUDO mkdir -p "$DATA_DIR"
$SUDO chown -R "$SERVICE_USER" "$DATA_DIR"

if has_systemd && [[ $NO_SYSTEMD -eq 0 ]]; then
  echo "==> installing systemd unit"
  $SUDO tee "$UNIT_PATH" >/dev/null <<EOF
[Unit]
Description=Old MacDonald gatekeeper gateway
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=$SERVICE_USER
WorkingDirectory=$DATA_DIR
ExecStart=$BIN_PATH serve --data-dir $DATA_DIR
Restart=always
RestartSec=2
AmbientCapabilities=CAP_NET_BIND_SERVICE
PrivateTmp=true
ProtectSystem=full
ProtectHome=true

[Install]
WantedBy=multi-user.target
EOF
  $SUDO systemctl daemon-reload
  $SUDO systemctl enable --now oldmacdonald
  sleep 1
  $SUDO systemctl --no-pager --full status oldmacdonald | head -8 || true
else
  cat <<EOF

systemd not detected (or --no-systemd given). Start the gateway manually:

  $BIN_PATH serve --data-dir $DATA_DIR

To bind ports 53/80 as this user, the binary needs cap_net_bind_service
(already set above if setcap was available).
EOF
fi

cat <<EOF

==> done. Next steps:
  1. Give the gateway and the legacy machine static IPs on the direct link
     (defaults assume gateway 10.0.0.1, client 10.0.0.2).
  2. On the client, open http://10.0.0.1/ and follow the control panel:
     install the root CA, then set HTTP + HTTPS proxy to 10.0.0.1:3128.
  3. Allow sites from http://10.0.0.1/config — everything is blocked until
     you allow it.
EOF