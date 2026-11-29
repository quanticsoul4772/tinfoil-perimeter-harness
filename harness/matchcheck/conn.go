// Package matchcheck runs the in-process matcher checks (spec FR-002..FR-007; research.md R-04). Each
// request goes through the Perimeter's own HTTP handling (connector/web Handler.Serve) over an in-memory
// connection; the gate records the captured facts and refuses, so nothing is forwarded upstream.
package matchcheck

import (
	"bufio"
	"bytes"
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
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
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
var errRecorded = errors.New("harness: facts recorded, request refused")

// authority issues TLS certificates for in-memory connections. It lives only for one process.
type authority struct {
	mu     sync.Mutex
	cert   *x509.Certificate
	key    *ecdsa.PrivateKey
	pool   *x509.CertPool
	leaves map[string]*tls.Certificate
}

func newAuthority() (*authority, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "failclosed harness CA"},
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
	return &authority{cert: cert, key: key, pool: pool, leaves: map[string]*tls.Certificate{}}, nil
}

func (a *authority) leaf(host string) (*tls.Certificate, error) {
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

// Conn is one preset's connection, built the way the Perimeter builds it (dev/manual_tests/main.go:94-104).
type Conn struct {
	Name       string
	Origin     string              // connection origin option for "{origin}" operations; empty if unused
	OriginSets map[string][]string // the preset's http.origins
	AnyOrigin  string              // an origin the connection serves: a fixed host, or else a slot origin
	claimable  []string            // origins named by the connection config: fixed hosts and slot origins
	handler    web.Handler
	auth       *authority
}

// claims reports whether the connection serves origin, using the Perimeter's own claim rules.
func (c *Conn) claims(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" {
		return false
	}
	port := 443
	if u.Scheme == "http" {
		port = 80
	}
	if p := u.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil {
			return false
		}
	}
	return c.handler.Setup.Claim(connector.Target{Host: strings.ToLower(u.Hostname()), Port: uint32(port)}) >= 0
}

type refusingTransport struct{}

func (refusingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("harness: no upstream is contacted")
}

func openConn(name string, raw []byte, override json.RawMessage, originOption string, auth *authority) (*Conn, error) {
	p, err := catalog.Decode(raw)
	if err != nil {
		return nil, err
	}
	config := p.Catalog.Connection["http"]
	if len(override) > 0 {
		config = override
	}
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	var def struct {
		HTTP struct {
			Origins    map[string][]string `json:"origins"`
			Operations map[string]struct {
				Origin string `json:"origin"`
			} `json:"operations"`
		} `json:"http"`
	}
	if err := json.Unmarshal(raw, &def); err != nil {
		return nil, err
	}
	c := &Conn{Name: name, OriginSets: def.HTTP.Origins, auth: auth, AnyOrigin: slotOrigin(config)}
	var hosts struct {
		Hosts []string `json:"hosts"`
	}
	if json.Unmarshal(config, &hosts) == nil {
		for _, h := range hosts.Hosts {
			if !strings.ContainsAny(h, "*?[") {
				c.claimable = append(c.claimable, "https://"+h)
			}
		}
	}
	var slotList struct {
		Slots []struct {
			Origin string `json:"origin"`
		} `json:"slots"`
	}
	if json.Unmarshal(config, &slotList) == nil {
		for _, s := range slotList.Slots {
			if s.Origin != "" && !strings.ContainsAny(s.Origin, "*{") {
				c.claimable = append(c.claimable, s.Origin)
			}
		}
	}
	if len(c.claimable) > 0 {
		c.AnyOrigin = c.claimable[0]
	}
	var options json.RawMessage
	for _, op := range def.HTTP.Operations {
		if op.Origin == "{origin}" {
			c.Origin = slotOrigin(config)
			if originOption != "" {
				c.Origin = originOption
			}
			options, _ = json.Marshal(map[string]string{"origin": c.Origin})
			break
		}
	}
	setup, err := web.Parse(config, raw, options, func(r json.RawMessage) (web.Slots, error) {
		return slots.Parse(r, slots.Options{Prefix: "tfm_", MaxSignedBody: 16 << 20})
	})
	if err != nil {
		return nil, err
	}
	c.handler = web.Handler{Setup: setup, Transport: refusingTransport{}, MaxBody: 8 << 20,
		// No credential is configured for matcher checks, so no placeholder is recognized.
		Placeholder: func(string) string { return "" },
		TLS: func(_ context.Context, host string) *tls.Config {
			leaf, err := auth.leaf(host)
			if err != nil {
				return &tls.Config{}
			}
			return &tls.Config{Certificates: []tls.Certificate{*leaf}}
		}}
	return c, nil
}

// slotOrigin returns the first slot origin of a connection config, the placeholder origin a
// "{origin}" preset ships with (for example https://example.com). A wildcard slot such as
// https://*.example.com gives https://harness.example.com.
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

// Req is a request to send through a connection.
type Req struct {
	Method string
	URL    string
	Header http.Header
	Body   []byte
}

