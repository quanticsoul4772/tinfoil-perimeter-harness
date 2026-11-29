package report

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const schemaPath = "../../specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json"

func sampleRecords() []Record {
	return []Record{
		{Preset: "github", OperationID: "repos/get", FindingID: "F-G1-21", Expected: "matched_self", Observed: "matched_self", Outcome: Pass, Group: "default", PerimeterCommit: PinnedCommit},
		{Preset: "-", OperationID: "-", FindingID: "F-G2-01", Expected: "refused", Observed: "not_run", Outcome: NotRun, Group: "default", Reason: "owner handshake not established", PerimeterCommit: PinnedCommit},
		{Preset: "github", OperationID: "x", FindingID: "F-G1-01", Expected: "matched_self", Observed: "refused", Outcome: Reported, Group: "default", OpenQuestion: "Q-G1-1", PerimeterCommit: PinnedCommit},
		{Preset: "-", OperationID: "-", FindingID: "F-G2-12", Expected: "upstream_failed_502", Observed: "upstream_failed_502", Outcome: Pass, Group: "default", PerimeterCommit: PinnedCommit,
			Observation: &Observation{Status: 502, Body: "the upstream request failed", Cause: "allowed"}},
	}
}

func TestWriterRecordsValidateAgainstSchema(t *testing.T) {
	schema, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	w, err := NewWriter(dir, schema, RunInfo{ExpectationsCommit: PinnedCommit, PerimeterCommit: PinnedCommit, Groups: "default"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range sampleRecords() {
		if err := w.Add(r); err != nil {
			t.Fatalf("Add(%+v): %v", r, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"preset", "operation_id", "finding_id", "expected", "observed"} {
			if s, _ := m[field].(string); s == "" {
				t.Errorf("line %d: field %s missing", n, field)
			}
		}
		if err := schema.Validate(m); err != nil {
			t.Errorf("line %d does not validate: %v", n, err)
		}
	}
	if n != len(sampleRecords()) {
		t.Errorf("lines = %d, want %d", n, len(sampleRecords()))
	}
	summary, err := os.ReadFile(filepath.Join(dir, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{PinnedCommit, "F-G1-21", "F-G2-01", "reported", "not_run"} {
		if !strings.Contains(string(summary), want) {
			t.Errorf("summary.md lacks %q", want)
		}
	}
}

// T042 / FR-001: a run against another commit reports the mismatch in the summary.
func TestSummaryReportsMismatch(t *testing.T) {
	schema, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	w, err := NewWriter(dir, schema, RunInfo{ExpectationsCommit: PinnedCommit, PerimeterCommit: "3faf0c56940a4e3cc1bde75fc89d49e24e65a6d3", Groups: "default"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	summary, err := os.ReadFile(filepath.Join(dir, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(summary), "Commit mismatch: yes") {
		t.Errorf("summary does not report the mismatch:\n%s", summary)
	}
}

func TestSchemaRejectsInvalidRecords(t *testing.T) {
	schema, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	bad := []map[string]any{
		{"preset": "p", "operation_id": "o", "finding_id": "F-G1-01", "expected": "refused", "observed": "refused", "group": "default", "perimeter_commit": PinnedCommit},                                  // no outcome
		{"preset": "p", "operation_id": "o", "finding_id": "G1-01", "expected": "refused", "observed": "refused", "outcome": "pass", "group": "default", "perimeter_commit": PinnedCommit},                  // bad finding id
		{"preset": "p", "operation_id": "o", "finding_id": "F-G1-01", "expected": "refused", "observed": "not_run", "outcome": "not_run", "group": "default", "perimeter_commit": PinnedCommit},           // not_run without reason
		{"preset": "p", "operation_id": "o", "finding_id": "F-G1-01", "expected": "refused", "observed": "refused", "outcome": "reported", "group": "default", "perimeter_commit": PinnedCommit},          // reported without question
		{"preset": "p", "operation_id": "o", "finding_id": "F-G1-01", "expected": "nonsense", "observed": "refused", "outcome": "pass", "group": "default", "perimeter_commit": PinnedCommit},             // bad verdict
	}
	for i, m := range bad {
		if err := schema.Validate(m); err == nil {
			t.Errorf("invalid record %d accepted", i)
		}
	}
}

func TestWriterRefusesCredentialValues(t *testing.T) {
	schema, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	secret := "tfm_synthetic_SECRET_123456"
	w, err := NewWriter(t.TempDir(), schema, RunInfo{ExpectationsCommit: PinnedCommit, PerimeterCommit: PinnedCommit, Groups: "default"}, []string{secret})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close() // release results.jsonl so the temporary directory can be removed on Windows
	r := Record{Preset: "-", OperationID: "-", FindingID: "F-G2-12", Expected: "forwarded", Observed: "forwarded", Outcome: Pass, Group: "default", PerimeterCommit: PinnedCommit,
		Observation: &Observation{Status: 200, Body: "echo " + secret, Cause: "allowed"}}
	if err := w.Add(r); err == nil {
		t.Error("record containing a credential value was accepted")
	}
}

// T008: the summary is checked too; a header carrying a credential value makes Close fail.
func TestSummaryRefusesCredentialValues(t *testing.T) {
	schema, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	secret := "tfm_synthetic_SECRET_123456"
	w, err := NewWriter(t.TempDir(), schema, RunInfo{ExpectationsCommit: PinnedCommit, PerimeterCommit: PinnedCommit, Groups: "default"}, []string{secret})
	if err != nil {
		t.Fatal(err)
	}
	w.AddHeader("note " + secret)
	if err := w.Close(); err == nil {
		t.Error("summary containing a credential value was written without an error")
	}
}
