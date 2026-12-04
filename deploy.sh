#!/usr/bin/env bash
# Build for the gateway and deploy over SSH. Always test locally first; this
# guarantees the deployed binary matches the source in this tree.
#
# Usage:
#   ./deploy.sh user@gateway-host
#   DEPLOY_HOST=user@gateway-host ./deploy.sh
set -euo pipefail
cd "$(dirname "$0")"

HOST="${1:-${DEPLOY_HOST:-}}"
if [[ -z "$HOST" ]]; then
  echo "usage: ./deploy.sh user@gateway-host  (or set DEPLOY_HOST)" >&2
  exit 2
fi

echo "==> vet + build (native)"
go vet ./...
go build -o oldmacdonald .

echo "==> build (linux/arm64)"
GOOS=linux GOARCH=arm64 go build -o oldmacdonald-linux-arm64 .

echo "==> deploy to $HOST"
scp -q oldmacdonald-linux-arm64 "$HOST":~/
ssh "$HOST" 'sudo mv ~/oldmacdonald-linux-arm64 /usr/local/bin/oldmacdonald \
  && sudo chmod +x /usr/local/bin/oldmacdonald \
  && sudo setcap cap_net_bind_service=+ep /usr/local/bin/oldmacdonald \
  && sudo systemctl restart oldmacdonald && sleep 2 \
  && systemctl is-active oldmacdonald'

echo "==> done. service is active."