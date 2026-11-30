package mcpcheck

import (
	"context"
	"slices"
	"testing"
)

// Pinning with a pin supplied in the connection config (Setup.Pin, json "pin"; F-S5-06): with the server unchanged
// both tools are exposed to the agent; after one tool changes, that tool is not exposed; after the instructions
// change, no tool is exposed; with no pin, no tool is exposed (FR-013, SC-007). Exposure is read from the agent side
// through Session.Serve.
func TestPinning(t *testing.T) {
	results, err := CheckPin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"unchanged":            {"alpha", "beta"},
		"changed_tool":         {"beta"},
		"changed_instructions": nil,
		"no_pin":               nil,
	}
	if len(results) != 4 {
		t.Fatalf("%d pinning results, want 4", len(results))
	}
	for _, r := range results {
		w, ok := want[r.Case]
		if !ok {
			t.Errorf("unexpected case %q", r.Case)
			continue
		}
		if !slices.Equal(r.Exposed, w) || !r.Pass {
			t.Errorf("%s: exposed %v pass %v, want %v exposed", r.Case, r.Exposed, r.Pass, w)
		}
		t.Logf("%s: expected %q observed %q", r.Case, r.Expected, r.Observed)
	}
}
