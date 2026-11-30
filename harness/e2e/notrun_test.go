package e2e

import (
	"os"
	"strings"
	"testing"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

func e2eRows(t *testing.T) []oracle.Expectation {
	t.Helper()
	rf, err := os.Open("../../docs/research/perimeter-harness-research.md")
	if err != nil {
		t.Fatal(err)
	}
	defer rf.Close()
	findings, err := oracle.ResearchFindingIDs(rf)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../oracle/e2e.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := oracle.LoadExpectations(f, findings)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// T017: the end-to-end rows cover the six FR-008 paths (with one capture case per F-G2-04 trigger class),
// the unclaimed target, the allowed control, the gate-state refusals, egress, the refused methods, the
// policy defaults, the approval outcomes and match-only.
func TestE2ERowsLoad(t *testing.T) {
	rows := e2eRows(t)
	perCase := map[string]int{}
	for _, r := range rows {
		perCase[r.Case]++
		if r.Case == "refusal_path" && (r.ExpectedBody == "" || r.BodySource == "") && r.FindingID != "F-G2-04" {
			t.Errorf("%s: refusal row without an expected body and its source", r.ID)
		}
	}
	// decisions.md D-I-06: the four capture errors with a fixed text carry it from connector/web/http.go
	// at f3cbf08; the other F-G2-04 rows have request-dependent or varying texts and no body.
	fixed := map[string]string{
		"e2e/refusal/capture-url-form":           "invalid upstream request target",
		"e2e/refusal/capture-trailers":           "trailers are refused",
		"e2e/refusal/capture-noncanonical-path":  "the path is not canonical",
		"e2e/refusal/capture-invalid-text":       "the query or headers are not valid UTF-8 text",
	}
	for _, r := range rows {
		if want, ok := fixed[r.ID]; ok && (r.ExpectedBody != want || !strings.HasPrefix(r.BodySource, "connector/web/http.go:")) {
			t.Errorf("%s: expected_body %q (source %q), want %q from connector/web/http.go", r.ID, r.ExpectedBody, r.BodySource, want)
		}
	}
	// FR-008 path 5 (match error) is distinct from path 6 (ambiguity): a selector error returned at
	// connector/web/preset.go:703 (F-G2-06), with the text from core/facts/select.go:33.
	for _, r := range rows {
		if r.ID == "e2e/refusal/match-error" && (r.Preset != "active_campaign" || r.OperationID != "add-blocked-email-domains-to-a-form" ||
			r.ExpectedBody != "the request has no request of the expected type" || !strings.HasPrefix(r.BodySource, "core/facts/select.go:33")) {
			t.Errorf("match-error row is not a distinct selector-error case: %+v", r)
		}
	}
	// FR-017: the end-to-end ambiguity row tests F-G1-01's behavior and carries its open question.
	for _, r := range rows {
		if r.ID == "e2e/refusal/ambiguity" && r.OpenQuestion != "Q-G1-1" {
			t.Errorf("e2e/refusal/ambiguity: open question %q, want Q-G1-1", r.OpenQuestion)
		}
	}
	// violating: the unclaimed target (F-G2-11) and the seven refused-method operations (F-G2-05, FR-009).
	want := map[string]int{"refusal_path": 16, "allowed_control": 2, "gate_state": 3, "policy_default": 5, "approval": 3, "match_only": 1, "violating": 8}
	for c, n := range want {
		if perCase[c] != n {
			t.Errorf("case %s: %d rows, want %d", c, perCase[c], n)
		}
	}
	if len(rows) != 38 {
		t.Errorf("rows = %d, want 38", len(rows))
	}
}

// I3 precondition not met: every end-to-end row is recorded not_run with the reason (not an allowed kind).
func TestRecordNotRun(t *testing.T) {
	rows := e2eRows(t)
	var recs []report.Record
	err := RecordNotRun(rows, "isolation cannot be enforced", report.PinnedCommit, false, func(r report.Record) error {
		if err := r.Check(); err != nil {
			return err
		}
		recs = append(recs, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != len(rows) {
		t.Fatalf("records = %d, want %d", len(recs), len(rows))
	}
	// contracts/cli.md allowed not_run kinds: the slow-group timeout when --slow was omitted, and the two
	// SC-022 allowances (end-to-end evaluation error, audit backlog). Every other row is not allowed.
	allowed := map[string]bool{"approval-timeout": true, "policy-e2e/evaluation-error": true, "audit-backlog": true}
	for _, r := range recs {
		if r.Observed != "not_run" || r.Reason == "" || r.NotRunAllowed != allowed[r.OperationID] {
			t.Errorf("%s/%s: NotRunAllowed %v, want %v (%+v)", r.Preset, r.OperationID, r.NotRunAllowed, allowed[r.OperationID], r)
		}
	}
}

// T024 / SC-022: met only when every default-group end-to-end case ran, except the end-to-end
// evaluation-error case and the audit-backlog case.
func TestSC022(t *testing.T) {
	rows := e2eRows(t)
	ran := func(skip map[string]bool) []report.Record {
		var out []report.Record
		for _, r := range rows {
			rec := report.Record{Preset: r.Preset, OperationID: r.OperationID, FindingID: r.FindingID, Outcome: report.Pass, Observed: r.ExpectedVerdict}
			if skip[r.ID] {
				rec.Outcome, rec.Observed = report.NotRun, "not_run"
			}
			out = append(out, rec)
		}
		return out
	}
	if met, missing := report.SC022(rows, ran(nil)); !met || missing != 0 {
		t.Errorf("all ran: met %v, missing %d", met, missing)
	}
	allowed := map[string]bool{"e2e/policy/evaluation-error": true, "e2e/gate-state/audit-backlog": true}
	if met, _ := report.SC022(rows, ran(allowed)); !met {
		t.Error("only the two allowed cases not run: SC-022 should be met")
	}
	if met, missing := report.SC022(rows, ran(map[string]bool{"e2e/refusal/ambiguity": true})); met || missing != 1 {
		t.Errorf("one refusal case not run: met %v, missing %d", met, missing)
	}	// Two rows share preset, operation and finding (next_cloud dav.files.copy F-G2-05): one record that
	// ran does not cover both.
	if met, missing := report.SC022(rows, ran(map[string]bool{"e2e/method/copy": true})); met || missing != 1 {
		t.Errorf("one of two rows with the same key not run: met %v, missing %d", met, missing)
	}
}
