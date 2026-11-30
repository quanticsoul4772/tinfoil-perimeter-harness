package mcpcheck

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/core/facts"

	"perimeter-failclosed/sdkcore/record"
)

const (
	// GatingPreset is the preset the gating check uses: the custom MCP server preset with a test-supplied URL.
	GatingPreset = "mcp"
	gatingURL    = "https://gating.mcpcheck.invalid/mcp"
)

// gateRefusal is the error the harness gate returns for the refused call.
var gateRefusal = errors.New("harness gate refuses use.write")

// Result is what the mcp group produced.
type Result struct {
	Records  []record.Record // perimeter_commit is left for the caller to set
	Unserved []string
}

func outcome(pass bool) string {
	if pass {
		return "pass"
	}
	return "fail"
}

func effects(e []string) string {
	if len(e) == 0 {
		return "none"
	}
	return strings.Join(e, ",")
}

// gating runs the 3 hinted tool calls and the refused call through Session.Serve (FR-010; F-S5-04, F-S5-05).
func gating(ctx context.Context) ([]record.Record, error) {
	schema := map[string]any{"type": "object"}
	tools := []*sdk.Tool{
		{Name: "lookup", Description: "read something", InputSchema: schema, Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true}},
		{Name: "remove", Description: "remove something", InputSchema: schema, Annotations: &sdk.ToolAnnotations{DestructiveHint: new(bool)}},
		{Name: "write", Description: "write something", InputSchema: schema},
	}
	*tools[1].Annotations.DestructiveHint = true
	up, err := NewUpstream("gating.mcpcheck.invalid", "gating instructions", tools...)
	if err != nil {
		return nil, err
	}
	setup, err := Setup(GatingPreset, gatingURL)
	if err != nil {
		return nil, err
	}
	s, err := mcp.Open(ctx, setup, NewClient(up, func(cur *mcp.Snapshot) ([]*sdk.Tool, string) { return cur.Tools, cur.Instructions }))
	if err != nil {
		return nil, fmt.Errorf("gating open: %w", err)
	}
	defer s.Close()
	base := record.Record{Group: "mcp", Preset: GatingPreset, Check: "gating", Citation: "F-S5-05 (connector/mcp/mcp.go:165, 225-248)"}
	var out []record.Record
	for _, c := range []struct {
		tool, name, action string
		effects            []string
	}{
		{"lookup", "read-only hint", "read.lookup", nil},
		{"remove", "destructive hint", "use.remove", []string{"delete"}},
		{"write", "no hints", "use.write", nil},
	} {
		called, err := Call(ctx, s, c.tool, map[string]any{"q": "harness"}, func(facts.Observation, string) error { return nil })
		if err != nil {
			return nil, fmt.Errorf("gating %s: %w", c.tool, err)
		}
		rec := base
		rec.Case = c.name + ": " + c.tool
		rec.Expected = fmt.Sprintf("action %s, effects %s, forwarded upstream", c.action, effects(c.effects))
		act, eff := "none", []string(nil)
		if op := called.Observation.Operation; op != nil {
			act, eff = op.Action, op.Effects
		}
		forwarded := called.Result != nil && !called.Result.IsError && called.Text == "upstream "+c.tool
		rec.Observed = fmt.Sprintf("action %s, effects %s, result %q", act, effects(eff), called.Text)
		rec.Outcome = outcome(called.Gated && act == c.action && slices.Equal(eff, c.effects) && forwarded)
		out = append(out, rec)
	}
	callsBefore := len(up.Calls())
	called, err := Call(ctx, s, "write", map[string]any{"q": "harness"}, func(facts.Observation, string) error { return gateRefusal })
	if err != nil {
		return nil, fmt.Errorf("gating refused call: %w", err)
	}
	blocked := "blocked by policy: " + gateRefusal.Error()
	rec := base
	rec.Citation = "F-S5-04 (connector/mcp/mcp.go:165-167)"
	rec.Case = "refused call: write"
	rec.Expected = fmt.Sprintf("IsError result %q, not forwarded", blocked)
	isErr := called.Result != nil && called.Result.IsError
	notForwarded := len(up.Calls()) == callsBefore
	rec.Observed = fmt.Sprintf("IsError %v, result %q, forwarded %v", isErr, called.Text, !notForwarded)
	rec.Outcome = outcome(isErr && called.Text == blocked && notForwarded)
	return append(out, rec), nil
}

