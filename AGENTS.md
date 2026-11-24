# AGENTS.md — Old MacDonald

## What this is

A Go/cobra CLI (`oldmacdonald`) that runs a **gatekeeper gateway** for an
iMac 6,1 running OS X 10.6 Snow Leopard. The gateway runs on a Raspberry Pi 4
(2GB) ethernet-jacked directly to the iMac (point-to-point link). The goal is
NOT to make the iMac work on the modern internet — it's to make it compatible
with the rest of the local network: **block almost all outbound traffic, let
through only what's allowed**, with the owner in control from a web control
panel.

Everything runs as **one binary** with cobra subcommands.

## Network topology

| Host | Address | Role |
|---|---|---|
| iMac (Snow Leopard, en0) | `10.0.0.2` | the "protected" machine, static IP |
| Raspberry Pi (eth0) | `10.0.0.1` | gateway, static IP via netplan |
| Raspberry Pi (wlan0) | `192.0.2.10` | Pi's second leg to the real LAN/internet |

- Pi hostname is `imac` / `gateway.example` on the LAN (confusing but intentional).
- SSH to the Pi: `ssh gateway.example` (sudo available).
- DNS design decisions (agreed, don't regress):
  - DNS **always answers truthfully** — never NXDOMAIN as a blocking trick
    (apps fall back to hardcoded IPs when lied to).
  - Blocking happens at the **proxy** (content level), not DNS.
  - DNS answers farm names locally: `oldmacdonald`, `farmhouse` → 10.0.0.1,
    `imac` → 10.0.0.2. Everything else forwards upstream.

## Architecture (cmd/)

- `root.go` — cobra root + `Execute()`
- `serve.go` — `oldmacdonald serve`: runs DNS + HTTP + proxy as one process.
  Flags: `--dns-addr` (10.0.0.1:53), `--http-addr` (10.0.0.1:80),
  `--proxy-addr` (10.0.0.1:3128), `--data-dir`, `--upstream`.
- `dns.go` — truthful forwarding resolver (github.com/miekg/dns), farm names
  answered locally from `farmRecords` map.
- `http.go` — farmhouse web server. Routes: `/` (portal homepage with link
  cards to `/servers` and `/config`), `/config` (the control panel),
  `/servers` (+ `/servers/add`, `/servers/remove`; registry persisted to
  `<data-dir>/servers.json`), `/ca.crt` (CA download,
  `application/x-x509-ca-cert`), `/allow?host=…`, `/deny?host=…` (policy
  management, redirect to `/config`).
- `farmhouse.go` — the 2007-style config panel (server-rendered, NO
  JavaScript, no emoji — Snow Leopard can't render emoji). Shows status,
  CA download, proxy setup instructions, access-control list with add/remove
  form, and the last 25 traffic entries. Now lives at `/config`.
- `home.go` — the `/` portal page with CSS-drawn server-rack icon.
- `servers.go` / `serverspage.go` — server registry (address book only; it
  does NOT start/stop anything) + its page. Stored in `servers.json`.
- FTP is NOT part of this binary: the Pi runs **vsftpd** as a separate
  systemd service (`/etc/vsftpd.conf`), anonymous-only, `listen_address=10.0.0.1`
  (fence side only), `anon_root=/srv/ftp` with writable `/srv/ftp/pub`,
  PASV ports 50000-50100, `pasv_address=10.0.0.1`. Kept separate so FTP can
  be moved off the Pi later; the Servers page just records its address.
- `proxy.go` — **explicit MITM HTTPS proxy** on :3128:
  - Plain HTTP: forwards honestly (absolute-URI requests).
  - CONNECT: hijacks, forges a leaf cert for the hostname (no SNI reliance —
    Snow Leopard may not send SNI), TLS handshake with 2007-compatible config
    (TLS 1.0 floor, legacy ciphers; upstream side stays modern), then parses
    inner HTTP requests and relays upstream over real TLS. Keep-alive loop
    per tunnel.
  - Farm names: `/` served directly, **subpaths forwarded to the local HTTP
    server** (`farmHTTPAddr`, set from `--http-addr`) so panel actions work
    through the proxy. This was a real bug once — keep the routing.
  - Fence: default-deny allowlist check on BOTH paths. Blocked HTTPS is
    served **in-tunnel** (forged cert + 403 fence page over TLS) so Safari
    renders a real page, not a TLS error. Don't send `200 Connection
    Established` before a policy rejection.
- `ca.go` — root CA: RSA 2048 / SHA-256 (Snow Leopard-safe: no EC), 10yr.
  `ensureCA` auto-creates on first `serve`. Loaded via `loadRootCA`.
- `policy.go` — default-deny allowlist, persisted to `<data-dir>/policy.json`.
  An entry allows the host AND all subdomains. `normHost` strips port/trailing
  dot; lowercase everywhere.
- `blocked.go` — the red "Blocked at the fence" page with link to farmhouse.
- `deploy.sh` — vet + native build + linux/arm64 build + scp to Pi + restart
  systemd service. **Always deploy via deploy.sh** — a stale arm64 binary once
  silently disabled the fence.

## Deployment (Pi)

- Binary: `/usr/local/bin/oldmacdonald` (needs
  `setcap cap_net_bind_service=+ep` for ports 53/80 — deploy.sh does it).
- systemd unit: `/etc/systemd/system/oldmacdonald.service` (runs
  `serve --data-dir /var/lib/oldmacdonald --upstream 1.1.1.1`, restarts
  always). Fix the `User=` line to the actual SSH user, not `pi`.
- Data: `/var/lib/oldmacdonald/` — `ca/rootCA.{crt,key}`, `policy.json`,
  `servers.json`.
- Build on dev machine: native + `GOOS=linux GOARCH=arm64`.

## Snow Leopard constraints (remember these)

- No emoji in HTML; keep the 2007 aesthetic (Verdana, outset borders, tables).
- TLS: client side must allow TLS 1.0 + RSA/AES-CBC (Go: MinVersion
  VersionTLS10, MaxVersion VersionTLS12). No EC certs.
- CA must be in the **System** keychain, trusted "Always Trust", Safari
  fully quit after install.
- The iMac honors system-wide proxy settings (CFNetwork apps: Safari,
  iTunes, etc.). Proxy configured on iMac: 10.0.0.1:3128 for both HTTP and
  HTTPS. Same port is correct (CONNECT vs absolute-URI distinguishes).
- Applying network settings on the iMac bounces the ethernet link for ~5s —
  not a crash. iMac may also be asleep — `NO-CARRIER` on eth0 often just
  means the Mac is asleep.
- Safari doesn't render error bodies for failed CONNECTs — hence the
  in-tunnel fence page approach.

## Operational notes / debugging

- Live logs: `ssh gateway.example 'journalctl -u oldmacdonald -f --no-pager'`
- Log prefixes: `[dns]` queries, `[proxy]` inner requests + leaf signing,
  `[policy]` BLOCKED/allowed/denied, `[http]` farmhouse hits, `[ca]`.
- When a site misbehaves: check traffic log for the real hostnames it pulls
  from; allow each (subdomains cover CDNs).
- Fun known quirk: TLS teardown can be noisy (curl exit 56); harmless unless
  a client complains.

## Current state (milestones done)

1. ✅ Point-to-point link (static IPs, both sides)
2. ✅ DNS forwarder + farmhouse at http://oldmacdonald/
3. ✅ CA generation + manual install on iMac (done, trusted)
4. ✅ MITM HTTPS proxy + traffic log on farmhouse
5. ✅ Default-deny fence + panel management

## Roadmap (not started)

- **nftables walls** on the Pi: iMac may only reach 10.0.0.1 on 53/80/3128;
  default-drop forwarding — closes the hardcoded-IP bypass. eBPF was
  considered and rejected as overkill; nftables policy only.
- **SSH proxy** (deliberately deferred; different trust model than web PKI).
- Farmhouse niceties: per-host notes/rules, path rules, log search.

## Conventions

- Go 1.27, module `github.com/robindiddams/oldmacdonald`.
- Only runtime dep beyond stdlib: `github.com/miekg/dns` (+ its x/net deps).
- Keep everything in `cmd/` package for now; split packages only when it
  starts to hurt.
- Commit after each working milestone/fix; deploy.sh after committing.
