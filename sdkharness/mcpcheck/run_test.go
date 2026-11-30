package mcpcheck

import (
	"context"
	"strings"
	"testing"
)

// Run gives the mcp group's records: gating (the 3 hinted tool calls and the refused call; FR-010), token placement
// for the 16 presets (FR-011), github_mcp scope selection and tinfoil_websearch not covered (FR-012), and the 4 pinning
// cases (FR-013); each record has group mcp, a preset, a check, a case, expected and observed; the checks state FR-010,
// SC-006, SC-007, SC-011 and SC-008.
func TestRun(t *testing.T) {
	res, err := Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, r := range res.Records {
		if r.Group != "mcp" || r.Preset == "" || r.Check == "" || r.Citation == "" {
			t.Errorf("record %+v lacks group mcp, preset, check or citation", r)
		}
		count[r.Check+" "+r.Outcome]++
		if r.Outcome == "not_covered" {
			if r.Preset != "tinfoil_websearch" || r.Reason != "its catalog has no MCP connection" {
				t.Errorf("not_covered record %+v", r)
			}
			continue
		}
		if r.Outcome != "pass" || r.Case == "" || r.Expected == "" || r.Observed == "" {
			t.Errorf("%s %s %q: outcome %s expected %q observed %q", r.Check, r.Preset, r.Case, r.Outcome, r.Expected, r.Observed)
		}
	}
	for k, n := range map[string]int{"gating pass": 4, "token_placement pass": 16, "scope_selection pass": 2,
		"scope_selection not_covered": 1, "pinning pass": 4} {
		if count[k] != n {
			t.Errorf("%s records: %d, want %d (all: %v)", k, count[k], n, count)
		}
	}
	checks := map[string]string{}
	for _, c := range res.Checks() {
		if !c.Pass {
			t.Errorf("check %s did not pass: %s", c.Name, c.Text)
		}
		checks[c.Name] = c.Text
	}
	for name, prefix := range map[string]string{
		"FR-010": "3 of 3 tool calls recorded with their action and effects; the refused call returned the blocked result",
		"SC-006": "16 of 16 token-placement presets checked",
		"SC-007": "4 of 4 pinning cases pass",
		"SC-011": "github_mcp scope selection checked: 2 of 2 cases pass; tinfoil_websearch reported not covered",
		"SC-008": "0 dials to addresses the run does not serve",
	} {
		if !strings.HasPrefix(checks[name], prefix) {
			t.Errorf("check %s = %q, want it to start %q", name, checks[name], prefix)
		}
	}
}
