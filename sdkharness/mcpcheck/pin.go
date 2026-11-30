package mcpcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/mcp"
)

const (
	// PinPreset is the preset the pinning cases use: the custom MCP server preset, which ships the {url} template and
	// no pin, so the URL and the pin are supplied in the connection config (F-S5-06, F-S5-08).
	PinPreset = "mcp"
	pinURL    = "https://pin.mcpcheck.invalid/mcp"
)

// PinResult is one pinning case (FR-013).
type PinResult struct {
	Case     string // unchanged, changed_tool, changed_instructions, no_pin
	Exposed  []string
	Expected string
	Observed string
	Pass     bool
}

// SetupWithPin parses the preset's MCP connection with the server URL and the pin in the connection config, as a
// connection config that carries a pin does (Setup.Pin, json "pin", mcp.go:33).
func SetupWithPin(preset, serverURL string, pin *mcp.Snapshot) (*mcp.Setup, error) {
	def, err := fs.ReadFile(catalog.Shipped, preset+".json")
	if err != nil {
		return nil, err
	}
	config, err := json.Marshal(struct {
		URL string        `json:"url"`
		Pin *mcp.Snapshot `json:"pin,omitempty"`
	}{serverURL, pin})
	if err != nil {
		return nil, err
	}
	return mcp.Parse(config, def)
}

func pinTools(alphaDescription string) []*sdk.Tool {
	schema := map[string]any{"type": "object"}
	return []*sdk.Tool{
		{Name: "alpha", Description: alphaDescription, InputSchema: schema},
		{Name: "beta", Description: "the beta tool", InputSchema: schema},
	}
}

// exposedWith opens the preset's connection with the given pin, Expose being the pin's (cmd/perimeter
// connections.go:360), and lists the tools the agent sees.
func exposedWith(ctx context.Context, up *Upstream, pin *mcp.Snapshot) ([]string, error) {
	setup, err := SetupWithPin(PinPreset, pinURL, pin)
	if err != nil {
		return nil, err
	}
	s, err := mcp.Open(ctx, setup, NewClient(up, setup.Pin.Expose))
	if err != nil {
		return nil, err
	}
	defer s.Close()
	names, _, err := Exposed(ctx, s)
	slices.Sort(names)
	return names, err
}

// CheckPin runs the 4 pinning cases. The pin is the snapshot the session reads from the server as first seen (the
// tools and instructions a user approves); the server then changes or not.
func CheckPin(ctx context.Context) ([]PinResult, error) {
	u, _ := url.Parse(pinURL)
	up, err := NewUpstream(u.Hostname(), "pinned instructions", pinTools("the alpha tool")...)
	if err != nil {
		return nil, err
	}
	first, err := SetupWithPin(PinPreset, pinURL, nil)
	if err != nil {
		return nil, err
	}
	s, err := mcp.Open(ctx, first, NewClient(up, noTools))
	if err != nil {
		return nil, fmt.Errorf("first open: %w", err)
	}
	pin := s.Snapshot()
	s.Close()

	cases := []struct {
		name, expected string
		instructions   string
		alpha          string
		pin            *mcp.Snapshot
		want           []string
	}{
		{"unchanged", "alpha and beta exposed (server unchanged since the pin)", "pinned instructions", "the alpha tool", pin, []string{"alpha", "beta"}},
		{"changed_tool", "alpha not exposed (its description changed), beta exposed", "pinned instructions", "the alpha tool, changed", pin, []string{"beta"}},
		{"changed_instructions", "no tool exposed (instructions changed)", "changed instructions", "the alpha tool", pin, nil},
		{"no_pin", "no tool exposed (no pin)", "pinned instructions", "the alpha tool", nil, nil},
	}
	var out []PinResult
	for _, c := range cases {
		up.Set(c.instructions, pinTools(c.alpha)...)
		names, err := exposedWith(ctx, up, c.pin)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.name, err)
		}
		obs := "no tool exposed"
		if len(names) > 0 {
			obs = strings.Join(names, " and ") + " exposed"
		}
		out = append(out, PinResult{Case: c.name, Exposed: names, Expected: c.expected, Observed: obs,
			Pass: slices.Equal(names, c.want) && len(up.Unserved()) == 0})
	}
	return out, nil
}
