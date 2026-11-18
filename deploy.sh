#!/usr/bin/env bash
# Build for the Pi and deploy over SSH. Always test from local first, but this
# guarantees the deployed binary matches the source in this tree.
set -euo pipefail
cd "$(dirname "$0")"

echo "==> vet + build (native)"
go vet ./...
go build -o oldmacdonald .

echo "==> build (linux/arm64)"
GOOS=linux GOARCH=arm64 go build -o oldmacdonald-linux-arm64 .

echo "==> deploy to gateway.example"
scp -q oldmacdonald-linux-arm64 gateway.example:~/
ssh gateway.example 'sudo mv ~/oldmacdonald-linux-arm64 /usr/local/bin/oldmacdonald \
  && sudo chmod +x /usr/local/bin/oldmacdonald \
  && sudo setcap cap_net_bind_service=+ep /usr/local/bin/oldmacdonald \
  && sudo systemctl restart oldmacdonald && sleep 2 \
  && systemctl is-active oldmacdonald'

echo "==> done. service is active."
