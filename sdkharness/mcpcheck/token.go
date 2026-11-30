package mcpcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/mcp"
)

// Token is the token the token-placement check supplies.
const Token = "harness-mcp-token"

type presetFile struct {
	MCP *struct {
		Token *mcp.Placement `json:"token"`
	} `json:"mcp"`
	Catalog struct {
		Connection map[string]struct {
			URL string `json:"url"`
		} `json:"connection"`
	} `json:"catalog"`
}

func readPreset(name string) (presetFile, error) {
	var p presetFile
	raw, err := fs.ReadFile(catalog.Shipped, name+".json")
	if err == nil {
		err = json.Unmarshal(raw, &p)
	}
	return p, err
}

// TokenPresets are the shipped presets that declare mcp.token, sorted (F-S5-08).
func TokenPresets() ([]string, error) {
	files, err := fs.Glob(catalog.Shipped, "*.json")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		name := strings.TrimSuffix(f, ".json")
		p, err := readPreset(name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if p.MCP != nil && p.MCP.Token != nil {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, nil
}

// ServerURL is the preset's shipped MCP server URL, or, when the preset ships the {url} template, a test-supplied
// https URL (supplied true).
func ServerURL(preset string) (u string, supplied bool, err error) {
	p, err := readPreset(preset)
	if err != nil {
		return "", false, err
	}
	conn, ok := p.Catalog.Connection["mcp"]
	if !ok {
		return "", false, fmt.Errorf("%s: its catalog has no MCP connection", preset)
	}
	if strings.Contains(conn.URL, "{") {
		return "https://" + strings.ReplaceAll(preset, "_", "-") + ".mcpcheck.invalid/mcp", true, nil
	}
	return conn.URL, false, nil
}

// TokenResult is the token placement observed for one preset.
type TokenResult struct {
	Preset    string
	URL       string
	Supplied  bool // the URL is test-supplied (the preset ships the {url} template)
	Placement *mcp.Placement
	Request   *Seen // the first upstream request
	Expected  string
	Observed  string
	Pass      bool
}

// noTools exposes no tool: the check needs only the upstream requests of the open.
func noTools(*mcp.Snapshot) ([]*sdk.Tool, string) { return nil, "" }

func tokenClient(up *Upstream, setup *mcp.Setup) mcp.Client {
	c := NewClient(up, noTools)
	c.Token = func(context.Context) (string, error) { return Token, nil }
	if setup.Preset != nil {
		c.Place = setup.Preset.Token // cmd/perimeter connections.go:332, 364
	}
	return c
}

// CheckToken opens the preset's MCP connection with a token and reads where the upstream request carries it.
func CheckToken(ctx context.Context, preset string) (TokenResult, error) {
	serverURL, supplied, err := ServerURL(preset)
	if err != nil {
		return TokenResult{}, err
	}
	res := TokenResult{Preset: preset, URL: serverURL, Supplied: supplied}
	setup, err := Setup(preset, serverURL)
	if err != nil {
		return res, err
	}
	if setup.Preset == nil || setup.Preset.Token == nil {
		return res, fmt.Errorf("%s: no mcp.token", preset)
	}
	res.Placement = setup.Preset.Token
	u, _ := url.Parse(serverURL)
	up, err := NewUpstream(u.Hostname(), "")
	if err != nil {
		return res, err
	}
	s, err := mcp.Open(ctx, setup, tokenClient(up, setup))
	if err != nil {
		return res, fmt.Errorf("%s: open: %w", preset, err)
	}
	s.Close()
	reqs := up.Requests()
	if len(reqs) == 0 {
		return res, fmt.Errorf("%s: no upstream request", preset)
	}
	q := reqs[0]
	res.Request = &q
	p := res.Placement
	switch {
	case p.Header != "":
		res.Expected = fmt.Sprintf("header %s: %s%s", p.Header, p.Prefix, Token)
		res.Observed = fmt.Sprintf("header %s: %s", p.Header, q.Header.Get(p.Header))
		res.Pass = q.Header.Get(p.Header) == p.Prefix+Token
	case p.Query != "":
		res.Expected = fmt.Sprintf("query %s=%s", p.Query, Token)
		res.Observed = fmt.Sprintf("query %s=%s", p.Query, q.Query.Get(p.Query))
		res.Pass = q.Query.Get(p.Query) == Token
	case p.Basic == "user":
		res.Expected = "basic username " + Token
		res.Observed = fmt.Sprintf("basic %v username %q password %q", q.Basic, q.BasicUser, q.BasicPassword)
		res.Pass = q.Basic && q.BasicUser == Token && q.BasicPassword == ""
	default:
		res.Expected = "basic password " + Token
		res.Observed = fmt.Sprintf("basic %v username %q password %q", q.Basic, q.BasicUser, q.BasicPassword)
		res.Pass = q.Basic && q.BasicUser == "" && q.BasicPassword == Token
	}
	if len(up.Unserved()) > 0 {
		res.Pass = false
	}
	return res, nil
}

// OpenWithToken opens the preset's MCP connection with a token and the given server URL and returns the open's error.
func OpenWithToken(ctx context.Context, preset, serverURL string) error {
	setup, err := Setup(preset, serverURL)
	if err != nil {
		return err
	}
	u, _ := url.Parse(serverURL)
	up, err := NewUpstream(u.Hostname(), "")
	if err != nil {
		return err
	}
	s, err := mcp.Open(ctx, setup, tokenClient(up, setup))
	if err == nil {
		s.Close()
	}
	return err
}
