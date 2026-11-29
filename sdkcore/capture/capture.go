// Package capture sends SDK traffic through the Perimeter's own HTTP handling in process (decisions.md D-PL-03).
// Each dial to a host:port that a connection serves runs connector/web Handler.Serve on the other end of a
// net.Pipe with that host:port as target; the gate records the captured facts and refuses, so the SDK sees 403
// and nothing is forwarded (research F-S2-01, F-S2-02, F-S2-07). The connection setup re-implements spec 002's
// harness/matchcheck/conn.go, which sdkcore does not import (decisions.md D-AN-01).
package capture

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/slots"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/web"
	"github.com/tinfoilsh/confidential-agent-monitor/core/connector"
	"github.com/tinfoilsh/confidential-agent-monitor/core/facts"
)

// errRecorded is the gate's answer: the facts are recorded and the request is refused.
var errRecorded = errors.New("sdk harness: facts recorded, request refused")

// Authority issues TLS certificates for in-process connections; it lives for one run.
type Authority struct {
	mu     sync.Mutex
	cert   *x509.Certificate
	key    *ecdsa.PrivateKey
	pool   *x509.CertPool
	leaves map[string]*tls.Certificate
}

// NewAuthority creates a per-run certificate authority.
func NewAuthority() (*Authority, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sdk harness CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return &Authority{cert: cert, key: key, pool: pool, leaves: map[string]*tls.Certificate{}}, nil
}

// Pool is the certificate pool a client trusts.
func (a *Authority) Pool() *x509.CertPool { return a.pool }

// Leaf returns a server certificate for host signed by the authority.
func (a *Authority) Leaf(host string) (*tls.Certificate, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if c, ok := a.leaves[host]; ok {
		return c, nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: host}, DNSNames: []string{host},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, a.cert, &key.PublicKey, a.key)
	if err != nil {
		return nil, err
	}
	c := &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	a.leaves[host] = c
	return c, nil
}

type refusingTransport struct{}

func (refusingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("sdk harness: no upstream is contacted")
}

// Conn is one preset's connection, built the way the Perimeter builds it.
type Conn struct {
	Preset  string
	handler web.Handler
}

// Open builds a connection for a preset from its shipped JSON. config replaces the shipped HTTP connection
// config when not empty; originOption is the origin option of "{origin}" operations when not empty.
func Open(preset string, raw []byte, config json.RawMessage, originOption string, a *Authority) (*Conn, error) {
	p, err := catalog.Decode(raw)
	if err != nil {
		return nil, err
	}
	if len(config) == 0 {
		config = p.Catalog.Connection["http"]
	}
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	var def struct {
		HTTP struct {
			Operations map[string]struct {
				Origin string `json:"origin"`
			} `json:"operations"`
		} `json:"http"`
	}
	if err := json.Unmarshal(raw, &def); err != nil {
		return nil, err
	}
	var options json.RawMessage
	for _, op := range def.HTTP.Operations {
		if op.Origin == "{origin}" {
			origin := slotOrigin(config)
			if originOption != "" {
				origin = originOption
			}
			options, _ = json.Marshal(map[string]string{"origin": origin})
			break
		}
	}
	setup, err := web.Parse(config, raw, options, func(r json.RawMessage) (web.Slots, error) {
		return slots.Parse(r, slots.Options{Prefix: "tfm_", MaxSignedBody: 16 << 20})
	})
	if err != nil {
		return nil, err
	}
	c := &Conn{Preset: preset}
	c.handler = web.Handler{Setup: setup, Transport: refusingTransport{}, MaxBody: 8 << 20,
		Placeholder: func(string) string { return "" },
		TLS: func(_ context.Context, host string) *tls.Config {
			leaf, err := a.Leaf(host)
			if err != nil {
				return &tls.Config{}
			}
			return &tls.Config{Certificates: []tls.Certificate{*leaf}}
		}}
	return c, nil
}

// SetPlaceholder sets the function the handler uses to recognize credential placeholders (research F-S2-05).
func (c *Conn) SetPlaceholder(f func(string) string) { c.handler.Placeholder = f }

// Serves reports whether the connection claims host:port, using the Perimeter's own claim rule.
func (c *Conn) Serves(host string, port int) bool {
	return c.handler.Setup.Claim(connector.Target{Host: strings.ToLower(host), Port: uint32(port)}) >= 0
}

