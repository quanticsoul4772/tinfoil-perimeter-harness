package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/record"
	"perimeter-failclosed/sdktinfoil/calls"
)

// checkout is the Perimeter checkout at f3cbf08: PERIMETER_CHECKOUT, else %LOCALAPPDATA%\Temp\perimeter-research\
// confidential-agent-monitor (go commands here run with TEMP under .scratch).
func checkout(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("PERIMETER_CHECKOUT")
	if dir == "" {
		dir = filepath.Join(os.Getenv("LOCALAPPDATA"), "Temp", "perimeter-research", "confidential-agent-monitor")
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatalf("Perimeter checkout %s: %v (set PERIMETER_CHECKOUT)", dir, err)
	}
	return dir
}

// Usage and setup errors exit 2 (contracts/cli.md).
func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"check"},
		{"run", "--out", t.TempDir()},
		{"run", "--perimeter", t.TempDir()},
		{"run", "--perimeter", filepath.Join(t.TempDir(), "missing"), "--out", t.TempDir()},
	} {
		if code := cli(args, io.Discard, io.Discard); code != 2 {
			t.Errorf("cli(%q) = %d, want 2", args, code)
		}
	}
}

type result struct {
	record.Record
}

func readRecords(t *testing.T, path string) []result {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []result
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		var r result
		if err := json.Unmarshal(s.Bytes(), &r); err != nil {
			t.Fatalf("record does not decode: %v: %s", err, s.Bytes())
		}
		out = append(out, r)
	}
	return out
}

// run --perimeter --out writes tinfoil-sdk-results.jsonl and tinfoil-sdk-summary.md (contracts/cli.md). Each call
// runs with credential variants unrecognized and placeholder (FR-006); the shipped-config result and the
// test-supplied result are both recorded (FR-017); the first request is judged and further requests counted
// (FR-016); the 5 operations without an SDK call are not covered (FR-002); the summary has the commit and mismatch
// line and the build-list differences with drift marked (FR-022); the exit status follows contracts/cli.md.
func TestRun(t *testing.T) {
	out := t.TempDir()
	code := cli([]string{"run", "--perimeter", checkout(t), "--out", out}, io.Discard, os.Stderr)
	recs := readRecords(t, filepath.Join(out, "tinfoil-sdk-results.jsonl"))
	sumRaw, err := os.ReadFile(filepath.Join(out, "tinfoil-sdk-summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	sum := string(sumRaw)

	schema, err := record.LoadSchema("../../../specs/003-sdk-coverage/contracts/sdk-result-record.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range recs {
		raw, _ := json.Marshal(r.Record)
		var v any
		_ = json.Unmarshal(raw, &v)
		if err := schema.Validate(v); err != nil {
			t.Errorf("record does not validate: %v: %s", err, raw)
		}
	}

	tab, err := calls.Table()
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ method, source, variant, config string }
	byKey := map[key]result{}
	var notCovered []string
	for _, r := range recs {
		if r.Group != "tinfoil-sdk" {
			t.Errorf("record group %q, want tinfoil-sdk", r.Group)
		}
		if r.Outcome == "not_covered" {
			notCovered = append(notCovered, r.ExpectedOperation)
			continue
		}
		if r.FurtherRequests == nil {
			t.Errorf("%s %s: further_requests not recorded (FR-016)", r.SDKMethod, r.CredentialVariant)
		}
		byKey[key{r.SDKMethod, r.Source, r.CredentialVariant, r.ConnectionConfig}] = r
	}
	judged := map[string]bool{}
	for _, row := range tab.Rows {
		for _, variant := range []string{"unrecognized", "placeholder"} {
			shipped, ok := byKey[key{row.SDKMethod, row.Source, variant, "shipped"}]
			if !ok {
				t.Errorf("%s %s: no shipped-config result (FR-017)", row.SDKMethod, variant)
			} else if shipped.Outcome != "not_judged" || !strings.Contains(shipped.Reason, "FR-017") || shipped.Observed == "" {
				t.Errorf("%s %s shipped: %+v, want not_judged with the FR-017 reason and the observed result",
					row.SDKMethod, variant, shipped.Record)
			}
			supplied, ok := byKey[key{row.SDKMethod, row.Source, variant, "test-supplied"}]
			if !ok {
				t.Errorf("%s %s: no test-supplied result (FR-006, FR-017)", row.SDKMethod, variant)
				continue
			}
			if supplied.Observed == "" {
				t.Errorf("%s %s: no observed result (FR-007)", row.SDKMethod, variant)
			}
			switch row.Match {
			case calltable.MatchOne:
				if supplied.Outcome != "pass" && supplied.Outcome != "fail" {
					t.Errorf("%s %s: outcome %s (%s), want judged", row.SDKMethod, variant, supplied.Outcome, supplied.Reason)
				}
				if supplied.ExpectedOperation != row.OperationID {
					t.Errorf("%s: expected operation %q, want %q", row.SDKMethod, supplied.ExpectedOperation, row.OperationID)
				}
				judged[row.OperationID] = true
			case calltable.MatchNone:
				if supplied.Outcome != "not_judged" && supplied.Outcome != "not_run" {
					t.Errorf("%s %s: outcome %s, want not_judged (FR-005) or not_run (FR-021)", row.SDKMethod, variant, supplied.Outcome)
				}
			}
		}
	}
	if len(judged) != 8 {
		t.Errorf("%d tinfoil operations judged, want 8 (SC-002): %v", len(judged), judged)
	}
	sort.Strings(notCovered)
	want := []string{"chat.input_tokens", "convert.file", "decisions", "messages", "messages.count_tokens"}
	if strings.Join(notCovered, ",") != strings.Join(want, ",") {
		t.Errorf("not covered %v, want %v (FR-002)", notCovered, want)
	}
	if n := 85*2*2 + 5; len(recs) != n {
		t.Errorf("%d records, want %d (85 calls x 2 credential variants x 2 configs, and 5 not covered)", len(recs), n)
	}

	// The build list compared is cmd/perimeter's, the module that builds the perimeter program (decisions.md D-IM-12):
	// tinfoil-go is in it and not in the Tinfoil SDK group's build, so it is listed without a run version and not
	// marked drift.
	if !strings.Contains(sum, "| github.com/tinfoilsh/tinfoil-go | v0.17.0-rc.3.0.20261022181158-836693177e53 |  | no |") {
		t.Errorf("summary does not list cmd/perimeter's tinfoil-go as absent from the run and not drift:\n%s", sum)
	}
	for _, line := range []string{"- Perimeter commit: ", "- Commit mismatch: ", "## Build-list differences",
		"## By connection config", "| SC-002 | 8 of 8 operations with an SDK call judged, 5 of 5 without one reported not covered | pass |",
		"| SC-013 |"} {
		if !strings.Contains(sum, line) {
			t.Errorf("summary lacks %q", line)
		}
	}
	wantCode := 0
	for _, r := range recs {
		if r.Outcome == "fail" {
			wantCode = 1
		}
	}
	if strings.Contains(sum, "- Commit mismatch: yes") || strings.Contains(sum, "| yes |") ||
		!strings.Contains(sum, "- Unserved dials: none") {
		wantCode = 1
	}
	if code != wantCode {
		t.Errorf("exit status %d, want %d per contracts/cli.md for this summary:\n%s", code, wantCode, sum)
	}
}
