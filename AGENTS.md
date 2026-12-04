# AGENTS.md — project notes

## What this is

A Go/cobra CLI (`oldmacdonald`) that restores internet access for a legacy
machine — originally an iMac 6,1 running OS X 10.6 Snow Leopard. It runs on a
small Linux box (a Raspberry Pi works well) connected directly to the legacy
machine over a point-to-point ethernet link, and acts as a **MITM HTTPS
proxy**: legacy-compatible TLS on the client side, modern TLS upstream, with
a truthful DNS forwarder and a web control panel. A default-deny allowlist is
available for when you want the old machine fenced in.

Everything runs as **one binary** with cobra subcommands.

## Network topology (example)

| Host | Address | Role |
|---|---|---|
| Legacy machine (en0) | `10.0.0.2` | the "protected" machine, static IP |
| Gateway (eth0) | `10.0.0.1` | gateway, static IP |
| Gateway (wlan0/other) | LAN address | second leg to the real LAN/internet |

- The gateway hostname on the LAN is up to you; nothing in the code depends
  on it.
- DNS design decisions (don't regress):
  - DNS **always answers truthfully** — never NXDOMAIN as a blocking trick
    (apps fall back to hardcoded IPs when lied to).
  - Blocking happens at the **proxy** (content level), not DNS.
  - DNS answers local names from a `farmRecords` map (gateway and client
    names). Everything else forwards upstream.

## Architecture (cmd/)

- `root.go` — cobra root + `Execute()`
- `serve.go` — `oldmacdonald serve`: runs DNS + HTTP + proxy as one process.
  Flags: `--dns-addr`, `--http-addr`, `--proxy-addr`, `--data-dir`,
  `--upstream`. Defaults bind the point-to-point gateway address.
- `dns.go` — truthful forwarding resolver (github.com/miekg/dns), local
  names answered from the `farmRecords` map.
- `http.go` — web server. Routes: `/` (portal homepage), `/config` (control
  panel), `/servers` (+ `/servers/add`, `/servers/remove`; registry persisted
  to `<data-dir>/servers.json`), `/ca.crt` (CA download,
  `application/x-x509-ca-cert`), `/allow?host=…`, `/deny?host=…` (policy
  management, redirect to `/config`).
- `farmhouse.go` — the 2007-style config panel (server-rendered, NO
  JavaScript, no emoji — Snow Leopard can't render emoji). Shows status,
  CA download, proxy setup instructions, access-control list with add/remove
  form, and the last 25 traffic entries.
- `home.go` — the `/` portal page with CSS-drawn server-rack icon.
- `servers.go` / `serverspage.go` — server registry (address book only; it
  does NOT start/stop anything) + its page. Stored in `servers.json`.
- FTP is NOT part of this binary: an optional vsftpd (or any FTP server) can
  run as a separate service on the gateway, anonymous-only, bound to the
  point-to-point address. Kept separate so it can move off the gateway later;
  the Servers page just records its address.
- `proxy.go` — **explicit MITM HTTPS proxy**:
  - Plain HTTP: forwards honestly (absolute-URI requests).
  - CONNECT: hijacks, forges a leaf cert for the hostname (no SNI reliance —
    old clients may not send SNI), TLS handshake with a legacy-compatible
    config (TLS 1.0 floor, legacy ciphers; upstream side stays modern), then
    parses inner HTTP requests and relays upstream over real TLS. Keep-alive
    loop per tunnel.
  - Local names: requests are routed to the local HTTP server
    (`farmHTTPAddr`, set from `--http-addr`) so panel actions work through
    the proxy.
  - Fence: default-deny allowlist check on BOTH paths. Blocked HTTPS is
    served **in-tunnel** (forged cert + 403 fence page over TLS) so old
    browsers render a real page, not a TLS error. Don't send
    `200 Connection Established` before a policy rejection.
- `ca.go` — root CA: RSA 2048 / SHA-256 (old-client-safe: no EC), 10yr.
  `ensureCA` auto-creates on first `serve`. Loaded via `loadRootCA`.
- `policy.go` — default-deny allowlist, persisted to `<data-dir>/policy.json`.
  An entry allows the host AND all subdomains. `normHost` strips port/trailing
  dot; lowercase everywhere.
- `blocked.go` — the red "blocked" page with a link to the control panel.
- `deploy.sh` — vet + native build + linux/arm64 build + scp to a gateway
  host + restart the systemd service. Takes the target as an argument or
  `$DEPLOY_HOST`.
- `install.sh` — build + install the binary, capabilities, data dir, and a
  systemd unit on the gateway itself.

## Deployment

- Binary: `/usr/local/bin/oldmacdonald` (needs
  `cap_net_bind_service` for ports 53/80 — install.sh/deploy.sh set it).
- systemd unit: `oldmacdonald.service` (runs
  `serve --data-dir /var/lib/oldmacdonald`, restarts always).
- Data: `/var/lib/oldmacdonald/` — `ca/rootCA.{crt,key}`, `policy.json`,
  `servers.json`.
- Build on a dev machine: native + `GOOS=linux GOARCH=arm64`.

## Legacy-client constraints (remember these)

- No emoji in HTML; keep the 2007 aesthetic (Verdana, outset borders, tables).
- TLS: client side must allow TLS 1.0 + RSA/AES-CBC (Go: MinVersion
  VersionTLS10, MaxVersion VersionTLS12). No EC certs.
- The CA must be installed in the client's system trust store (on OS X:
  System keychain, trusted "Always Trust", browser fully quit afterwards).
- Old macOS honors system-wide proxy settings (CFNetwork apps: Safari,
  iTunes, etc.). HTTP and HTTPS both point at the gateway proxy port; the
  same port is correct (CONNECT vs absolute-URI distinguishes them).
- Applying network settings on old macOS bounces the ethernet link briefly —
  not a crash. A sleeping client also shows `NO-CARRIER` on the gateway.
- Old Safari doesn't render error bodies for failed CONNECTs — hence the
  in-tunnel fence page approach.

## Operational notes / debugging

- Live logs: `journalctl -u oldmacdonald -f` on the gateway.
- Log prefixes: `[dns]` queries, `[proxy]` inner requests + leaf signing,
  `[policy]` BLOCKED/allowed/denied, `[http]` panel hits, `[ca]`.
- When a site misbehaves: check the traffic log for the real hostnames it
  pulls from; allow each (subdomains cover CDNs).
- Known quirk: TLS teardown can be noisy (curl exit 56); harmless unless a
  client complains.

## Roadmap

- **nftables walls** on the gateway: the client may only reach the gateway on
  53/80/3128; default-drop forwarding — closes the hardcoded-IP bypass.
- **SSH proxy** (deliberately deferred; different trust model than web PKI).
- **Apple internet-side services**, reverse engineered: iTunes, iChat,
  Apple Mail.
- Panel niceties: per-host notes/rules, path rules, log search.

## Conventions

- Go 1.27, module `github.com/robindiddams/oldmacdonald`.
- Only runtime deps beyond stdlib: `github.com/miekg/dns`,
  `github.com/spf13/cobra` (+ their x/net deps).
- Keep everything in `cmd/` package for now; split packages only when it
  starts to hurt.
- Commit after each working milestone/fix; deploy.sh after committing.