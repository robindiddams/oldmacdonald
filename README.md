# Old MacDonald

_i named my iMac 6,1 'donald' and then made this_

Old MacDonald is a MITM HTTPS proxy that gets vintage Macs (built for OS X
10.6) back on the modern internet. It speaks 2007 TLS to the Mac, modern TLS
to the rest of the world, and gives you a small web panel to see where your
traffic goes and decide what's allowed.

One static binary: DNS forwarder + explicit HTTP/HTTPS proxy + private CA +
control panel. No JavaScript, no emoji — your old browser will be fine.

## How it works

```
  iMac (10.0.0.2)              gateway (10.0.0.1)                internet
  +---------------+  ethernet  +---------------------------+      +--------+
  | Safari, etc.  |------------| DNS :53 (honest answers)  |      |        |
  | proxy :3128   |            | MITM proxy :3128          |------| modern |
  | trusts our CA |            | control panel :80         |      | TLS    |
  +---------------+            +---------------------------+      +--------+
```

## Features

- [x] MITM HTTPS proxy: legacy TLS to the Mac, modern TLS upstream, on-the-fly leaf certs
- [x] Truthful DNS forwarder with local names
- [x] Default-deny allowlist (host + subdomains); blocked HTTPS renders a real page in-tunnel
- [x] Private root CA: auto-generated, downloadable, RSA/SHA-256 for old trust stores
- [x] Web control panel: traffic log, allowlist, CA and proxy setup — no JS, no emoji
- [x] Server registry for local services
- [x] One-command installer + systemd unit

## Roadmap

- [ ] nftables egress wall on the gateway (closes the hardcoded-IP bypass)
- [ ] SSH proxy (deferred; different trust model than web PKI)
- [ ] Apple internet-side services, reverse engineered: iTunes, iChat, Apple Mail

## Install

On a Linux gateway (a Raspberry Pi is plenty):

```sh
git clone https://github.com/robindiddams/oldmacdonald.git
cd oldmacdonald
sudo ./install.sh
```

Then on the Mac:

1. Open `http://10.0.0.1/` and download the root CA.
2. Add it to the **System** keychain, open it, expand **Trust**, and set
   **Always Trust**.
3. Set both HTTP and HTTPS proxy to `10.0.0.1`, port `3128`.
4. Fully quit and reopen the browser. Allow the sites you need from
   `http://10.0.0.1/config`.

`install.sh --help` covers `--binary`, `--user`, `--data-dir`, `--no-systemd`,
and `--uninstall`. Architecture, flags, and legacy-TLS notes live in
[AGENTS.md](AGENTS.md).

## Security, briefly

This is a MITM proxy: it can read all proxied HTTPS. Install its CA only on
machines you own, and protect `<data-dir>/ca/rootCA.key`. The allowlist is
enforced at the proxy; for a hard boundary, firewall the client so it can
only reach the gateway.

## Development

```sh
gofmt -l .
go vet ./...
go build -o oldmacdonald .
./deploy.sh user@gateway-host    # or DEPLOY_HOST=user@gateway-host
```

MIT — see [LICENSE](LICENSE).