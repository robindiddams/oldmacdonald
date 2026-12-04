# Old MacDonald

A default-deny gatekeeper gateway for legacy machines.

Old MacDonald gives an old computer a small, tightly fenced path to the
network. It was built for an iMac running OS X 10.6 Snow Leopard, but the idea
works for anything that can set an HTTP/HTTPS proxy and trust a custom root
certificate. One static binary provides:

- a **truthful DNS forwarder** (it never lies; blocking happens elsewhere),
- an **explicit HTTP/HTTPS proxy** with a default-deny, per-host allowlist,
- **on-the-fly TLS interception** using a private root CA, with a
  legacy-compatible client side (TLS 1.0+, RSA/SHA-256) and a modern upstream
  side,
- a **2007-style web control panel** (server-rendered, no JavaScript) for the
  allowlist, traffic log, CA download, and proxy setup,
- a small **server registry** for services on the local network.

## Why

Old machines can't safely use the modern internet, and "just firewall it"
breaks the things you actually want (software updates, a few websites, a file
server). Old MacDonald inverts the usual model:

- DNS always resolves honestly, so applications don't fall back to hardcoded
  IPs when they get a fake answer.
- The proxy denies everything by default. You allow `example.com` and its
  subdomains; everything else gets a readable block page.
- HTTPS is intercepted so the allowlist works on encrypted traffic too. Old
  clients get a TLS stack they can speak; the gateway talks modern TLS
  upstream.
- Blocked HTTPS requests are answered *inside* the tunnel, so even old
  browsers show a real page instead of a certificate/connection error.

## Topology

```
  legacy machine (10.0.0.2)         gateway (10.0.0.1)              upstream
  +---------------------+  ethernet +-------------------------+     +--------+
  | HTTP/HTTPS proxy:   |-----------| DNS forwarder      :53   |     | router |
  |   10.0.0.1:3128     |           | control panel      :80   |-----|   /    |
  | trusts gateway CA   |           | MITM proxy         :3128 |     | internet|
  +---------------------+           +-------------------------+     +--------+
```

The addresses are defaults, not requirements — set the `--*-addr` flags to
match your network. The gateway needs a second interface (or any route) to
the upstream network.

## Requirements

- A Linux gateway (a Raspberry Pi is plenty). `install.sh` targets systemd.
- Go 1.27+ to build from source, or a prebuilt binary via
  `install.sh --binary`.
- Permission to bind ports 53 and 80 (the installer grants
  `cap_net_bind_service` so the service doesn't need to run as root).
- A client that can configure HTTP and HTTPS proxies and trust a root CA.
  Tested with OS X 10.6 Snow Leopard; other systems work with equivalent
  settings.

## Install

On the gateway:

```sh
git clone https://github.com/robindiddams/oldmacdonald.git
cd oldmacdonald
sudo ./install.sh
```

This builds the binary, installs it to `/usr/local/bin`, grants the
low-port capability, creates `/var/lib/oldmacdonald`, installs a systemd
unit, and starts the service.

Useful variations:

```sh
sudo ./install.sh --binary ./oldmacdonald-linux-arm64  # prebuilt binary
sudo ./install.sh --user gateway --data-dir /srv/oldmacdonald
sudo ./install.sh --no-systemd                         # files only
sudo ./install.sh --uninstall                          # keeps data dir
```

Cross-build a binary for a 64-bit ARM gateway from another machine:

```sh
GOOS=linux GOARCH=arm64 go build -o oldmacdonald-linux-arm64 .
```

### Manual install

```sh
go build -o oldmacdonald .
sudo install -m 0755 oldmacdonald /usr/local/bin/oldmacdonald
sudo setcap cap_net_bind_service=+ep /usr/local/bin/oldmacdonald
sudo mkdir -p /var/lib/oldmacdonald
oldmacdonald serve --data-dir /var/lib/oldmacdonald
```

`serve` flags:

| Flag | Default | Meaning |
|---|---|---|
| `--dns-addr` | `10.0.0.1:53` | DNS listen address |
| `--http-addr` | `10.0.0.1:80` | control panel listen address |
| `--proxy-addr` | `10.0.0.1:3128` | explicit proxy listen address |
| `--data-dir` | `data` | CA, policy, and registry storage |
| `--upstream` | system resolv.conf | comma-separated upstream DNS servers |

The CA is generated automatically on first run.

## Client setup

1. Give the client and gateway static IPs on the direct link (defaults:
   client `10.0.0.2`, gateway `10.0.0.1`).
2. On the client, browse to `http://10.0.0.1/` (or the gateway's address).
3. Download the root CA from the control panel and add it to the system
   trust store. On OS X 10.6: open the downloaded certificate, add it to the
   **System** keychain, open it, expand **Trust**, and set it to
   **Always Trust**.
4. Set both the HTTP and HTTPS proxy to `10.0.0.1`, port `3128`.
5. Fully quit and reopen the browser. Then allow the sites you need from
   `http://10.0.0.1/config`.

Allowing `example.com` also allows all of its subdomains. Changes take effect
immediately and persist in `<data-dir>/policy.json`.

## Security model and limitations

- **This is a MITM proxy.** It can read all proxied HTTPS traffic. Install
  its CA only on machines you own, and protect `<data-dir>/ca/rootCA.key`.
- **Default deny, but proxy-only.** A client that ignores proxy settings can
  still try direct connections. For a hard boundary, restrict the client's
  forwarding at the gateway (nftables) so it can only reach the gateway's
  DNS, HTTP, and proxy ports. That is on the roadmap.
- **DNS is not the security boundary.** It resolves honestly by design.
  Policy is enforced on the HTTP/HTTPS proxy.
- The traffic log is in-memory (last 500 entries) and is shown on the control
  panel; it is not persisted.

## Troubleshooting

- Logs: `journalctl -u oldmacdonald -f` (prefixes: `[dns]`, `[proxy]`,
  `[policy]`, `[http]`, `[ca]`).
- A site loads partially: check the traffic log for the hostnames it pulls
  from and allow them (allowing a parent domain covers its subdomains).
- Certificate warnings: re-check that the CA is in the **System** keychain,
  set to **Always Trust**, and that the browser was fully restarted.
- `NO-CARRIER` on the gateway's ethernet port usually just means the client
  is asleep.

## Development

```sh
gofmt -l .
go vet ./...
go build -o oldmacdonald .
```

`deploy.sh` builds for linux/arm64 and installs over SSH:

```sh
./deploy.sh user@gateway-host        # or: DEPLOY_HOST=user@gateway-host ./deploy.sh
```

Project conventions and architecture notes for contributors (and coding
agents) live in [AGENTS.md](AGENTS.md).

## License

MIT — see [LICENSE](LICENSE).