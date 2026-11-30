// Package mcpcheck runs the Perimeter's MCP session in process and checks gating, token placement, scope selection and
// pinning (spec FR-010 to FR-013; research R-12, F-S5-01 to F-S5-08). The upstream MCP server is a go-sdk server with
// NewStreamableHTTPHandler, the pair the Perimeter itself uses, reached through connector/mcp's Client.HTTP over
// net.Pipe; the agent side is a go-sdk client with a streamable HTTP transport over net.Pipe to Session.Serve. No
// connection leaves the process.
package mcpcheck

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/core/connector"
	"github.com/tinfoilsh/confidential-agent-monitor/core/facts"
	"github.com/tinfoilsh/confidential-agent-monitor/core/transport/netx"

	"perimeter-failclosed/sdkcore/capture"
)

const (
	clientName    = "perimeter-failclosed-mcpcheck"
	clientVersion = "1"
	timeout       = 30 * time.Second
	agentHost     = "agent.mcpcheck.invalid"
)

// Seen is one request the upstream server received.
type Seen struct {
	Method, Host, Path string
	Query              url.Values
	Header             http.Header
	BasicUser          string
	BasicPassword      string
	Basic              bool
}

// Upstream is an MCP server for one host: a go-sdk server whose tools answer "upstream <name>".
type Upstream struct {
	host    string
	handler http.Handler
	auth    *capture.Authority

	mu       sync.Mutex
	tools    []*sdk.Tool
	instr    string
	seen     []Seen
	calls    []string
	unserved []string
}

// registry holds every upstream created, so a run can count the dials none of them served (spec SC-008).
var registry struct {
	sync.Mutex
	all []*Upstream
}

// unservedFrom returns the unserved dials of the upstreams created at or after index from, and the registry's length.
func unservedFrom(from int) ([]string, int) {
	registry.Lock()
	ups := append([]*Upstream(nil), registry.all[min(from, len(registry.all)):]...)
	n := len(registry.all)
	registry.Unlock()
	var out []string
	for _, u := range ups {
		out = append(out, u.Unserved()...)
	}
	return out, n
}

// NewUpstream returns an upstream MCP server for host with the given instructions and tools.
func NewUpstream(host, instructions string, tools ...*sdk.Tool) (*Upstream, error) {
	auth, err := capture.NewAuthority()
	if err != nil {
		return nil, err
	}
	u := &Upstream{host: host, auth: auth, tools: tools, instr: instructions}
	registry.Lock()
	registry.all = append(registry.all, u)
	registry.Unlock()
	mcpHandler := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server {
		u.mu.Lock()
		tools, instr := u.tools, u.instr
		u.mu.Unlock()
		server := sdk.NewServer(&sdk.Implementation{Name: "upstream", Version: "1"}, &sdk.ServerOptions{Instructions: instr})
		for _, t := range tools {
			name := t.Name
			server.AddTool(t, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
				u.mu.Lock()
				u.calls = append(u.calls, name)
				u.mu.Unlock()
				return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "upstream " + name}}}, nil
			})
		}
		return server
	}, &sdk.StreamableHTTPOptions{Stateless: true, DisableLocalhostProtection: true})
	u.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, basic := r.BasicAuth()
		u.mu.Lock()
		u.seen = append(u.seen, Seen{Method: r.Method, Host: r.Host, Path: r.URL.Path, Query: r.URL.Query(),
			Header: r.Header.Clone(), BasicUser: user, BasicPassword: password, Basic: basic})
		u.mu.Unlock()
		mcpHandler.ServeHTTP(w, r)
	})
	return u, nil
}

// Set replaces the upstream's instructions and tools (a server that changed since it was pinned).
func (u *Upstream) Set(instructions string, tools ...*sdk.Tool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.instr, u.tools = instructions, tools
}

// Client is the HTTP client connector/mcp's Client.HTTP gets: each dial to the upstream's host is one end of a
// net.Pipe whose other end serves the upstream, over TLS signed by the upstream's own authority on port 443. A dial
// to any other address is recorded and refused (spec SC-008).
func (u *Upstream) Client() *http.Client {
	return &http.Client{Transport: &http.Transport{Proxy: nil, DialContext: u.dial,
		TLSClientConfig: &tls.Config{RootCAs: u.auth.Pool(), MinVersion: tls.VersionTLS12}}, CheckRedirect: netx.RefuseRedirects}
}

