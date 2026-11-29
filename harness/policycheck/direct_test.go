package policycheck

import (
	"context"
	"testing"
)

// T034: the five policy fail-closed defaults evaluated directly (FR-010, SC-007; research.md R-05).
func TestDirectDefaults(t *testing.T) {
	results, err := RunDirect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"no-grant":           "denied",
		"no-owner-allow":     "denied",
		"unknown-read":       "denied",
		"unknown-ask-allow":  "approval_required",
		"evaluation-error":   "refused",
	}
	if len(results) != len(want) {
		t.Fatalf("results = %d, want %d", len(results), len(want))
	}
	for _, r := range results {
		if r.Observed != want[r.Case] {
			t.Errorf("%s: observed %s, want %s (detail: %s)", r.Case, r.Observed, want[r.Case], r.Detail)
		}
	}
}

// A control: with a grant at level allow, owner allow, and a read operation, the policy allows.
func TestDirectControlAllows(t *testing.T) {
	got, detail, err := Evaluate(context.Background(), Inputs{Level: "allow", OwnerAllow: true, Effects: []string{"read"}, Action: "items.read"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "forwarded" {
		t.Errorf("control: observed %s, want forwarded (%s)", got, detail)
	}
}
