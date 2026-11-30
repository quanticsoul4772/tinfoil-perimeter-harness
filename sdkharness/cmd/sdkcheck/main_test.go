package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"perimeter-failclosed/sdkcore/drift"
	"perimeter-failclosed/sdkcore/record"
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

// Usage and setup errors exit 2 (contracts/cli.md): no command, another command, a missing flag, a missing
// checkout, an unknown group, and the groups whose checks tasks.md T039 and T045 add.
func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"check"},
		{"run", "--out", t.TempDir()},
		{"run", "--perimeter", t.TempDir()},
		{"run", "--perimeter", filepath.Join(t.TempDir(), "missing"), "--out", t.TempDir(), "--groups", "sdk"},
		{"run", "--perimeter", t.TempDir(), "--out", t.TempDir(), "--groups", "sdk,other"},
		{"run", "--perimeter", t.TempDir(), "--out", t.TempDir(), "--groups", "attestation"},
		{"run", "--perimeter", t.TempDir(), "--out", t.TempDir(), "--groups", "mcp"},
	} {
		if code := cli(args, io.Discard, io.Discard); code != 2 {
			t.Errorf("cli(%q) = %d, want 2", args, code)
		}
	}
}

// The exit status follows contracts/cli.md: 1 for a fail record, an invalid record, a commit mismatch, build-list
// drift on the Perimeter's path or an unserved dial; else 0.
func TestExitStatus(t *testing.T) {
	onPath := []drift.Diff{{Module: "golang.org/x/net", Perimeter: "v0.60.0", Run: "v0.63.0", Drift: true}}
	offPath := []drift.Diff{{Module: "golang.org/x/text", Perimeter: "v0.30.0", Run: "v0.31.0"}}
	for _, c := range []struct {
		name string
		o    outcome
		want int
	}{
		{"clean", outcome{commit: expectationsCommit, diffs: offPath}, 0},
		{"fail record", outcome{commit: expectationsCommit, failed: true}, 1},
		{"invalid record", outcome{commit: expectationsCommit, invalid: true}, 1},
		{"commit mismatch", outcome{commit: "0123456789abcdef0123456789abcdef01234567"}, 1},
		{"drift", outcome{commit: expectationsCommit, diffs: onPath}, 1},
		{"unserved dial", outcome{commit: expectationsCommit, unserved: []string{"example.net:443"}}, 1},
	} {
		if got := c.o.code(); got != c.want {
			t.Errorf("%s: exit %d, want %d", c.name, got, c.want)
		}
	}
}

func readRecords(t *testing.T, path string) []record.Record {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []record.Record
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		var r record.Record
		if err := json.Unmarshal(s.Bytes(), &r); err != nil {
			t.Fatalf("record does not decode: %v: %s", err, s.Bytes())
		}
		out = append(out, r)
	}
	return out
}

// run --perimeter --out --groups sdk writes sdk-results.jsonl and sdk-summary.md (contracts/cli.md; FR-019); every
// record validates against the schema; the summary has the commit and mismatch lines, the checks, every fail record,
// the Vertex-client GenAI rows and the build-list differences with on-path ones marked drift (FR-022); the Tinfoil SDK
// group's results in the same --out are counted in the checks across both groups (SC-001); the exit status is the
// one contracts/cli.md gives for that summary.
func TestRunSDKGroup(t *testing.T) {
	out := t.TempDir()
	zero := 0
	tin := record.Record{Group: "tinfoil-sdk", Outcome: "pass", PerimeterCommit: expectationsCommit, Citation: "F-S3-03",
		Preset: "tinfoil", SDKModule: "github.com/openai/openai-go/v3", SDKVersion: "v3.42.0", SDKMethod: "Models.List",
		Source: "model.go:1", CredentialVariant: "placeholder", ConnectionConfig: "test-supplied",
		ExpectedOperation: "models.list", Observed: "models.list", FurtherRequests: &zero}
	raw, _ := json.Marshal(tin)
	if err := os.WriteFile(filepath.Join(out, "tinfoil-sdk-results.jsonl"), append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	code := cli([]string{"run", "--perimeter", checkout(t), "--out", out, "--groups", "sdk"}, io.Discard, os.Stderr)
	recs := readRecords(t, filepath.Join(out, "sdk-results.jsonl"))
	sumRaw, err := os.ReadFile(filepath.Join(out, "sdk-summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	sum := string(sumRaw)

	schema, err := record.LoadSchema("../../../specs/003-sdk-coverage/contracts/sdk-result-record.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	for _, r := range recs {
		if r.Group != "sdk" {
			t.Errorf("record group %q, want sdk", r.Group)
		}
		if r.PerimeterCommit != expectationsCommit {
			t.Errorf("record perimeter_commit %q", r.PerimeterCommit)
		}
		raw, _ := json.Marshal(r)
		var v any
		_ = json.Unmarshal(raw, &v)
		if err := schema.Validate(v); err != nil {
			t.Errorf("record does not validate: %v: %s", err, raw)
		}
		if r.Outcome == "fail" {
			failed = true
			if !strings.Contains(sum, "| "+r.SDKMethod+" | "+r.Source+" | "+r.Preset+" |") {
				t.Errorf("summary does not list fail record %s %s %s", r.SDKMethod, r.Source, r.Preset)
			}
		}
	}
	if len(recs) < 2126*2 {
		t.Errorf("%d records, want at least %d (2,126 rows x 2 credential variants)", len(recs), 2126*2)
	}
	for _, line := range []string{"- Perimeter commit: " + expectationsCommit, "- Commit mismatch: no",
		"## Checks", "| SC-001 | 10 of 10 SDKs with a judged call across both groups", "| SC-003 |", "| FR-018 |",
		"| SC-009 |", "| SC-010 |", "| FR-004 |", "| SC-012 |", "| SC-013 |", "| SC-015 |", "| SC-016 |", "| SC-008 |",
		"| SC-017 |", "## Fail records", "## GenAI rows sent through the Vertex AI client (D-IM-15)",
		"## Build-list differences", "| golang.org/x/net | v0.60.0 | v0.63.0 | yes |"} {
		if !strings.Contains(sum, line) {
			t.Errorf("summary lacks %q", line)
		}
	}
	want := 0
	if failed || strings.Contains(sum, "- Commit mismatch: yes") || strings.Contains(sum, "| yes |") ||
		!strings.Contains(sum, "- Unserved dials: none") {
		want = 1
	}
	if code != want {
		t.Errorf("exit status %d, want %d per contracts/cli.md for this summary", code, want)
	}
	if t.Failed() {
		t.Logf("summary:\n%s", sum)
	}
}
