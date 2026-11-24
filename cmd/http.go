package cmd

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const caPath = "ca/rootCA.crt"

func serveHTTP(addr, dataDir string, pol *policy) error {
	mux := http.NewServeMux()
	servers := loadServers(dataDir)

	mux.HandleFunc("/allow", func(w http.ResponseWriter, r *http.Request) {
		host := r.URL.Query().Get("host")
		if host != "" {
			pol.add(host)
			log.Printf("[policy] allowed %s (by %s)", normHost(host), r.RemoteAddr)
		}
		http.Redirect(w, r, "/config", http.StatusFound)
	})

	mux.HandleFunc("/deny", func(w http.ResponseWriter, r *http.Request) {
		host := r.URL.Query().Get("host")
		if host != "" {
			pol.remove(host)
			log.Printf("[policy] denied %s (by %s)", normHost(host), r.RemoteAddr)
		}
		http.Redirect(w, r, "/config", http.StatusFound)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		log.Printf("[http] %s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		fmt.Fprint(w, homePage())
	})

	mux.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[http] %s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		fmt.Fprint(w, farmhousePage(tlog.recent(25), pol.list()))
	})

	mux.HandleFunc("/servers", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/servers" {
			http.NotFound(w, r)
			return
		}
		log.Printf("[http] %s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		fmt.Fprint(w, serversPage(servers.list()))
	})

	mux.HandleFunc("/servers/add", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		_, ok := servers.add(q.Get("name"), q.Get("host"), q.Get("port"), q.Get("path"))
		if !ok {
			http.Error(w, "Need a name (and a unique one).", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/servers", http.StatusFound)
	})

	mux.HandleFunc("/servers/remove", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name != "" {
			servers.remove(name)
		}
		http.Redirect(w, r, "/servers", http.StatusFound)
	})

	mux.HandleFunc("/ca.crt", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dataDir, caPath)
		b, err := os.ReadFile(path)
		if err != nil {
			http.Error(w, "No CA certificate yet. Run: oldmacdonald ca init", http.StatusNotFound)
			return
		}
		log.Printf("[http] %s downloaded CA cert", r.RemoteAddr)
		w.Header().Set("Content-Type", "application/x-x509-ca-cert")
		w.Header().Set("Content-Disposition", `attachment; filename="oldmacdonald-root-ca.crt"`)
		_, _ = w.Write(b)
	})

	log.Printf("[http] farmhouse listening on %s", addr)
	return http.ListenAndServe(addr, mux)
}
