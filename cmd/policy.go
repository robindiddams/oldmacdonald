package cmd

import (
	"encoding/json"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
)

// policy is the farm's fence: default deny, explicit allow.
// An entry allows its exact host and all subdomains.
type policy struct {
	mu      sync.Mutex
	Allowed map[string]bool `json:"allowed"`
	path    string
}

func loadPolicy(dataDir string) *policy {
	p := &policy{Allowed: map[string]bool{}, path: dataDir + "/policy.json"}
	b, err := os.ReadFile(p.path)
	if err == nil {
		_ = json.Unmarshal(b, p)
	}
	if p.Allowed == nil {
		p.Allowed = map[string]bool{}
	}
	return p
}

func (p *policy) save() {
	b, _ := json.MarshalIndent(p, "", "  ")
	_ = os.WriteFile(p.path, b, 0o644)
}

// normalize: lowercase, strip port and trailing dot.
func normHost(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

// allows reports whether host (and subdomains of any entry) may pass.
func (p *policy) allows(host string) bool {
	host = normHost(host)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Allowed[host] {
		return true
	}
	// walk parent domains: www.apple.com -> apple.com
	for {
		i := strings.Index(host, ".")
		if i < 0 {
			return false
		}
		host = host[i+1:]
		if p.Allowed[host] {
			return true
		}
	}
}

func (p *policy) add(host string) {
	host = normHost(host)
	if host == "" {
		return
	}
	p.mu.Lock()
	p.Allowed[host] = true
	p.mu.Unlock()
	p.save()
}

func (p *policy) remove(host string) {
	host = normHost(host)
	p.mu.Lock()
	delete(p.Allowed, host)
	p.mu.Unlock()
	p.save()
}

func (p *policy) list() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, 0, len(p.Allowed))
	for h := range p.Allowed {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}
