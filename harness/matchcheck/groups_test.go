package matchcheck

import (
	"encoding/base64"
	"bytes"
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	// Of the FR-003 operations, those recorded not_run for a reason other than P-01 are counted apart
	// (BuildSkipped), so the judged count is not overstated.
	skipped := 0
	for _, r := range got.recs {
		if r.Observed == "not_run" && !r.NotRunAllowed {
			skipped++
		}
	}
	if counts.BuildSkipped != skipped {
		t.Errorf("BuildSkipped = %d, want %d", counts.BuildSkipped, skipped)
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

// The conforming builder fills a typed body root (string, not only array) and header_json selectors.
func TestConformingTypedRootAndHeaderJSON(t *testing.T) {
	c, ch := loaded(t)
	cases := [][2]string{{"jira", "addWatcher"}, {"wise", "ottPinVerify"}, {"dropbox", "files.upload"}, {"dropbox", "files.download"}}
	for _, k := range cases {
		op := findOp(t, c, k[0], k[1])
		sub := oracle.Catalog{Presets: []oracle.PresetOps{{Name: k[0], Operations: []oracle.Op{op}}}}
		var got collect
		if _, err := RunConforming(sub, ch, 1, report.PinnedCommit, got.add); err != nil {
			t.Fatal(err)
		}
		if r := got.recs[0]; r.Outcome != report.Pass {
			t.Errorf("%s/%s: observed %s (%s)", k[0], k[1], r.Observed, r.Reason)
		}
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
	// F-G1-22 (FR-004): a document with a second top-level field does not match a single-field operation.
	twoField := 0
	for _, r := range rows {
		if r.FindingID == "F-G1-22" && strings.Contains(string(r.Request), "harness_other") {
			twoField++
			if r.ExpectedVerdict != "not_matched" {
				t.Errorf("%s: expected %s, want not_matched", r.ID, r.ExpectedVerdict)
			}
		}
	}
	if twoField == 0 {
		t.Error("no F-G1-22 row with a second top-level field")
	}
	// F-G1-22: a document whose single top-level field differs from the operation's field does not match.
	otherField := 0
	for _, r := range rows {
		if r.FindingID == "F-G1-22" && strings.Contains(string(r.Request), "harness_field") {
			otherField++
			if r.ExpectedVerdict != "not_matched" {
				t.Errorf("%s: expected %s, want not_matched", r.ID, r.ExpectedVerdict)
			}
		}
	}
	if otherField == 0 {
		t.Error("no F-G1-22 row with a different single field")
	}
	// F-G1-05: every preset with a buildable JSON operation that has present pointers gets a
	// missing-present row on such an operation, not only on its first field-matcher operation.
	presentRow := map[string]bool{}
	for _, r := range rows {
		if r.FindingID == "F-G1-05" && strings.HasSuffix(r.ID, "/present") {
			presentRow[r.Preset] = true
		}
	}
	if len(presentRow) == 0 {
		t.Error("no F-G1-05 missing-present row")
	}
	// F-G1-06 second case: a query key repeated where one string value is expected is refused.
	repeated := 0
	for _, r := range rows {
		if r.FindingID != "F-G1-06" || r.ExpectedVerdict != "refused" {
			continue
		}
		req, err := decodeReq(r.Request)
		if err != nil {
			t.Fatal(err)
		}
		u, _ := url.Parse(req.URL)
		for _, vs := range u.Query() {
			if len(vs) > 1 {
				repeated++
				break
			}
		}
	}
	if repeated == 0 {
		t.Error("no F-G1-06 row with a repeated query key")
	}
	// F-G1-13 base path: for every shipped preset with an {origin} operation, a row whose connection
	// origin option carries a base path the request is not under.
	based := map[string]bool{}
	for _, r := range rows {
		if r.FindingID == "F-G1-13" && strings.HasSuffix(r.ConnectionOrigin, "/harness-base") {
			based[r.Preset] = true
			if r.ExpectedVerdict != "unknown" {
				t.Errorf("%s: expected %s, want unknown", r.ID, r.ExpectedVerdict)
			}
		}
	}
	for _, p := range c.Presets {
		// A preset with an origin set named "origin" uses {origin} for that set, not the option origin.
		var sets struct {
			HTTP struct {
				Origins map[string][]string `json:"origins"`
			} `json:"http"`
		}
		json.Unmarshal(ch.sources[p.Name], &sets)
		if _, isSet := sets.HTTP.Origins["origin"]; isSet {
			continue
		}
		for _, op := range p.Operations {
			if op.Origin == "{origin}" && op.Kind != "websocket" && !RefusedMethods[op.Method] && op.Method != "*" {
				if !based[p.Name] {
					t.Errorf("no F-G1-13 base-path row for %s", p.Name)
				}
				break
			}
		}
	}
	// FR-017: rules under an open question carry its label.
	labels := map[string]string{"F-G1-01": "Q-G1-1", "F-G1-13": "Q-G1-4", "F-G1-22": "Q-G1-6"}
	for _, r := range rows {
		if want, ok := labels[r.FindingID]; ok && r.OpenQuestion != want {
			t.Errorf("%s: open question %q, want %q", r.ID, r.OpenQuestion, want)
		}
	}
	// SC-003: every shipped preset with configured address ranges (F-G1-10, 3) and every shipped preset
	// with an origin set or an origin template (F-G1-13) has a row.
	shippedRows := map[string]map[string]bool{"F-G1-10": {}, "F-G1-13": {}}
	for _, r := range rows {
		if m, ok := shippedRows[r.FindingID]; ok && !strings.HasPrefix(r.Preset, "test_") {
			m[r.Preset] = true
		}
	}
	slots, origins := 0, 0
	for _, p := range c.Presets {
		var d struct {
			HTTP struct {
				Slots   bool                `json:"slots"`
				Origins map[string][]string `json:"origins"`
			} `json:"http"`
		}
		json.Unmarshal(ch.sources[p.Name], &d)
		templated := len(d.HTTP.Origins) > 0
		for _, op := range p.Operations {
			templated = templated || strings.Contains(op.Origin, "{")
		}
		if d.HTTP.Slots {
			slots++
			if !shippedRows["F-G1-10"][p.Name] {
				t.Errorf("no F-G1-10 row for %s", p.Name)
			}
		}
		if templated {
			origins++
			if !shippedRows["F-G1-13"][p.Name] {
				t.Errorf("no F-G1-13 row for %s", p.Name)
			}
		}
	}
	if slots != 3 {
		t.Errorf("shipped presets with http.slots = %d, want 3", slots)
	}
	t.Logf("F-G1-13 shipped presets with an origin set or template: %d", origins)
}

// F-G1-13 for a preset with configured slots: the unmatched host is inside a slot, so the request reaches
// origin matching (not the F-G1-10 address-range refusal).
func TestUnmatchedOriginWithSlots(t *testing.T) {
	c, ch := loaded(t)
	// open_router has concrete slot origins; bamboo_hr has a wildcard slot and an {origin} operation.
	for _, preset := range []string{"open_router", "bamboo_hr"} {
		rows, err := ViolationRows(only(c, preset), ch)
		if err != nil {
			t.Fatal(err)
		}
		var keep []oracle.Expectation
		for _, r := range rows {
			if r.FindingID == "F-G1-13" && r.Preset == preset {
				keep = append(keep, r)
			}
		}
		// The unmatched-host row, plus the base-path row for a preset with an {origin} operation.
		if len(keep) == 0 {
			t.Fatalf("no F-G1-13 row for %s", preset)
		}
		var got collect
		if err := RunRows(keep, ch, report.PinnedCommit, got.add); err != nil {
			t.Fatal(err)
		}
		for _, r := range got.recs {
			if r.Outcome != report.Pass {
				t.Errorf("%s: outcome %s (observed %s, %s)", preset, r.Outcome, r.Observed, r.Reason)
			}
		}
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
	for _, f := range []string{"F-G1-11", "F-G1-12"} {
		if per[f] != 2 {
			t.Errorf("%s: %d records, want 2 (one allowed, one disallowed)", f, per[f])
		}
	}
	// F-G1-20: POST is submit, GET is browse, and "//" is refused.
	if per["F-G1-20"] != 3 {
		t.Errorf("F-G1-20: %d records, want 3 (submit, browse, refused)", per["F-G1-20"])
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
	// A definition rejected for a reason other than the one its class names is not counted as rejected.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "wrong-reason.json"), []byte(`{"finding":"F-G1-18","check":"connection","error_contains":"text no load error contains","preset":{"title":"x","catalog":{"connection":{"http":{"hosts":["api.harness.test"]}}},"http":{"operations":{"items":{"action":"","effects":["read"],"method":"GET","origin":"https://api.harness.test","path":"/items","scope":{}}}}}}`), 0o644)
	var wrong collect
	if err := RunMalformed(dir, report.PinnedCommit, wrong.add); err != nil {
		t.Fatal(err)
	}
	if len(wrong.recs) != 1 || wrong.recs[0].Outcome != report.Fail {
		t.Errorf("rejection for another reason counted as rejected: %+v", wrong.recs)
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
		if r.OperationID == "valid-request" && r.Outcome == report.NotRun {
			continue // checked below
		}
		if r.Observed != "fingerprint_only" {
			t.Errorf("%s %s: observed %s (%s)", r.Preset, r.OperationID, r.Observed, r.Reason)
		}
		if strings.Contains(r.Reason, sensitiveSample) {
			t.Errorf("%s: a record carries the raw sensitive value", r.Preset)
		}
	}
	// The valid variant carries only the sensitive names its operation accepts, so it matches (slack lists
	// token but not code); a preset none of whose HTTP operations accepts a sensitive name (datadog; and
	// slack_socket_mode, where only WebSocket handshakes accept ticket) has no valid request, recorded
	// not_run with that reason.
	for _, r := range got.recs {
		if r.OperationID != "valid-request" {
			continue
		}
		switch {
		case r.Preset == "datadog" || r.Preset == "slack_socket_mode":
			if r.Outcome != report.NotRun || !strings.Contains(r.Reason, "HTTP operations accept none of its sensitive query names") {
				t.Errorf("%s valid-request: %s (%s)", r.Preset, r.Outcome, r.Reason)
			}
		case r.Outcome != report.Pass:
			t.Errorf("%s valid-request: %s (%s)", r.Preset, r.Outcome, r.Reason)
		}
	}
	if len(presets) != 14 || len(got.recs) != 42 {
		t.Errorf("presets = %d, records = %d, want 14 and 42", len(presets), len(got.recs))
	}
}

// SC-003: a preset whose connection cannot be opened still gets its F-G1-09 row (run records it not_run).
func TestViolationRowsBrokenPreset(t *testing.T) {
	ch := NewChecker(map[string][]byte{"broken": []byte(`{"title":`)})
	cat := oracle.Catalog{Presets: []oracle.PresetOps{{Name: "broken", Operations: []oracle.Op{{ID: "x", Method: "GET", Origin: "https://broken.test", Path: "/x", Kind: "http"}}}}}
	rows, err := ViolationRows(cat, ch)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		found = found || (r.Preset == "broken" && r.FindingID == "F-G1-09")
	}
	if !found {
		t.Error("no F-G1-09 row for a preset whose connection cannot be opened")
	}
}

// T032: the valid-request variant counts only when the request matched an operation.
func TestValidVariantMustMatch(t *testing.T) {
	if out, _ := validVariantOutcome(Result{OperationID: ""}); out != report.Fail {
		t.Errorf("unmatched valid request: outcome %s, want fail", out)
	}
	if out, _ := validVariantOutcome(Result{OperationID: "op"}); out != "" {
		t.Errorf("matched valid request: outcome %q, want no override", out)
	}
}

// T031: a malformed definition rejected at a stage other than the one its class names is a failure.
func TestMalformedWrongStage(t *testing.T) {
	dir := t.TempDir()
	// check "web" but the preset does not decode: rejected by catalog.Decode, not by web.Parse.
	os.WriteFile(filepath.Join(dir, "decode.json"), []byte(`{"finding":"F-G1-03","check":"web","preset":{"title":5}}`), 0o644)
	var got collect
	if err := RunMalformed(dir, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	if len(got.recs) != 1 || got.recs[0].Outcome != report.Fail {
		t.Errorf("rejection at another stage counted as a pass: %+v", got.recs)
	}
}

// T027 / FR-017: a conforming request refused as ambiguous is a failure; the conforming check carries no
// open-question label (the F-G1-01 rows test that behavior under Q-G1-1).
func TestConformingAmbiguityIsFailure(t *testing.T) {
	_, ch := loaded(t)
	if err := ch.AddFixtures(); err != nil {
		t.Fatal(err)
	}
	fix, err := oracle.ExtractShipped(fixtureSub(t))
	if err != nil {
		t.Fatal(err)
	}
	var got collect
	if _, err := RunConforming(only(fix, "test_ambiguous"), ch, 1, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	ambiguous := 0
	for _, r := range got.recs {
		if strings.Contains(r.Reason, "more than one reviewed operation") {
			ambiguous++
			if r.OpenQuestion != "" || r.Outcome != report.Fail {
				t.Errorf("%s: open question %q, outcome %s; want none and fail", r.OperationID, r.OpenQuestion, r.Outcome)
			}
		}
	}
	if ambiguous == 0 {
		t.Error("no ambiguous conforming request in test_ambiguous")
	}
}

func fixtureSub(t *testing.T) fs.FS {
	t.Helper()
	sub, err := fs.Sub(fixtureFS, "fixtures")
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

// T045: a capture pattern on a rest capture ({name*}) gets a violating value too.
func TestViolateRestCapture(t *testing.T) {
	c, ch := loaded(t)
	op := findOp(t, c, "g_suite_admin", "directory.orgunits.get.nested")
	conn, err := ch.Conn("g_suite_admin")
	if err != nil {
		t.Fatal(err)
	}
	var d fullDef
	if err := json.Unmarshal(op.Def, &d); err != nil {
		t.Fatal(err)
	}
	if _, ok := violateCapture(conn, op, d); !ok {
		t.Error("no violating request for the rest capture {orgUnitPath*}")
	}
}

// T046: a feature a preset uses but for which no violating request can be built is listed as a row
// that the run records not_run with the reason; T050: later operations are tried before that.
func TestUnbuildableFeatureRecordedNotRun(t *testing.T) {
	ch := NewChecker(map[string][]byte{"broken": []byte(`{"title":`)})
	cat := oracle.Catalog{Presets: []oracle.PresetOps{{Name: "broken", Operations: []oracle.Op{{ID: "x", Method: "GET", Origin: "https://broken.test", Path: "/x/{id}", Kind: "http",
		Def: json.RawMessage(`{"method":"GET","origin":"https://broken.test","path":"/x/{id}","path_patterns":{"id":"[0-9]+"}}`)}}}}}
	rows, err := ViolationRows(cat, ch)
	if err != nil {
		t.Fatal(err)
	}
	var notRun *oracle.Expectation
	for i, r := range rows {
		if r.FindingID == "F-G1-02" && r.NotRun != "" {
			notRun = &rows[i]
		}
	}
	if notRun == nil {
		t.Fatal("no not_run F-G1-02 row for a preset whose connection cannot be opened")
	}
	var got collect
	if err := RunRows([]oracle.Expectation{*notRun}, ch, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	if r := got.recs[0]; r.Outcome != report.NotRun || r.Reason != notRun.NotRun {
		t.Errorf("record %+v, want not_run with reason %q", r, notRun.NotRun)
	}
}

// T050: the F-G1-02 row comes from a later operation when the first capture-pattern operation has no
// violating value (github has many capture-pattern operations; every preset with a buildable one gets a
// row or a not_run row).
func TestCapturePatternRowOrNotRun(t *testing.T) {
	c, ch := loaded(t)
	rows, err := ViolationRows(c, ch)
	if err != nil {
		t.Fatal(err)
	}
	has := map[string]bool{}
	for _, r := range rows {
		if r.FindingID == "F-G1-02" {
			has[r.Preset] = true
		}
	}
	for _, p := range c.Presets {
		for _, op := range p.Operations {
			var d fullDef
			if json.Unmarshal(op.Def, &d) == nil && len(d.PathPatterns) > 0 && op.Kind != "websocket" {
				if !has[p.Name] {
					t.Errorf("%s uses path_patterns but has no F-G1-02 row or not_run row", p.Name)
				}
				break
			}
		}
	}
}

// T049: fingerprint_only needs the sensitive key's own value fingerprinted and no encoded raw value.
func TestSensitiveObserved(t *testing.T) {
	keys := []string{"api_key"}
	if got, _ := sensitiveObserved(`{"query":{"api_key":["sha256:ab"]}}`, keys); got != "fingerprint_only" {
		t.Errorf("fingerprinted key: %s", got)
	}
	if got, _ := sensitiveObserved(`{"query":{"other":["sha256:ab"],"api_key":["x"]}}`, keys); got == "fingerprint_only" {
		t.Error("a fingerprint on another key counted as the sensitive key's")
	}
	enc := base64.StdEncoding.EncodeToString([]byte(sensitiveSample))
	if got, _ := sensitiveObserved(`{"query":{"api_key":["sha256:ab"]},"h":"`+enc+`"}`, keys); got != "raw_value_seen" {
		t.Errorf("base64 raw value: %s", got)
	}
}

// F-G1-02: an exclusion pattern rejects only its excluded literal ("me", "search", "$count"); the
// violating candidates include that literal, and "[^:]+" gets a value with ":".
func TestExcludedLiteralCandidates(t *testing.T) {
	for pat, want := range map[string]string{
		`[^m].*|m(?:|[^e].*|e.+)`: "me",
		`[^s].*|s(?:|[^e].*|e(?:|[^a].*|a(?:|[^r].*|r(?:|[^c].*|c(?:|[^h].*|h.+)))))`: "search",
		`[^\$].*|\$(?:|[^c].*|c(?:|[^o].*|o(?:|[^u].*|u(?:|[^n].*|n(?:|[^t].*|t.+)))))`: "$count",
		`[^:]+`: "",
	} {
		re := regexp.MustCompile(`\A(?:` + pat + `)\z`)
		found := false
		for _, c := range violatingCandidates(pat) {
			if !re.MatchString(c) && (want == "" || c == want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no violating candidate (want %q) in %v", pat, want, violatingCandidates(pat))
		}
	}
}

// F-G1-05: a field required absent (null) is violated by sending it.
func TestViolateNullField(t *testing.T) {
	d := fullDef{opDef: opDef{Body: "json", Fields: map[string]any{"/web_search_options": nil}}}
	req, ok := violateFields(&Req{Method: "POST", URL: "https://x.test/v1", Body: []byte(`{}`)}, d)
	if !ok || !strings.Contains(string(req.Body), "web_search_options") {
		t.Errorf("null-required field not violated: ok %v, body %s", ok, func() string {
			if req == nil {
				return ""
			}
			return string(req.Body)
		}())
	}
}

// F-G1-22 field rule: when a preset's first GraphQL operation has no named field, a later operation with
// a named field still gets the field-mismatch row.
func TestGraphQLFieldRowFromLaterOperation(t *testing.T) {
	_, ch := loaded(t)
	if err := ch.AddFixtures(); err != nil {
		t.Fatal(err)
	}
	fix, err := oracle.ExtractShipped(fixtureSub(t))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ViolationRows(only(fix, "test_graphql_fields"), ch)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		found = found || (r.FindingID == "F-G1-22" && r.OperationID == "named-field" && strings.Contains(string(r.Request), "harness_field"))
	}
	if !found {
		t.Error("no field-mismatch row for the later named-field operation")
		for _, r := range rows {
			if r.Preset == "test_graphql_fields" {
				t.Logf("row %s %s %s", r.ID, r.NotRun, r.Request)
			}
		}
	}
}

// F-G1-05 present: the violating body is the conforming body with the first present pointer removed, so
// the other required values stay.
func TestViolatePresentKeepsConformingBody(t *testing.T) {
	d := fullDef{opDef: opDef{Body: "json", Present: []string{"/p1", "/p2"}}}
	req, ok := violatePresent(&Req{Method: "POST", URL: "https://x.test/v1", Body: []byte(`{"sel":"v","p1":"x","p2":"y"}`)}, d)
	if !ok {
		t.Fatal("no violation")
	}
	var got map[string]any
	json.Unmarshal(req.Body, &got)
	if _, has := got["p1"]; has || got["sel"] != "v" || got["p2"] != "y" {
		t.Errorf("body %s, want sel and p2 kept and p1 removed", req.Body)
	}
}

// D-I-02 for violation rows: a row whose request the connection refuses because it does not serve the host
// did not exercise its rule; the run records it not_run, not pass.
func TestViolationRowUnservedHostNotRun(t *testing.T) {
	_, ch := loaded(t)
	if err := ch.AddFixtures(); err != nil {
		t.Fatal(err)
	}
	req := encodeReq(&Req{Method: "GET", URL: "https://unserved.example.org/harness//empty-segment"})
	row := oracle.Expectation{ID: "F-G1-09/test_slots/-/0", FindingID: "F-G1-09", Preset: "test_slots", OperationID: "-", Case: "violating", Request: req, ExpectedVerdict: "refused", Group: "default"}
	var got collect
	if err := RunRows([]oracle.Expectation{row}, ch, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	if r := got.recs[0]; r.Outcome != report.NotRun || !strings.Contains(r.Reason, "does not serve") {
		t.Errorf("record %s (%s), want not_run with the unserved-host reason", r.Outcome, r.Reason)
	}
}

// F-G1-15 tests exactly a host:port the wildcard slot does not cover, so its "does not serve" refusal is the
// rule's result, not an unexercised row; and violation rows for aws_s3 are built from operations whose
// host the shipped config serves.
func TestUnservedHostRowsByRule(t *testing.T) {
	c, ch := loaded(t)
	rows, err := ViolationRows(only(c, "aws_s3"), ch)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fixtureRows {
		if f.finding == "F-G1-15" {
			rows = append(rows, oracle.Expectation{ID: "F-G1-15/" + f.preset, FindingID: f.finding, Preset: f.preset, OperationID: f.op,
				Case: "violating", Request: encodeReq(&Req{Method: f.method, URL: f.url}), ExpectedVerdict: f.verdict, Group: "default"})
		}
	}
	var got collect
	if err := RunRows(rows, ch, report.PinnedCommit, got.add); err != nil {
		t.Fatal(err)
	}
	for _, r := range got.recs {
		if r.FindingID == "F-G1-15" && r.Outcome != report.Pass {
			t.Errorf("F-G1-15: %s (%s)", r.Outcome, r.Reason)
		}
		if r.Preset == "aws_s3" && strings.Contains(r.Reason, "does not serve") {
			t.Errorf("aws_s3 %s %s: row built on an unserved host", r.FindingID, r.OperationID)
		}
	}
}

// T046 for F-G1-07: query-key rules (closed, open_params, templated key) a preset uses with no buildable
// operation are listed as not_run rows.
func TestUnbuildableQueryRulesRecordedNotRun(t *testing.T) {
	ch := NewChecker(map[string][]byte{"broken": []byte(`{"title":`)})
	cat := oracle.Catalog{Presets: []oracle.PresetOps{{Name: "broken", Operations: []oracle.Op{
		{ID: "open", Method: "GET", Origin: "https://broken.test", Path: "/a", Kind: "http", Def: json.RawMessage(`{"method":"GET","path":"/a","open_params":true}`)},
		{ID: "tmpl", Method: "GET", Origin: "https://broken.test", Path: "/b", Kind: "http", Def: json.RawMessage(`{"method":"GET","path":"/b","params":["filter[{field}]"]}`)},
	}}}}
	rows, err := ViolationRows(cat, ch)
	if err != nil {
		t.Fatal(err)
	}
	ops := map[string]bool{}
	for _, r := range rows {
		if r.FindingID == "F-G1-07" && r.NotRun != "" {
			ops[r.OperationID] = true
		}
	}
	if !ops["open"] || !ops["tmpl"] {
		t.Errorf("F-G1-07 not_run rows for %v, want open and tmpl", ops)
	}
}
