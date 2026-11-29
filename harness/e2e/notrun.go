package e2e

import (
	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

// allowedNotRun reports whether a not_run end-to-end row is an allowed kind (contracts/cli.md): the
// slow-group approval timeout when --slow was omitted, and the two SC-022 allowances.
func allowedNotRun(id string, slow bool) bool {
	switch id {
	case "e2e/approval/timeout":
		return !slow
	case "e2e/policy/evaluation-error", "e2e/gate-state/audit-backlog":
		return true
	}
	return false
}

// RecordNotRun records every end-to-end row as not_run with reason. It is used when the end-to-end
// precondition is not met (decisions.md D-I-03). Apart from the allowed kinds, these are not allowed
// not_run kinds, so the exit status is 1 and SC-022 is not met.
func RecordNotRun(rows []oracle.Expectation, reason, commit string, slow bool, emit func(report.Record) error) error {
	for _, row := range rows {
		r := report.Record{Preset: row.Preset, OperationID: row.OperationID, FindingID: row.FindingID,
			Expected: row.ExpectedVerdict, Observed: "not_run", Outcome: report.NotRun, Group: row.Group,
			OpenQuestion: row.OpenQuestion, Citation: row.Citation, Reason: reason, PerimeterCommit: commit,
			NotRunAllowed: allowedNotRun(row.ID, slow)}
		if err := emit(r); err != nil {
			return err
		}
	}
	return nil
}