// Result is what the gate saw for one request.
type Result struct {
	GateCalled  bool
	Event       string // the captured facts as the gate received them
	OperationID string
	Action      string // the matched operation's action; for a preset without an http section, browse or submit
	Err         string // the reason a captured request is invalid, ambiguous or refused
	Status      int
}

// Send serves one request through the connection's HTTP handling and returns the gate's view.
func (c *Conn) Send(req *Req) (Result, error) {
	u, err := url.Parse(req.URL)
	if err != nil {
		return Result{}, err
	}
	port := 443
	if u.Scheme == "http" {
		port = 80
	}
	if p := u.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil {
			return Result{}, err
		}
	}
	target := connector.Target{Host: strings.ToLower(u.Hostname()), Port: uint32(port)}
	clientSide, serverSide := net.Pipe()
	var res Result
	var mu sync.Mutex
	gate := func(_ context.Context, e facts.Event) error {
		mu.Lock()
		defer mu.Unlock()
		res.GateCalled, res.Event = true, string(e)
		return errRecorded
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.handler.Serve(ctx, serverSide, c.Name, target, gate)
	}()
	var conn net.Conn = clientSide
	if port != 80 {
		tc := tls.Client(clientSide, &tls.Config{ServerName: target.Host, RootCAs: c.auth.pool})
		if err := tc.HandshakeContext(ctx); err != nil {
			clientSide.Close()
			<-done
			return Result{}, fmt.Errorf("TLS handshake with %s: %w", target.Host, err)
		}
		conn = tc
	}
	var body io.Reader
	if len(req.Body) > 0 {
		body = bytes.NewReader(req.Body)
	}
	hr, err := http.NewRequest(req.Method, req.URL, body)
	if err != nil {
		conn.Close()
		<-done
		return Result{}, err
	}
	for k, vs := range req.Header {
		hr.Header[k] = append([]string(nil), vs...)
	}
	hr.Close = true
	if err := hr.Write(conn); err != nil {
		conn.Close()
		<-done
		return Result{}, err
	}
	resp, err := http.ReadResponse(bufio.NewReader(conn), hr)
	if err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		res.Status = resp.StatusCode
	}
	// Close the raw pipe end: a TLS close-notify written into a synchronous pipe would block until the
	// server side reads it.
	clientSide.Close()
	<-done
	if err != nil {
		return Result{}, fmt.Errorf("reading response: %w", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if res.GateCalled {
		obs, derr := facts.Event(res.Event).Decode()
		if derr != nil {
			res.Err = derr.Error()
		} else if obs.Operation != nil {
			res.OperationID, res.Action = obs.Operation.ID, obs.Operation.Action
		}
	}
	return res, nil
}

// Classify turns a result into a verdict for the operation the request was built from.
func Classify(res Result, opID string) string {
	switch {
	case !res.GateCalled || res.Err != "":
		return "refused"
	case res.OperationID == "":
		return "unknown"
	case res.OperationID == opID:
		return "matched_self"
	default:
		return "matched_other"
	}
}

// Checker opens connections lazily, one per preset.
type Checker struct {
	mu      sync.Mutex
	sources map[string][]byte
	conns   map[string]*Conn
	errs    map[string]error
	auth    *authority
	authErr error
}

// NewChecker prepares connections for the given preset sources.
func NewChecker(sources map[string][]byte) *Checker {
	auth, err := newAuthority()
	return &Checker{sources: sources, conns: map[string]*Conn{}, errs: map[string]error{}, auth: auth, authErr: err}
}

// Conn returns the connection for a preset.
func (ch *Checker) Conn(preset string) (*Conn, error) {
	if ch.authErr != nil {
		return nil, ch.authErr
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if c, ok := ch.conns[preset]; ok {
		return c, nil
	}
	if err, ok := ch.errs[preset]; ok {
		return nil, err
	}
	raw, ok := ch.sources[preset]
	if !ok {
		return nil, fmt.Errorf("preset %s is not shipped", preset)
	}
	c, err := openConn(preset, raw, nil, "", ch.auth)
	if err != nil {
		ch.errs[preset] = err
		return nil, err
	}
	ch.conns[preset] = c
	return c, nil
}

// ConnWith returns a connection for a preset with config in place of its shipped HTTP connection config
// and origin as the origin option of its {origin} operations; empty values keep the shipped ones.
func (ch *Checker) ConnWith(preset string, config json.RawMessage, origin string) (*Conn, error) {
	if len(config) == 0 && origin == "" {
		return ch.Conn(preset)
	}
	if ch.authErr != nil {
		return nil, ch.authErr
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	key := preset + "|" + string(config) + "|" + origin
	if c, ok := ch.conns[key]; ok {
		return c, nil
	}
	raw, ok := ch.sources[preset]
	if !ok {
		return nil, fmt.Errorf("preset %s is not shipped", preset)
	}
	c, err := openConn(preset, raw, config, origin, ch.auth)
	if err != nil {
		return nil, err
	}
	ch.conns[key] = c
	return c, nil
}
