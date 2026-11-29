// Package policycheck evaluates the Perimeter's policy in-process (research.md R-05): it prepares the
// policy with config.PreparePolicy and evaluates the decision query with Program.Eval.
package policycheck

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter/config"
	"github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter/connections"
)

// Inputs describe one decision to evaluate.
type Inputs struct {
	Level       string   // access level for the connection: off, read, ask or allow
	OwnerAllow  bool     // the owner policy sets data.sentinel.allow = true
	OwnerPolicy string   // when set, replaces the owner policy text
	Effects     []string // the matched operation's effects; nil with Unknown
	Action      string
	Unknown     bool // the request matched no operation
}

const (
	ownerAllows  = "package sentinel\n\nallow := true\n"
	ownerSilent  = "package sentinel\n\nnote := \"no allow rule\"\n"
	ownerErrors  = "package sentinel\n\n# to_number raises a builtin error on a non-numeric title; the policy is prepared with\n# StrictBuiltinErrors(true) (F-G3-06).\nallow := to_number(input.facts.title) > 0\n"
	harnessTitle = "harness: not a number"
)

// Evaluate prepares the policy for in and returns the client-visible kind of outcome the Perimeter maps
// the decision to (F-G2-08): forwarded, denied, approval_required, or refused on an evaluation error.
func Evaluate(ctx context.Context, in Inputs) (observed, detail string, err error) {
	owner := in.OwnerPolicy
	if owner == "" {
		owner = ownerSilent
		if in.OwnerAllow {
			owner = ownerAllows
		}
	}
	cfg := &config.Config{Policies: map[string]string{"owner.rego": owner}}
	prog, err := config.PreparePolicy(ctx, cfg, "")
	if err != nil {
		// A policy that does not prepare is rejected at load; it is not the evaluation error F-G3-03 describes.
		return "rejected", "prepare: " + err.Error(), nil
	}
	var op any
	if !in.Unknown {
		op = map[string]any{"id": "harness-op", "action": in.Action, "effects": in.Effects, "lineage": []string{in.Action}}
	}
	// The facts mirror the request facts the gate builds (cmd/perimeter/authorize.go requestFacts), with
	// the context as connections.RequestContext.
	factsJSON, err := json.Marshal(map[string]any{
		"version": 1, "kind": "request", "connection": "harness", "service": "harness",
		"operation": op, "parameters": map[string]any{}, "title": harnessTitle,
		"context": connections.RequestContext{Label: config.InitialLabel}, "details": nil,
	})
	if err != nil {
		return "", "", err
	}
	input := config.DecisionInput{
		Facts: factsJSON,
		Authorization: config.AuthorizationInput{Access: config.Access{Level: in.Level}, Reaches: true,
			Effects: []map[string]string{}, Rules: []config.Rule{}, Approved: []string{}, Scope: map[string]any{}},
		Connection: config.ConnectionInput{Contents: config.AudienceAnyone, Sends: "connection",
			Private: []string{}, PublicScope: []string{}},
	}
	var d config.Decision
	if err := prog.Eval(ctx, config.QueryDecision, input, &d); err != nil {
		return "refused", err.Error(), nil
	}
	switch {
	case d.Allow:
		return "forwarded", "allow", nil
	case len(d.Deny) > 0:
		return "denied", strings.Join(d.Deny, "; "), nil
	case len(d.Requirements) > 0:
		ids := make([]string, len(d.Requirements))
		for i, r := range d.Requirements {
			ids[i] = r.ID
		}
		return "approval_required", "requirements: " + strings.Join(ids, ", "), nil
	default:
		return "denied", "policy does not allow this request", nil
	}
}

// Result is one of the five defaults (spec FR-010).
type Result struct {
	Case      string
	FindingID string
	Expected  string
	Observed  string
	Detail    string
	Question  string
	Mismatch  string // set when a denial does not carry the specified text (FR-010, US3 scenario 1)
}

// denialTexts are the texts the direct denials must carry (spec User Story 3 scenario 1; F-G3-02, F-G3-03).
var denialTexts = map[string]string{
	"no-grant":       "This bunker does not have permission for this action.",
	"no-owner-allow": "The owner policy does not allow this request.",
}

// deniedText returns a mismatch message when detail does not contain want, or "".
func deniedText(want, detail string) string {
	if strings.Contains(detail, want) {
		return ""
	}
	return fmt.Sprintf("denial text %q not found in %q", want, detail)
}

// RunDirect evaluates the five policy fail-closed defaults (T034; FR-010, SC-007).
// combine joins the level-ask and level-allow outcomes of the F-G3-04 default: when they differ, the
// observed outcome is the one that differs from expected, so neither level's wrong result is hidden.
func combine(expected, ask, askDetail, allow, allowDetail string) (string, string) {
	if ask == allow {
		return ask, askDetail
	}
	detail := "level ask gave " + ask + " (" + askDetail + "); level allow gave " + allow + " (" + allowDetail + ")"
	if ask != expected {
		return ask, detail
	}
	return allow, detail
}

func RunDirect(ctx context.Context) ([]Result, error) {
	cases := []struct {
		name, finding, expected, question string
		in                                Inputs
	}{
		{"no-grant", "F-G3-02", "denied", "", Inputs{Level: "off", OwnerAllow: true, Effects: []string{"read"}, Action: "items.read"}},
		{"no-owner-allow", "F-G3-03", "denied", "", Inputs{Level: "allow", Effects: []string{"read"}, Action: "items.read"}},
		{"unknown-read", "F-G3-04", "denied", "Q-G3-1", Inputs{Level: "read", OwnerAllow: true, Unknown: true}},
		{"unknown-ask-allow", "F-G3-04", "approval_required", "Q-G3-1", Inputs{Level: "ask", OwnerAllow: true, Unknown: true}},
		{"evaluation-error", "F-G3-03", "refused", "", Inputs{Level: "allow", OwnerPolicy: ownerErrors, Effects: []string{"read"}, Action: "items.read"}},
	}
	var out []Result
	for _, c := range cases {
		observed, detail, err := Evaluate(ctx, c.in)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.name, err)
		}
		if c.name == "unknown-ask-allow" {
			// The default covers both ask and allow (F-G3-04); allow must give the same outcome.
			o2, d2, err := Evaluate(ctx, Inputs{Level: "allow", OwnerAllow: true, Unknown: true})
			if err != nil {
				return nil, fmt.Errorf("%s (allow): %w", c.name, err)
			}
			observed, detail = combine(c.expected, observed, detail, o2, d2)
		}
		res := Result{Case: c.name, FindingID: c.finding, Expected: c.expected, Observed: observed, Detail: detail, Question: c.question}
		if want := denialTexts[c.name]; want != "" && observed == "denied" {
			res.Mismatch = deniedText(want, detail)
		}
		out = append(out, res)
	}
	return out, nil
}