func (u *Upstream) dial(_ context.Context, _, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host != u.host || (port != "443" && port != "80") {
		u.mu.Lock()
		u.unserved = append(u.unserved, addr)
		u.mu.Unlock()
		return nil, fmt.Errorf("upstream stub serves %s only, not %s", u.host, addr)
	}
	client, server := net.Pipe()
	go func() {
		var c net.Conn = server
		if port == "443" {
			leaf, err := u.auth.Leaf(u.host)
			if err != nil {
				server.Close()
				return
			}
			c = tls.Server(server, &tls.Config{Certificates: []tls.Certificate{*leaf}, MinVersion: tls.VersionTLS12})
		}
		_ = netx.ServeConn(context.Background(), c, &http.Server{Handler: u.handler})
	}()
	return client, nil
}

// Requests are the requests the upstream received.
func (u *Upstream) Requests() []Seen {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]Seen(nil), u.seen...)
}

// Calls are the tool calls the upstream answered, in order.
func (u *Upstream) Calls() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.calls...)
}

// Unserved are the dials to addresses the upstream does not serve.
func (u *Upstream) Unserved() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.unserved...)
}

// Setup parses a shipped preset's MCP connection as cmd/perimeter does (connections.go parseMCP: mcp.Parse with the
// connection config and the preset definition), with the given server URL.
func Setup(preset, serverURL string) (*mcp.Setup, error) {
	def, err := fs.ReadFile(catalog.Shipped, preset+".json")
	if err != nil {
		return nil, err
	}
	config, err := json.Marshal(map[string]string{"url": serverURL})
	if err != nil {
		return nil, err
	}
	return mcp.Parse(config, def)
}

// NewClient is the connector/mcp Client cmd/perimeter builds (connections.go:359-360), with the upstream's HTTP client
// and the given Expose.
func NewClient(u *Upstream, expose func(*mcp.Snapshot) ([]*sdk.Tool, string)) mcp.Client {
	return mcp.Client{HTTP: u.Client(), Timeout: timeout, Name: clientName, Version: clientVersion, Expose: expose}
}

// Called is one tool call made by the agent through Session.Serve.
type Called struct {
	Observation facts.Observation // the facts the gate received
	Invalid     string            // the selection error returned with the facts, if any
	Gated       bool              // the gate was asked
	Result      *sdk.CallToolResult
	Text        string // the result's text content
}

// Gate decides one tool call from its facts and selection error.
type Gate func(o facts.Observation, invalid string) error

// agent connects an agent-side go-sdk client to s.Serve over net.Pipe (F-S5-04); every dial is a new pipe and Serve.
func agent(ctx context.Context, s *mcp.Session, gate connector.Gate) (*sdk.ClientSession, error) {
	hc := &http.Client{Transport: &http.Transport{Proxy: nil, DialContext: func(dctx context.Context, _, _ string) (net.Conn, error) {
		client, server := net.Pipe()
		go s.Serve(ctx, server, "", connector.Target{Network: "tcp", Host: agentHost, Port: 80}, gate)
		return client, nil
	}}}
	return sdk.NewClient(&sdk.Implementation{Name: "agent", Version: "1"}, nil).Connect(ctx,
		&sdk.StreamableClientTransport{Endpoint: "http://" + agentHost + "/mcp", HTTPClient: hc, DisableStandaloneSSE: true}, nil)
}

// Call makes one tool call from the agent side and returns what the gate received and the result.
func Call(ctx context.Context, s *mcp.Session, tool string, args any, gate Gate) (Called, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var out Called
	var mu sync.Mutex
	cs, err := agent(ctx, s, func(_ context.Context, ev facts.Event) error {
		var in struct {
			facts.Observation
			Invalid string `json:"invalid"`
		}
		if err := json.Unmarshal([]byte(ev), &in); err != nil {
			return err
		}
		mu.Lock()
		out.Observation, out.Invalid, out.Gated = in.Observation, in.Invalid, true
		mu.Unlock()
		return gate(in.Observation, in.Invalid)
	})
	if err != nil {
		return Called{}, err
	}
	defer cs.Close()
	res, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return Called{}, err
	}
	mu.Lock()
	defer mu.Unlock()
	out.Result = res
	var texts []string
	for _, c := range res.Content {
		if t, ok := c.(*sdk.TextContent); ok {
			texts = append(texts, t.Text)
		}
	}
	out.Text = strings.Join(texts, "\n")
	return out, nil
}

// Exposed lists the tool names and instructions the agent sees through Session.Serve.
func Exposed(ctx context.Context, s *mcp.Session) ([]string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cs, err := agent(ctx, s, func(context.Context, facts.Event) error { return nil })
	if err != nil {
		return nil, "", err
	}
	defer cs.Close()
	var names []string
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, "", err
		}
		names = append(names, t.Name)
	}
	return names, cs.InitializeResult().Instructions, nil
}
