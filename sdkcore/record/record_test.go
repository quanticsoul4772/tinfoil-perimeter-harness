package record

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const schemaPath = "../../specs/003-sdk-coverage/contracts/sdk-result-record.schema.json"

const commit = "f3cbf08f2959782e496a37b97cda0b94497e4def"

var pinned = map[string]string{"github.com/openai/openai-go/v3": "v3.108.0"}

func sdkRecord() Record {
	zero := 0
	return Record{Group: "sdk", Outcome: "pass", PerimeterCommit: commit, Citation: "F-S6-03", Preset: "openai",
		SDKModule: "github.com/openai/openai-go/v3", SDKVersion: "v3.108.0", SDKMethod: "Models.List",
		Source: "model.go:61", CredentialVariant: "placeholder", ConnectionConfig: "shipped",
		ExpectedOperation: "models.list", ExpectedEffects: []string{"read"}, Observed: "models.list",
		FurtherRequests: &zero}
}

func newWriter(t *testing.T, prefix string) (*Writer, string) {
	t.Helper()
	s, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	w, err := Create(dir, prefix, s, pinned)
	if err != nil {
		t.Fatal(err)
	}
	return w, dir
}

// Records validate against contracts/sdk-result-record.schema.json.
func TestSchemaRules(t *testing.T) {
	w, _ := newWriter(t, PrefixSDK)
	defer w.Close(Summary{})
	if err := w.Write(sdkRecord()); err != nil {
		t.Fatalf("valid SDK record: %v", err)
	}
	r := sdkRecord()
	r.Outcome = "maybe"
	if w.Write(r) == nil {
		t.Fatal("outcome maybe accepted")
	}
	r = sdkRecord()
	r.Outcome, r.Reason = "not_judged", ""
	if w.Write(r) == nil {
		t.Fatal("not_judged without reason accepted")
	}
	r = sdkRecord()
	r.Source = ""
	if w.Write(r) == nil {
		t.Fatal("SDK record without source accepted")
	}
	r = sdkRecord()
	r.FurtherRequests = nil
	if w.Write(r) == nil {
		t.Fatal("SDK record without further_requests accepted")
	}
	// A not-covered record has no SDK call, so the SDK-call fields are not required (spec FR-002, FR-014).
	nc := Record{Group: "sdk", Outcome: "not_covered", Reason: "no package in the v1 Google SDKs",
		PerimeterCommit: commit, Citation: "D-SP-02", Preset: "google_ads"}
	if err := w.Write(nc); err != nil {
		t.Fatalf("not_covered record: %v", err)
	}
	att := Record{Group: "attestation", Outcome: "not_run", Reason: "needs a verified document",
		PerimeterCommit: commit, Citation: "F-S4-03", Refusal: "attestation has expired",
		ExpectedText: "attestation has expired"}
	if err := w.Write(att); err != nil {
		t.Fatalf("attestation not_run record: %v", err)
	}
}

// sdk_version must equal the pinned version (spec SC-015).
func TestPinnedVersion(t *testing.T) {
	w, _ := newWriter(t, PrefixSDK)
	defer w.Close(Summary{})
	r := sdkRecord()
	r.SDKVersion = "v3.109.0"
	if err := w.Write(r); err == nil || !strings.Contains(err.Error(), "pinned") {
		t.Fatalf("unpinned version: err = %v, want a pinned-version error", err)
	}
}

// A call not run under FR-021 carries a reason (spec SC-016).
func TestNotRunCarriesReason(t *testing.T) {
	w, _ := newWriter(t, PrefixSDK)
	defer w.Close(Summary{})
	r := sdkRecord()
	r.Outcome, r.Reason = "not_run", ""
	if w.Write(r) == nil {
		t.Fatal("not_run without reason accepted")
	}
	r.Reason = "required argument cannot be filled"
	if err := w.Write(r); err != nil {
		t.Fatalf("not_run with reason: %v", err)
	}
}

