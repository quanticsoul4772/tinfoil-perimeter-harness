package e2e

import (
	"os"
	"testing"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

func e2eRows(t *testing.T) []oracle.Expectation {
	t.Helper()
	rf, err := os.Open("../../../perimeter-harness-research.md")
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
	err := RecordNotRun(rows, "isolation cannot be enforced", report.PinnedCommit, func(r report.Record) error {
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
	for _, r := range recs {
		if r.Observed != "not_run" || r.NotRunAllowed || r.Reason == "" {
			t.Errorf("%s/%s: %+v", r.Preset, r.OperationID, r)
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
	}
}