// slotOrigin returns the first concrete slot origin of a connection config, the origin a "{origin}" preset
// ships with; a wildcard slot such as https://*.example.com gives https://harness.example.com.
func slotOrigin(config json.RawMessage) string {
	var c struct {
		Slots []struct {
			Origin string `json:"origin"`
		} `json:"slots"`
	}
	if json.Unmarshal(config, &c) == nil {
		for _, s := range c.Slots {
			if s.Origin != "" && !strings.ContainsAny(s.Origin, "*{") {
				return s.Origin
			}
		}
		for _, s := range c.Slots {
			if rest, ok := strings.CutPrefix(s.Origin, "https://*."); ok && !strings.ContainsAny(rest, "*{") {
				return "https://harness." + rest
			}
		}
	}
	return "https://example.com"
}

// Captured is one request as the gate saw it.
type Captured struct {
	Target      string // host:port of the connection
	Connection  int    // which connection of the call carried it, from 1
	Event       string // the captured facts
	OperationID string
	Action      string
	Err         string // decode error or the reason the request is invalid
}

// Call groups the requests of one SDK call.
type Call struct {
	Name  string
	mu    sync.Mutex
	reqs  []Captured
	conns int
}

// Requests returns the captured requests in order.
func (c *Call) Requests() []Captured {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Captured(nil), c.reqs...)
}

// Further is the number of requests after the first (spec FR-016, FR-023).
func (c *Call) Further() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.reqs) == 0 {
		return 0
	}
	return len(c.reqs) - 1
}

// Connections is the number of connections the call opened.
func (c *Call) Connections() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conns
}

// End stops attributing requests to the call.
func (c *Call) End() {}

// Server answers every dial in process.
type Server struct {
	auth     *Authority
	conns    []*Conn
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	mu       sync.Mutex
	call     *Call
	unserved []string
}

// NewServer serves the given connections.
func NewServer(a *Authority, conns ...*Conn) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{auth: a, conns: conns, ctx: ctx, cancel: cancel}
}

// BeginCall starts attributing requests to a new call.
func (s *Server) BeginCall(name string) *Call {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.call = &Call{Name: name}
	return s.call
}

// Unserved lists the host:port of every dial no connection served (spec SC-008).
func (s *Server) Unserved() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.unserved...)
}

// HandshakeTimeout bounds a TLS handshake over the synchronous net.Pipe: a client that rejects the certificate
// writes an alert the handler does not read, and closing the client end on timeout unblocks both sides.
const HandshakeTimeout = 5 * time.Second

// Client returns an HTTP client that dials through the server and trusts only the per-run CA. Keep-alives are
// off, so every request opens its own connection.
func (s *Server) Client() *http.Client {
	return &http.Client{Transport: &http.Transport{DialContext: s.Dial,
		TLSClientConfig: &tls.Config{RootCAs: s.auth.Pool()}, DisableKeepAlives: true,
		TLSHandshakeTimeout: HandshakeTimeout}}
}

// Dial connects to the connection serving addr through a net.Pipe, or records the dial and fails.
func (s *Server) Dial(_ context.Context, _, addr string) (net.Conn, error) {
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return nil, err
	}
	var conn *Conn
	for _, c := range s.conns {
		if c.Serves(host, port) {
			conn = c
			break
		}
	}
	s.mu.Lock()
	call := s.call
	if conn == nil {
		s.unserved = append(s.unserved, addr)
		s.mu.Unlock()
		return nil, fmt.Errorf("sdk harness: no connection serves %s; nothing leaves the process", addr)
	}
	s.mu.Unlock()
	index := 0
	if call != nil {
		call.mu.Lock()
		call.conns++
		index = call.conns
		call.mu.Unlock()
	}
	target := connector.Target{Host: strings.ToLower(host), Port: uint32(port)}
	clientSide, serverSide := net.Pipe()
	gate := func(_ context.Context, e facts.Event) error {
		captured := Captured{Target: addr, Connection: index, Event: string(e)}
		obs, derr := facts.Event(e).Decode()
		if derr != nil {
			captured.Err = derr.Error()
		} else if obs.Operation != nil {
			captured.OperationID, captured.Action = obs.Operation.ID, obs.Operation.Action
		}
		if call != nil {
			call.mu.Lock()
			call.reqs = append(call.reqs, captured)
			call.mu.Unlock()
		}
		return errRecorded
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer serverSide.Close()
		conn.handler.Serve(s.ctx, serverSide, conn.Preset, target, gate)
	}()
	return clientSide, nil
}

// Close stops every handler and waits for them.
func (s *Server) Close() {
	s.cancel()
	s.wg.Wait()
}
