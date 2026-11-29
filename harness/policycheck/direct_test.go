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

// A policy that fails to prepare is not an evaluation error: it is observed as rejected, so the
// evaluation-error default cannot pass on a prepare failure (F-G3-03, F-G3-06).
func TestPrepareFailureIsNotEvaluationError(t *testing.T) {
	got, _, err := Evaluate(context.Background(), Inputs{Level: "allow", OwnerPolicy: "package sentinel\n\nallow := := broken\n", Effects: []string{"read"}, Action: "items.read"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "rejected" {
		t.Errorf("prepare failure observed as %s, want rejected", got)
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

// F-G3-04 covers levels ask and allow: when they differ, the reported outcome is the one that differs
// from the expected verdict, so a wrong ask result is not hidden by a right allow result.
func TestCombineAskAllow(t *testing.T) {
	if got, _ := combine("approval_required", "denied", "a", "approval_required", "b"); got != "denied" {
		t.Errorf("ask denied, allow approval_required: observed %s, want denied", got)
	}
	if got, _ := combine("approval_required", "approval_required", "a", "forwarded", "b"); got != "forwarded" {
		t.Errorf("ask approval_required, allow forwarded: observed %s, want forwarded", got)
	}
	if got, _ := combine("approval_required", "approval_required", "a", "approval_required", "b"); got != "approval_required" {
		t.Errorf("both approval_required: observed %s", got)
	}
}

// T048 / FR-010, US3 scenario 1: the direct denials carry the specified texts.
func TestDeniedText(t *testing.T) {
	if deniedText("The owner policy does not allow this request.", "something else") == "" {
		t.Error("a different denial text was accepted")
	}
	if deniedText("The owner policy does not allow this request.", "x; The owner policy does not allow this request.") != "" {
		t.Error("the specified denial text was not accepted")
	}
	results, err := RunDirect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Mismatch != "" {
			t.Errorf("%s: %s", r.Case, r.Mismatch)
		}
	}
}
