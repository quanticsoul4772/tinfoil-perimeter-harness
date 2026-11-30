package mcpcheck

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// The 16 presets with mcp.token at f3cbf08 (research F-S5-08).
var tokenPresets16 = []string{"aiera", "bigdata_com", "contentstudio", "cortellis_regulatory_intelligence", "daloopa", "exa",
	"graphos_tools", "hunter", "mermaid_chart", "pagerduty", "razorpay", "semrush", "sentry", "similarweb", "unthread", "wix"}

// For each of the 16 presets that declare mcp.token, the upstream request carries the token where the preset's
// Placement puts it: a header with its prefix, a query key, or the basic username or password (F-S5-02, FR-011). The
// test reads the upstream request itself.
func TestTokenPlacement(t *testing.T) {
	names, err := TokenPresets()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(names, tokenPresets16) {
		t.Fatalf("token presets %v, want the 16 of F-S5-08 %v", names, tokenPresets16)
	}
	for _, preset := range names {
		res, err := CheckToken(context.Background(), preset)
		if err != nil {
			t.Errorf("%s: %v", preset, err)
			continue
		}
		p := res.Placement
		if res.Request == nil || p == nil {
			t.Errorf("%s: no upstream request or placement", preset)
			continue
		}
		q := res.Request
		var ok bool
		switch {
		case p.Header != "":
			ok = q.Header.Get(p.Header) == p.Prefix+Token
		case p.Query != "":
			ok = q.Query.Get(p.Query) == Token
		case p.Basic == "user":
			ok = q.Basic && q.BasicUser == Token && q.BasicPassword == ""
		default:
			ok = q.Basic && q.BasicUser == "" && q.BasicPassword == Token
		}
		if !ok || !res.Pass {
			t.Errorf("%s: placement %+v, request header %v query %v; check result %+v", preset, *p, q.Header, q.Query, res)
		}
		if !strings.HasPrefix(res.URL, "https://") {
			t.Errorf("%s: server URL %q, want https", preset, res.URL)
		}
		t.Logf("%s: %s -> %s", preset, res.Expected, res.Observed)
	}
}

// A token needs an https server URL: with an http URL the open fails with connector/mcp's error (mcp.go:180-183).
func TestTokenNeedsHTTPS(t *testing.T) {
	err := OpenWithToken(context.Background(), "exa", "http://mcp.exa.ai/mcp")
	if err == nil || err.Error() != "an MCP token needs an https server URL" {
		t.Errorf("open with an http URL: %v, want %q", err, "an MCP token needs an https server URL")
	}
}
