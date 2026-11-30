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
	"github.com/tinfoilsh/confidential-agent-monitor/core/facts"
)

// noConnection is the reason a preset with mcp.scope and no MCP connection is not covered (FR-012, D-SP-03).
const noConnection = "its catalog has no MCP connection"

// ScopeResult is one scope-selection case.
type ScopeResult struct {
	Preset, Case string
	Arguments    map[string]any
	Action       string         // the facts' action
	Parameters   map[string]any // the facts' parameters
	Scope        map[string]any // the facts' scope (facts.Project with the preset's grant)
	Invalid      string         // the selection error returned with the facts
	Expected     string
	Observed     string
	Pass         bool
	NotCovered   bool
	Reason       string
}

// scopeCase is a tool call whose arguments the preset's mcp.scope selects from, and what it must give.
type scopeCase struct {
	name    string
	args    map[string]any
	params  map[string]any // selected parameters
	invalid string         // selection error
}

// scopeCases are the github_mcp cases: owner at /owner and repo at /repo, both optional strings
// (connector/catalog/presets/github_mcp.json mcp.scope).
var scopeCases = map[string][]scopeCase{
	"github_mcp": {
		{name: "owner and repo", args: map[string]any{"owner": "octo", "repo": "hello"},
			params: map[string]any{"owner": "octo", "repo": "hello"}},
		{name: "owner not a string", args: map[string]any{"owner": 7, "repo": "hello"},
			invalid: "the request has no owner of the expected type"},
	},
}

// ScopePresets are the shipped presets with mcp.scope, sorted (F-S5-08).
func ScopePresets() ([]string, error) {
	files, err := fs.Glob(catalog.Shipped, "*.json")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		raw, err := fs.ReadFile(catalog.Shipped, f)
		if err != nil {
			return nil, err
		}
		var p struct {
			MCP *struct {
				Scope map[string]json.RawMessage `json:"scope"`
			} `json:"mcp"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if p.MCP != nil && len(p.MCP.Scope) > 0 {
			out = append(out, strings.TrimSuffix(f, ".json"))
		}
	}
	sort.Strings(out)
	return out, nil
}

// CheckScope runs the scope-selection cases of each preset with mcp.scope through the Perimeter's MCP session; a
// preset whose catalog has no MCP connection is not covered.
func CheckScope(ctx context.Context) ([]ScopeResult, error) {
	presets, err := ScopePresets()
	if err != nil {
		return nil, err
	}
	var out []ScopeResult
	for _, preset := range presets {
		p, err := readPreset(preset)
		if err != nil {
			return nil, err
		}
		if _, ok := p.Catalog.Connection["mcp"]; !ok {
			out = append(out, ScopeResult{Preset: preset, NotCovered: true, Reason: noConnection})
			continue
		}
		cases, ok := scopeCases[preset]
		if !ok {
			return nil, fmt.Errorf("%s: mcp.scope with an MCP connection and no scope cases", preset)
		}
		rs, err := runScope(ctx, preset, cases)
		if err != nil {
			return nil, err
		}
		out = append(out, rs...)
	}
	return out, nil
}

func runScope(ctx context.Context, preset string, cases []scopeCase) ([]ScopeResult, error) {
	serverURL, _, err := ServerURL(preset)
	if err != nil {
		return nil, err
	}
	setup, err := Setup(preset, serverURL)
	if err != nil {
		return nil, err
	}
	u, _ := url.Parse(serverURL)
	tool := &sdk.Tool{Name: "get_issue", Description: "read an issue",
		InputSchema: map[string]any{"type": "object"}, Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true}}
	up, err := NewUpstream(u.Hostname(), "", tool)
	if err != nil {
		return nil, err
	}
	s, err := mcp.Open(ctx, setup, NewClient(up, func(cur *mcp.Snapshot) ([]*sdk.Tool, string) { return cur.Tools, cur.Instructions }))
	if err != nil {
		return nil, fmt.Errorf("%s: open: %w", preset, err)
	}
	defer s.Close()
	var out []ScopeResult
	for _, c := range cases {
		// the gate refuses a call whose facts carry a selection error, as the facts are not complete
		called, err := Call(ctx, s, tool.Name, c.args, func(_ facts.Observation, invalid string) error {
			if invalid != "" {
				return fmt.Errorf("invalid facts: %s", invalid)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", preset, c.name, err)
		}
		r := ScopeResult{Preset: preset, Case: c.name, Arguments: c.args, Parameters: called.Observation.Parameters,
			Scope: called.Observation.Scope, Invalid: called.Invalid}
		if op := called.Observation.Operation; op != nil {
			r.Action = op.Action
		}
		if c.invalid != "" {
			r.Expected = fmt.Sprintf("selection error %q returned with the facts (action %s, arguments)", c.invalid, "read."+tool.Name)
			r.Pass = called.Gated && r.Invalid == c.invalid && r.Action == "read."+tool.Name && r.Parameters["arguments"] != nil
		} else {
			r.Expected = fmt.Sprintf("parameters %s, no selection error", pairs(c.params))
			r.Pass = called.Gated && r.Invalid == "" && r.Action == "read."+tool.Name
			for k, v := range c.params {
				r.Pass = r.Pass && r.Parameters[k] == v
			}
		}
		selected := map[string]any{}
		for k, v := range r.Parameters {
			if k != "arguments" {
				selected[k] = v
			}
		}
		r.Observed = fmt.Sprintf("action %s, parameters %s, scope %v, selection error %q", r.Action, pairs(selected), r.Scope, r.Invalid)
		out = append(out, r)
	}
	return out, nil
}

func pairs(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, m[k]))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, " ")
}
