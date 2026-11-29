package report

import "testing"

func TestOutcome(t *testing.T) {
	cases := []struct {
		name                                string
		kind, expected, observed, question string
		want                                string
	}{
		{"not run is never a pass", "refusal_path", "refused", "not_run", "", NotRun},
		{"exact match passes", "refusal_path", "refused", "refused", "", Pass},
		{"mismatch fails", "refusal_path", "refused", "forwarded", "", Fail},
		{"conforming self match", "conforming", "matched_self", "matched_self", "", Pass},
		{"conforming matched other fails", "conforming", "matched_self", "matched_other", "", Fail},
		{"conforming refused fails", "conforming", "matched_self", "refused", "", Fail},
		{"conforming unknown fails", "conforming", "matched_self", "unknown", "", Fail},
		{"conforming labeled is reported", "conforming", "matched_self", "refused", "Q-G1-1", Reported},
		{"not_matched passes on other", "violating", "not_matched", "matched_other", "", Pass},
		{"not_matched passes on unknown", "violating", "not_matched", "unknown", "", Pass},
		{"not_matched passes on refused", "violating", "not_matched", "refused", "", Pass},
		{"not_matched fails on self", "violating", "not_matched", "matched_self", "", Fail},
	}
	for _, c := range cases {
		if got := Outcome(c.kind, c.expected, c.observed, c.question); got != c.want {
			t.Errorf("%s: Outcome = %q, want %q", c.name, got, c.want)
		}
	}
}

// contracts/cli.md (D-P7-03): 0 when everything that ran passed or was reported and every not_run is an
// allowed kind; 1 on any failure or any other not_run.
func TestExitStatus(t *testing.T) {
	pass := Record{Outcome: Pass}
	reported := Record{Outcome: Reported, OpenQuestion: "Q-G1-1"}
	allowed := Record{Outcome: NotRun, Reason: "P-01", NotRunAllowed: true}
	other := Record{Outcome: NotRun, Reason: "handshake not established"}
	fail := Record{Outcome: Fail}
	cases := []struct {
		name string
		recs []Record
		want int
	}{
		{"all pass", []Record{pass, reported}, 0},
		{"allowed not run", []Record{pass, allowed}, 0},
		{"other not run", []Record{pass, other}, 1},
		{"failure", []Record{pass, fail}, 1},
	}
	for _, c := range cases {
		var s Tally
		for _, r := range c.recs {
			s.Count(r)
		}
		if got := s.ExitStatus(); got != c.want {
			t.Errorf("%s: ExitStatus = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestNotRunNeedsReason(t *testing.T) {
	r := Record{Preset: "-", OperationID: "-", FindingID: "F-G2-01", Expected: "refused", Observed: "not_run",
		Outcome: NotRun, Group: "default", PerimeterCommit: PinnedCommit}
	if err := r.Check(); err == nil {
		t.Error("not_run record without a reason accepted")
	}
	r.Reason = "owner handshake not established"
	if err := r.Check(); err != nil {
		t.Errorf("not_run record with a reason refused: %v", err)
	}
}