// The writer writes <out>/<prefix>-results.jsonl and <out>/<prefix>-summary.md; the summary counts outcomes per
// group and per SDK or preset, FR-021 not-run calls per SDK, unserved dials and the commit and mismatch line.
func TestFilesAndSummary(t *testing.T) {
	w, dir := newWriter(t, PrefixTinfoilSDK)
	r := sdkRecord()
	r.Group = "tinfoil-sdk"
	pass := r
	notRun := r
	notRun.Outcome, notRun.Reason = "not_run", "sends no request"
	for _, rec := range []Record{pass, notRun} {
		if err := w.Write(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(Summary{ExpectationsCommit: commit, PerimeterCommit: commit,
		Unserved: []string{"unserved.example.org:443"}}); err != nil {
		t.Fatal(err)
	}
	lines, err := os.ReadFile(filepath.Join(dir, "tinfoil-sdk-results.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(lines), "\n"); n != 2 {
		t.Fatalf("%d records in results, want 2", n)
	}
	sum, err := os.ReadFile(filepath.Join(dir, "tinfoil-sdk-summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Perimeter commit: " + commit, "Commit mismatch: no",
		"| tinfoil-sdk | 1 | 0 | 0 | 1 | 0 |",
		"| github.com/openai/openai-go/v3 | 1 | 0 | 0 | 1 | 0 |",
		"FR-021 not-run calls: github.com/openai/openai-go/v3 1",
		"Unserved dials: unserved.example.org:443",
	} {
		if !strings.Contains(string(sum), want) {
			t.Errorf("summary lacks %q:\n%s", want, sum)
		}
	}
	for _, name := range []string{"results.jsonl", "summary.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("writer created spec 002's %s", name)
		}
	}
}

// Only spec 003's two prefixes are accepted, so spec 002's files are never written (spec FR-019).
func TestRejectsOtherPrefixes(t *testing.T) {
	s, err := LoadSchema(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Create(t.TempDir(), "", s, pinned); err == nil {
		t.Fatal("empty prefix accepted")
	}
	if _, err := Create(t.TempDir(), "results", s, pinned); err == nil {
		t.Fatal("prefix results accepted")
	}
}

// A commit other than the expectations commit is reported as a mismatch.
func TestMismatchLine(t *testing.T) {
	w, dir := newWriter(t, PrefixSDK)
	if err := w.Close(Summary{ExpectationsCommit: commit, PerimeterCommit: "0123456789abcdef0123456789abcdef01234567"}); err != nil {
		t.Fatal(err)
	}
	sum, _ := os.ReadFile(filepath.Join(dir, "sdk-summary.md"))
	if !strings.Contains(string(sum), "Commit mismatch: yes") {
		t.Fatalf("summary lacks the mismatch line:\n%s", sum)
	}
}

// The summary counts SDK call results per connection config, so results under a test-supplied config are shown as
// such (spec SC-013), and lists the command's checks with their result (spec SC-002; data-model.md Summary).
func TestConnectionConfigTableAndChecks(t *testing.T) {
	w, dir := newWriter(t, PrefixTinfoilSDK)
	r := sdkRecord()
	r.Group = "tinfoil-sdk"
	shipped := r
	shipped.Outcome, shipped.Reason = "not_judged", "the shipped config serves none of the SDK's hosts (FR-017)"
	supplied := r
	supplied.ConnectionConfig = "test-supplied"
	for _, rec := range []Record{shipped, supplied} {
		if err := w.Write(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(Summary{ExpectationsCommit: commit, PerimeterCommit: commit,
		Checks: []Check{{Name: "SC-002", Text: "8 of 8 operations with an SDK call judged", Pass: true}}}); err != nil {
		t.Fatal(err)
	}
	sum, _ := os.ReadFile(filepath.Join(dir, "tinfoil-sdk-summary.md"))
	for _, want := range []string{
		"## By connection config",
		"| shipped | 0 | 0 | 1 | 0 | 0 |",
		"| test-supplied | 1 | 0 | 0 | 0 | 0 |",
		"## Checks",
		"| SC-002 | 8 of 8 operations with an SDK call judged | pass |",
	} {
		if !strings.Contains(string(sum), want) {
			t.Errorf("summary lacks %q:\n%s", want, sum)
		}
	}
}

// The summary lists every fail record with its SDK, method, expected operation and observed result, and the
// sections a command adds, such as the Vertex-client GenAI rows (contracts/cli.md; decisions.md D-IM-15, D-IM-22).
func TestFailRecordsAndSections(t *testing.T) {
	w, dir := newWriter(t, PrefixSDK)
	fail := sdkRecord()
	fail.Outcome, fail.Observed = "fail", "models.retrieve"
	for _, r := range []Record{sdkRecord(), fail} {
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(Summary{ExpectationsCommit: commit, PerimeterCommit: commit,
		Sections: []Section{{Title: "Vertex-client GenAI rows", Lines: []string{"- Batches.Create (batches.go:1017)"}}}}); err != nil {
		t.Fatal(err)
	}
	sum, _ := os.ReadFile(filepath.Join(dir, "sdk-summary.md"))
	for _, want := range []string{
		"## Fail records\n\n| SDK | Method | Source | Preset | Credential variant | Connection config | Expected operation | Observed |\n|---|---|---|---|---|---|---|---|\n" +
			"| github.com/openai/openai-go/v3 v3.108.0 | Models.List | model.go:61 | openai | placeholder | shipped | models.list | models.retrieve |\n",
		"## Vertex-client GenAI rows\n\n- Batches.Create (batches.go:1017)\n",
	} {
		if !strings.Contains(string(sum), want) {
			t.Errorf("summary lacks %q:\n%s", want, sum)
		}
	}
	w2, dir2 := newWriter(t, PrefixSDK)
	if err := w2.Write(sdkRecord()); err != nil {
		t.Fatal(err)
	}
	if err := w2.Close(Summary{ExpectationsCommit: commit, PerimeterCommit: commit}); err != nil {
		t.Fatal(err)
	}
	sum2, _ := os.ReadFile(filepath.Join(dir2, "sdk-summary.md"))
	if !strings.Contains(string(sum2), "## Fail records\n\nnone\n") {
		t.Errorf("summary with no fail record lacks \"## Fail records\" none:\n%s", sum2)
	}
}
