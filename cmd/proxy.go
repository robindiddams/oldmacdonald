package cmd

import (
	"bufio"
	"crypto"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------------------
// Traffic log (shown on the farmhouse)
// ---------------------------------------------------------------------------

type trafficEntry struct {
	Time   time.Time
	Client string
	Method string
	Host   string
	Path   string
	Status int
	Bytes  int64
	Err    string
}

type trafficLog struct {
	mu      sync.Mutex
	entries []trafficEntry
}

const maxLogEntries = 500

var tlog = &trafficLog{}

func (t *trafficLog) add(e trafficEntry) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.entries = append(t.entries, e)
	if len(t.entries) > maxLogEntries {
		t.entries = t.entries[len(t.entries)-maxLogEntries:]
	}
}

func (t *trafficLog) recent(n int) []trafficEntry {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.entries) < n {
		n = len(t.entries)
	}
	out := make([]trafficEntry, n)
	// newest first
	copy(out, t.entries[len(t.entries)-n:])
	return out
}

// ---------------------------------------------------------------------------
// On-the-fly leaf certificates
// ---------------------------------------------------------------------------

type leafCache struct {
	mu     sync.Mutex
	ca     *rootCA
	leaves map[string]*tls.Certificate
}

func (lc *leafCache) get(hostname string) (*tls.Certificate, error) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	if c, ok := lc.leaves[hostname]; ok {
		return c, nil
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 63))
	if err != nil {
		return nil, err
	}
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: hostname, Organization: []string{"Old MacDonald's Farm"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(0, 1, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if ip := net.ParseIP(hostname); ip != nil {
		tmpl.IPAddresses = []net.IP{ip}
	} else {
		tmpl.DNSNames = []string{hostname}
	}

	signer, ok := lc.ca.tlsCert.PrivateKey.(crypto.Signer)
	if !ok {
		return nil, fmt.Errorf("CA key is not a signer")
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, lc.ca.parent, signer.Public(), signer)
	if err != nil {
		return nil, fmt.Errorf("sign leaf for %s: %w", hostname, err)
	}
	cert := &tls.Certificate{
		Certificate: [][]byte{der, lc.ca.tlsCert.Certificate[0]},
		PrivateKey:  lc.ca.tlsCert.PrivateKey,
	}
	lc.leaves[hostname] = cert
	log.Printf("[ca] signed leaf for %s", hostname)
	return cert, nil
}

// ---------------------------------------------------------------------------
// The proxy
// ---------------------------------------------------------------------------

// Legacy cipher set + TLS 1.0 floor so a 2007 TLS stack can talk to us.
var legacyTLS = &tls.Config{
	MinVersion: tls.VersionTLS10,
	MaxVersion: tls.VersionTLS12,
}

type proxy struct {
	leaf      *leafCache
	policy    *policy
	transport *http.Transport
}

func newProxy(ca *rootCA, pol *policy) *proxy {
	return &proxy{
		leaf:   &leafCache{ca: ca, leaves: map[string]*tls.Certificate{}},
		policy: pol,
		transport: &http.Transport{
			DisableKeepAlives: true,
			Proxy:             nil,
		},
	}
}

func serveProxy(addr string, ca *rootCA, pol *policy) error {
	p := newProxy(ca, pol)
	srv := &http.Server{
		Addr:    addr,
		Handler: http.HandlerFunc(p.handleHTTP),
		// Squelch default logging; we do our own.
		ErrorLog: log.New(discardWriter{}, "", 0),
	}
	log.Printf("[proxy] MITM proxy listening on %s", addr)
	return srv.ListenAndServe()
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }

func (p *proxy) handleHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		p.handleConnect(w, r)
		return
	}
	// Farm names are ours — never leave the farm. Serve the farmhouse directly.
	hostOnly := r.URL.Host
	if h, _, err := net.SplitHostPort(r.URL.Host); err == nil {
		hostOnly = h
	}
	last := strings.ToLower(hostOnly)
	last = strings.TrimSuffix(last, ".")
	if _, isFarm := farmRecords[last+"."]; isFarm {
		if r.URL.Path == "/" {
			log.Printf("[http] %s %s %s (local, via proxy)", r.RemoteAddr, r.Method, r.URL.Host)
			fmt.Fprint(w, farmhousePage(tlog.recent(25), p.policy.list()))
			return
		}
		// Farm subpaths (/allow, /deny, /ca.crt): hand to the local HTTP server.
		r.URL.Scheme = "http"
		r.URL.Host = farmHTTPAddr
		r.RequestURI = ""
		resp, err := p.transport.RoundTrip(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		copyHeaderAndClose(w, resp)
		return
	}

	// The fence: default deny.
	if !p.policy.allows(r.URL.Host) {
		log.Printf("[policy] BLOCKED %s %s", r.Method, r.URL.Host)
		tlog.add(trafficEntry{Time: time.Now(), Client: r.RemoteAddr, Method: r.Method, Host: r.URL.Host, Path: r.URL.Path, Status: 403, Err: "blocked"})
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, blockedPage(r.URL.Host))
		return
	}

	// Plain-HTTP proxy request (absolute URI). Forward honestly.
	entry := trafficEntry{
		Time:   time.Now(),
		Client: r.RemoteAddr,
		Method: r.Method,
		Host:   r.URL.Host,
		Path:   r.URL.Path,
	}
	resp, err := p.transport.RoundTrip(r)
	if err != nil {
		entry.Err = err.Error()
		tlog.add(entry)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	entry.Status = resp.StatusCode
	copyHeaderAndClose(w, resp)
	tlog.add(entry)
}

