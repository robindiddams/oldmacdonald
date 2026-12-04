package cmd

import (
	"encoding/json"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

// farmServer is an entry in the Servers page registry: a service on the
// local network the protected machine can reach (e.g. an FTP server on the
// gateway). The registry is an address book only — it does not start or stop
// anything.
type farmServer struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
	Path string `json:"path,omitempty"` // optional path/dir on that server
}

type serverRegistry struct {
	mu      sync.Mutex
	Servers []farmServer `json:"servers"`
	path    string
}

func loadServers(dataDir string) *serverRegistry {
	r := &serverRegistry{path: dataDir + "/servers.json"}
	b, err := os.ReadFile(r.path)
	if err == nil {
		_ = json.Unmarshal(b, r)
	}
	if r.Servers == nil {
		r.Servers = []farmServer{}
	}
	return r
}

func (r *serverRegistry) save() {
	b, _ := json.MarshalIndent(r, "", "  ")
	_ = os.WriteFile(r.path, b, 0o644)
}

func (r *serverRegistry) list() []farmServer {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]farmServer, len(r.Servers))
	copy(out, r.Servers)
	return out
}

// add registers a new server. Host defaults to the gateway, port to 21.
func (r *serverRegistry) add(name, host, port, path string) (farmServer, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return farmServer{}, false
	}
	if host == "" {
		host = farmIP
	}
	portNum := 21
	if p, err := strconv.Atoi(strings.TrimSpace(port)); err == nil && p > 0 && p < 65536 {
		portNum = p
	}
	s := farmServer{Name: name, Host: host, Port: portNum, Path: strings.TrimSpace(path)}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.Servers {
		if strings.EqualFold(e.Name, name) {
			log.Printf("[servers] rejected duplicate name %q", name)
			return farmServer{}, false
		}
	}
	r.Servers = append(r.Servers, s)
	r.save()
	log.Printf("[servers] added %s (%s:%d%s)", s.Name, s.Host, s.Port, s.Path)
	return s, true
}

func (r *serverRegistry) remove(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, e := range r.Servers {
		if strings.EqualFold(e.Name, name) {
			r.Servers = append(r.Servers[:i], r.Servers[i+1:]...)
			r.save()
			log.Printf("[servers] removed %s", name)
			return true
		}
	}
	return false
}
