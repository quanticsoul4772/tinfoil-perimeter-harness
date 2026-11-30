package mcpcheck

import (
	"context"
	"testing"
)

// github_mcp scope selection: a tool call's arguments go through facts.Select with the preset's mcp.scope (owner at
// /owner, repo at /repo, both optional strings) and facts.Project with its grant; a selection error is returned with
// the facts (F-S5-05). tinfoil_websearch, the other preset with mcp.scope, is recorded not_covered with the reason
// "its catalog has no MCP connection" (FR-012, D-SP-03).
func TestScopeSelection(t *testing.T) {
	results, err := CheckScope(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byCase := map[string]ScopeResult{}
	for _, r := range results {
		byCase[r.Preset+" "+r.Case] = r
	}
	valid, ok := byCase["github_mcp owner and repo"]
	if !ok || !valid.Pass || valid.Invalid != "" || valid.Parameters["owner"] != "octo" || valid.Parameters["repo"] != "hello" ||
		valid.Action != "read.get_issue" {
		t.Errorf("github_mcp valid selection: %+v; want owner octo, repo hello, action read.get_issue, no selection error", valid)
	}
	bad, ok := byCase["github_mcp owner not a string"]
	if !ok || !bad.Pass || bad.Invalid != "the request has no owner of the expected type" || bad.Action != "read.get_issue" ||
		bad.Parameters["arguments"] == nil {
		t.Errorf("github_mcp selection error: %+v; want the error %q returned with the facts (action and arguments)", bad,
			"the request has no owner of the expected type")
	}
	web, ok := byCase["tinfoil_websearch "]
	if !ok || !web.NotCovered || web.Reason != "its catalog has no MCP connection" {
		t.Errorf("tinfoil_websearch: %+v; want not covered with the reason %q", web, "its catalog has no MCP connection")
	}
	if len(results) != 3 {
		t.Errorf("%d scope results, want 3 (2 github_mcp cases, tinfoil_websearch)", len(results))
	}
	for _, r := range results {
		t.Logf("%s %q: expected %q observed %q pass %v not covered %v", r.Preset, r.Case, r.Expected, r.Observed, r.Pass, r.NotCovered)
	}
}