// handleConnect terminates the client's TLS with a forged leaf, then relays
// the inner HTTP requests upstream over real TLS.
func (p *proxy) handleConnect(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	hostname := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		hostname = h
	}

	// The fence: default deny. Still MITM the tunnel so the client's browser
	// renders the fence page itself (over TLS) instead of a proxy error.
	fenced := !p.policy.allows(hostname)
	if fenced {
		log.Printf("[policy] BLOCKED CONNECT %s (serving fence page in-tunnel)", hostname)
		tlog.add(trafficEntry{Time: time.Now(), Client: r.RemoteAddr, Method: "CONNECT", Host: hostname, Status: 403, Err: "blocked"})
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijack unsupported", http.StatusInternalServerError)
		return
	}
	client, _, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer client.Close()

	client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	tlog.add(trafficEntry{Time: time.Now(), Client: r.RemoteAddr, Method: "CONNECT", Host: hostname})

	leaf, err := p.leaf.get(hostname)
	if err != nil {
		log.Printf("[proxy] %v", err)
		return
	}
	cfg := legacyTLS.Clone()
	cfg.Certificates = []tls.Certificate{*leaf}
	tlsConn := tls.Server(client, cfg)
	if err := tlsConn.Handshake(); err != nil {
		log.Printf("[proxy] %s: client TLS handshake failed: %v", hostname, err)
		return
	}

	// Keep-alive loop: many requests may arrive on one CONNECT tunnel.
	tbr := bufio.NewReader(tlsConn)
	for {
		req, err := http.ReadRequest(tbr)
		if err != nil {
			return
		}

		// Fenced tunnel: render the fence page in the browser, over TLS.
		if fenced {
			body := blockedPage(hostname)
			fmt.Fprintf(tlsConn,
				"HTTP/1.1 403 Forbidden\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
				len(body), body)
			return
		}

		req.URL.Scheme = "https"
		req.URL.Host = host
		req.RequestURI = ""

		entry := trafficEntry{
			Time:   time.Now(),
			Client: r.RemoteAddr,
			Method: req.Method,
			Host:   host,
			Path:   req.URL.Path,
		}
		resp, err := p.transport.RoundTrip(req)
		if err != nil {
			entry.Err = err.Error()
			tlog.add(entry)
			fmt.Fprintf(tlsConn, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			return
		}
		entry.Status = resp.StatusCode
		entry.Bytes = resp.ContentLength
		tlog.add(entry)
		log.Printf("[proxy] %s %s %s -> %d", req.Method, host, req.URL.Path, resp.StatusCode)

		resp.Close = true
		bw := bufio.NewWriter(tlsConn)
		if err := resp.Write(bw); err != nil {
			return
		}
		bw.Flush()
		resp.Body.Close()
		if resp.Close {
			return
		}
	}
}

func copyHeaderAndClose(w http.ResponseWriter, resp *http.Response) {
	defer resp.Body.Close()
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
