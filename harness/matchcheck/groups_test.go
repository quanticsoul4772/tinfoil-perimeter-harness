package matchcheck

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

type collect struct{ recs []report.Record }

func (c *collect) add(r report.Record) error {
	if err := r.Check(); err != nil {
		return err
	}
	c.recs = append(c.recs, r)
	return nil
}

func only(c oracle.Catalog, names ...string) oracle.Catalog {
	out := oracle.Catalog{Commit: c.Commit}
	for _, p := range c.Presets {
		for _, n := range names {
			if p.Name == n {
				out.Presets = append(out.Presets, p)
			}
		}
	}
	return out
}

// T027: one record per HTTP and GraphQL operation, except the refused-method ones FR-009 judges.
func TestRunConformingRecordsEveryOperation(t *testing.T) {
	c, ch := loaded(t)
	sub := only(c, "github")
	var got collect
	counts, err := RunConforming(sub, ch, 8, report.PinnedCommit, got.add)
	if err != nil {
		t.Fatal(err)
	}
	want := 0
	for _, op := range sub.Presets[0].Operations {
		if op.Kind != "websocket" && !RefusedMethods[op.Method] {
			want++
		}
	}
	if len(got.recs) != want || counts.Judged+counts.P01 != want {
		t.Errorf("records = %d, counts %+v, want %d", len(got.recs), counts, want)
	}
	self := 0
	for _, r := range got.recs {
		if r.FindingID != "F-G1-21" || r.Expected != "matched_self" {
			t.Fatalf("unexpected record %+v", r)
		}
		if r.Observed == "matched_self" {
			self++
		}
	}
	if self == 0 {
		t.Error("no conforming request matched its own operation")
	}
}

// decisions.md D-I-02: when the preset's shipped connection config serves none of an operation's origins,
// the conforming check records not_run with that reason, not a failure.
func TestUnservedOriginRecordedNotRun(t *testing.T) {
	c, ch := loaded(t)
	op := findOp(t, c, "aws_s3", "AbortMultipartUpload")
	sub := oracle.Catalog{Presets: []oracle.PresetOps{{Name: "aws_s3", Operations: []oracle.Op{op}}}}
	var got collect
	if _, err := RunConforming(sub, ch, 1, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	if len(got.recs) != 1 {
		t.Fatalf("records = %d, want 1", len(got.recs))
	}
	r := got.recs[0]
	if r.Observed != "not_run" || r.NotRunAllowed || !strings.Contains(r.Reason, "shipped connection config serves none") {
		t.Errorf("record = %+v, want not_run (not allowed) with the shipped-config reason", r)
	}
}

// T028: violation rows exist for every FR-004 rule and load through the oracle loader.
func TestViolationRows(t *testing.T) {
	c, ch := loaded(t)
	rows, err := ViolationRows(c, ch)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(rows)
	findings := map[string]bool{}
	for i := 1; i <= 22; i++ {
		findings[oracleID(1, i)] = true
	}
	if _, err := oracle.LoadExpectations(bytes.NewReader(raw), findings); err != nil {
		t.Fatalf("rows do not load: %v", err)
	}
	seen := map[string]int{}
	for _, r := range rows {
		seen[r.FindingID]++
	}
	for _, f := range []string{"F-G1-01", "F-G1-02", "F-G1-05", "F-G1-06", "F-G1-07", "F-G1-09", "F-G1-10", "F-G1-13", "F-G1-15", "F-G1-19", "F-G1-22"} {
		if seen[f] == 0 {
			t.Errorf("no violation row for %s", f)
		}
	}
	if seen["F-G1-09"] < 192 {
		t.Errorf("empty-segment rows = %d, want one per preset (192)", seen["F-G1-09"])
	}
}

// T029: the capture-pattern rows for github pass.
func TestRunViolationsCapturePattern(t *testing.T) {
	c, ch := loaded(t)
	rows, err := ViolationRows(only(c, "github"), ch)
	if err != nil {
		t.Fatal(err)
	}
	var keep []oracle.Expectation
	for _, r := range rows {
		if r.FindingID == "F-G1-02" {
			keep = append(keep, r)
		}
	}
	if len(keep) == 0 {
		t.Fatal("no F-G1-02 row for github")
	}
	var got collect
	if err := RunRows(keep, ch, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	for _, r := range got.recs {
		if r.Outcome != report.Pass {
			t.Errorf("capture-pattern row %s/%s: outcome %s (observed %s, %s)", r.Preset, r.OperationID, r.Outcome, r.Observed, r.Reason)
		}
	}
}

// T030: one allowed and one disallowed request per spelling rule (FR-005, SC-015).
func TestRunSpellings(t *testing.T) {
	c, ch := loaded(t)
	var got collect
	if err := RunSpellings(c, ch, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	per := map[string]int{}
	for _, r := range got.recs {
		per[r.FindingID]++
	}
	for _, f := range []string{"F-G1-11", "F-G1-12", "F-G1-20"} {
		if per[f] != 2 {
			t.Errorf("%s: %d records, want 2 (one allowed, one disallowed)", f, per[f])
		}
	}
	for _, r := range got.recs {
		if r.Outcome != report.Pass {
			t.Errorf("%s %s/%s: outcome %s (observed %s, %s)", r.FindingID, r.Preset, r.OperationID, r.Outcome, r.Observed, r.Reason)
		}
	}
}

// T031: each malformed class is rejected (FR-006, SC-010).
func TestRunMalformed(t *testing.T) {
	var got collect
	if err := RunMalformed("../testdata/malformed", report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	if len(got.recs) != 6 {
		t.Fatalf("records = %d, want 6", len(got.recs))
	}
	for _, r := range got.recs {
		if r.Observed != "rejected" {
			t.Errorf("%s (%s): observed %s, want rejected; %s", r.OperationID, r.FindingID, r.Observed, r.Reason)
		}
	}
}

// T032: 14 sensitive-query presets, three request kinds each, fingerprints only (FR-007, SC-009).
func TestRunSensitive(t *testing.T) {
	c, ch := loaded(t)
	var got collect
	if err := RunSensitive(c, ch, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	presets := map[string]bool{}
	for _, r := range got.recs {
		presets[r.Preset] = true
		if r.Observed != "fingerprint_only" {
			t.Errorf("%s %s: observed %s (%s)", r.Preset, r.OperationID, r.Observed, r.Reason)
		}
		if strings.Contains(r.Reason, sensitiveSample) {
			t.Errorf("%s: a record carries the raw sensitive value", r.Preset)
		}
	}
	if len(presets) != 14 || len(got.recs) != 42 {
		t.Errorf("presets = %d, records = %d, want 14 and 42", len(presets), len(got.recs))
	}
}
