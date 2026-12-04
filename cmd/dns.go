package cmd

import (
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// Names we answer authoritatively, pointing at the farm.
var farmRecords = map[string]string{
	"oldmacdonald.": farmIP,
	"farmhouse.":    farmIP,
	"imac.":         clientIP,
}

type dnsServer struct {
	upstreams []string
	client    dns.Client
}

func newDNSServer(upstreams []string) *dnsServer {
	return &dnsServer{
		upstreams: upstreams,
		client:    dns.Client{Net: "udp", Timeout: 4 * time.Second},
	}
}

func (s *dnsServer) handle(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		return
	}
	q := r.Question[0]
	name := strings.ToLower(q.Name)

	log.Printf("[dns] %s -> %s %s", w.RemoteAddr(), name, dns.TypeToString[q.Qtype])

	// Farm names: answer locally so nothing leaves the point-to-point link.
	if ip, ok := farmRecords[name]; ok && q.Qtype == dns.TypeA {
		m := new(dns.Msg)
		m.SetReply(r)
		m.Answer = append(m.Answer, &dns.A{
			Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300},
			A:   net.ParseIP(ip),
		})
		_ = w.WriteMsg(m)
		return
	}

	s.forward(w, r)
}

// forward is honest DNS: pass the query upstream, return the real answer.
func (s *dnsServer) forward(w dns.ResponseWriter, r *dns.Msg) {
	for _, up := range s.upstreams {
		m, _, err := s.client.Exchange(r, net.JoinHostPort(up, "53"))
		if err != nil {
			log.Printf("[dns] upstream %s failed: %v", up, err)
			continue
		}
		_ = w.WriteMsg(m)
		return
	}

	// All upstreams failed: say so truthfully rather than hanging.
	m := new(dns.Msg)
	m.SetRcode(r, dns.RcodeServerFailure)
	_ = w.WriteMsg(m)
}

func upstreamsFromResolvConf() []string {
	conf, err := dns.ClientConfigFromFile("/etc/resolv.conf")
	if err != nil || len(conf.Servers) == 0 {
		return []string{"1.1.1.1", "8.8.8.8"}
	}
	return conf.Servers
}

func serveDNS(addr string, upstreams []string) error {
	s := newDNSServer(upstreams)
	mux := dns.NewServeMux()
	mux.HandleFunc(".", s.handle)

	udp := &dns.Server{Addr: addr, Net: "udp", Handler: mux}
	tcp := &dns.Server{Addr: addr, Net: "tcp", Handler: mux}

	errc := make(chan error, 2)
	go func() { errc <- fmt.Errorf("udp: %w", udp.ListenAndServe()) }()
	go func() { errc <- fmt.Errorf("tcp: %w", tcp.ListenAndServe()) }()
	return <-errc
}