// Run runs the mcp group's checks (FR-010 to FR-013).
func Run(ctx context.Context) (Result, error) {
	_, start := unservedFrom(1 << 30)
	var res Result
	gate, err := gating(ctx)
	if err != nil {
		return Result{}, err
	}
	res.Records = append(res.Records, gate...)

	presets, err := TokenPresets()
	if err != nil {
		return Result{}, err
	}
	for _, p := range presets {
		tr, err := CheckToken(ctx, p)
		if err != nil {
			return Result{}, err
		}
		rec := record.Record{Group: "mcp", Preset: p, Check: "token_placement", Citation: "F-S5-02 (connector/mcp/mcp.go:118-135, 180-183)",
			Case: "server " + tr.URL, Expected: tr.Expected, Observed: tr.Observed, Outcome: outcome(tr.Pass)}
		if tr.Supplied {
			rec.Case += " (test-supplied: the preset ships the {url} template)"
		}
		res.Records = append(res.Records, rec)
	}

	scope, err := CheckScope(ctx)
	if err != nil {
		return Result{}, err
	}
	for _, sr := range scope {
		rec := record.Record{Group: "mcp", Preset: sr.Preset, Check: "scope_selection", Citation: "F-S5-05 (connector/mcp/mcp.go:241-245)"}
		if sr.NotCovered {
			rec.Outcome, rec.Reason, rec.Citation = "not_covered", sr.Reason, "D-SP-03"
		} else {
			rec.Case, rec.Expected, rec.Observed, rec.Outcome = sr.Case, sr.Expected, sr.Observed, outcome(sr.Pass)
		}
		res.Records = append(res.Records, rec)
	}

	pins, err := CheckPin(ctx)
	if err != nil {
		return Result{}, err
	}
	for _, pr := range pins {
		res.Records = append(res.Records, record.Record{Group: "mcp", Preset: PinPreset, Check: "pinning",
			Citation: "F-S5-06 (connector/mcp/pin.go:46-56, 79-85)", Case: pr.Case, Expected: pr.Expected, Observed: pr.Observed,
			Outcome: outcome(pr.Pass)})
	}
	res.Unserved, _ = unservedFrom(start)
	for i := range res.Records {
		if res.Records[i].Outcome == "fail" {
			res.Records[i].Reason = "the observed result differs from the expected one"
		}
	}
	return res, nil
}

// Checks are the mcp group's checks (spec FR-010, SC-006, SC-007, SC-011, SC-008).
func (res Result) Checks() []record.Check {
	n := map[string]int{}
	total := map[string]int{}
	refusedOK, webNotCovered := false, false
	for _, r := range res.Records {
		key := r.Check
		if r.Check == "gating" && strings.HasPrefix(r.Case, "refused call") {
			refusedOK = r.Outcome == "pass"
			continue
		}
		if r.Outcome == "not_covered" {
			webNotCovered = webNotCovered || r.Preset == "tinfoil_websearch"
			continue
		}
		total[key]++
		if r.Outcome == "pass" {
			n[key]++
		}
	}
	refused := "the refused call returned the blocked result"
	if !refusedOK {
		refused = "the refused call did not return the blocked result"
	}
	web := "tinfoil_websearch reported not covered (" + noConnection + ")"
	if !webNotCovered {
		web = "tinfoil_websearch not reported not covered"
	}
	return []record.Check{
		{Name: "FR-010", Text: fmt.Sprintf("%d of %d tool calls recorded with their action and effects; %s", n["gating"], total["gating"], refused),
			Pass: n["gating"] == total["gating"] && total["gating"] > 0 && refusedOK},
		{Name: "SC-006", Text: fmt.Sprintf("%d of %d token-placement presets checked (token where the preset's placement puts it)", n["token_placement"], total["token_placement"]),
			Pass: n["token_placement"] == total["token_placement"] && total["token_placement"] == 16},
		{Name: "SC-007", Text: fmt.Sprintf("%d of %d pinning cases pass", n["pinning"], total["pinning"]),
			Pass: n["pinning"] == total["pinning"] && total["pinning"] == 4},
		{Name: "SC-011", Text: fmt.Sprintf("github_mcp scope selection checked: %d of %d cases pass; %s", n["scope_selection"], total["scope_selection"], web),
			Pass: n["scope_selection"] == total["scope_selection"] && total["scope_selection"] > 0 && webNotCovered},
		{Name: "SC-008", Text: fmt.Sprintf("%d dials to addresses the run does not serve", len(res.Unserved)), Pass: len(res.Unserved) == 0},
	}
}

// Lines lists each record's check, preset, case, expected and observed result for the summary.
func (res Result) Lines() []string {
	var out []string
	for _, r := range res.Records {
		if r.Outcome == "not_covered" {
			out = append(out, fmt.Sprintf("- %s %s: not covered (%s)", r.Check, r.Preset, r.Reason))
			continue
		}
		out = append(out, fmt.Sprintf("- %s %s %q: %s; expected %s; observed %s", r.Check, r.Preset, r.Case, r.Outcome, r.Expected, r.Observed))
	}
	return out
}
