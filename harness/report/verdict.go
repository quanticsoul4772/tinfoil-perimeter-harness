// Package report turns observations into result records, validates them against
// contracts/result-record.schema.json, and writes results.jsonl and summary.md.
package report

import (
	"errors"
	"fmt"

	"perimeter-failclosed/harness/oracle"
)

// PinnedCommit is the commit the expectations were derived from (F-G7-01).
const PinnedCommit = oracle.PinnedCommit

// Outcomes (data-model.md Outcome; decisions.md D-P7-04).
const (
	Pass     = "pass"
	Fail     = "fail"
	NotRun   = "not_run"
	Reported = "reported"
)

// Observation is what an end-to-end case saw (data-model.md Observation).
type Observation struct {
	Status               int    `json:"status"`
	Body                 string `json:"body"`
	UpstreamContacted    bool   `json:"upstream_contacted"`
	CredentialAtUpstream bool   `json:"credential_at_upstream"`
	Cause                string `json:"cause"`
}

// Record is one line of results.jsonl.
type Record struct {
	Preset          string       `json:"preset"`
	OperationID     string       `json:"operation_id"`
	FindingID       string       `json:"finding_id"`
	Expected        string       `json:"expected"`
	Observed        string       `json:"observed"`
	Outcome         string       `json:"outcome"`
	Group           string       `json:"group"`
	OpenQuestion    string       `json:"open_question,omitempty"`
	Reason          string       `json:"reason,omitempty"`
	Citation        string       `json:"citation,omitempty"`
	PerimeterCommit string       `json:"perimeter_commit"`
	Observation     *Observation `json:"observation,omitempty"`

	// NotRunAllowed marks a not_run result of a kind contracts/cli.md allows without failing the
	// exit status (P-01 operations, the slow-group timeout without --slow, the SC-022 allowances).
	NotRunAllowed bool `json:"-"`
}

// Outcome applies data-model.md's rules to one result. kind is the expectation's case.
func Outcome(kind, expected, observed, openQuestion string) string {
	switch {
	case observed == "not_run":
		return NotRun
	case expected == "not_matched":
		switch observed {
		case "matched_other", "unknown", "refused":
			return Pass
		}
		return Fail
	case observed == expected:
		return Pass
	case kind == "conforming" && openQuestion != "":
		switch observed {
		case "matched_other", "refused", "unknown":
			return Reported
		}
	}
	return Fail
}

// Check enforces the record rules that do not depend on the schema file.
func (r Record) Check() error {
	switch r.Outcome {
	case Pass, Fail, Reported, NotRun:
	default:
		return fmt.Errorf("outcome %q is not pass, fail, not_run or reported", r.Outcome)
	}
	if (r.Outcome == NotRun) != (r.Observed == "not_run") {
		return errors.New("outcome not_run and observed not_run must go together")
	}
	if r.Outcome == NotRun && r.Reason == "" {
		return errors.New("a not_run record needs a reason")
	}
	if r.Outcome == Reported && r.OpenQuestion == "" {
		return errors.New("a reported record needs an open-question label")
	}
	return nil
}

// Tally counts outcomes per finding ID and decides the exit status.
type Tally struct {
	ByFinding       map[string]map[string]int
	Total           map[string]int
	DisallowedSkips int
}

// Count adds one record.
func (t *Tally) Count(r Record) {
	if t.ByFinding == nil {
		t.ByFinding = map[string]map[string]int{}
		t.Total = map[string]int{}
	}
	if t.ByFinding[r.FindingID] == nil {
		t.ByFinding[r.FindingID] = map[string]int{}
	}
	t.ByFinding[r.FindingID][r.Outcome]++
	t.Total[r.Outcome]++
	if r.Outcome == NotRun && !r.NotRunAllowed {
		t.DisallowedSkips++
	}
}

// ExitStatus is 0 when nothing failed and every not_run is an allowed kind, else 1 (contracts/cli.md).
func (t *Tally) ExitStatus() int {
	if t.Total[Fail] > 0 || t.DisallowedSkips > 0 {
		return 1
	}
	return 0
}
