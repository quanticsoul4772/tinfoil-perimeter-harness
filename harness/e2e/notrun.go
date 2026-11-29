package e2e

import (
	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

// RecordNotRun records every end-to-end row as not_run with reason. It is used when the end-to-end
// precondition is not met (decisions.md D-I-03): these are not allowed not_run kinds, so the exit
// status is 1 and SC-022 is not met.
func RecordNotRun(rows []oracle.Expectation, reason, commit string, emit func(report.Record) error) error {
	for _, row := range rows {
		r := report.Record{Preset: row.Preset, OperationID: row.OperationID, FindingID: row.FindingID,
			Expected: row.ExpectedVerdict, Observed: "not_run", Outcome: report.NotRun, Group: row.Group,
			OpenQuestion: row.OpenQuestion, Citation: row.Citation, Reason: reason, PerimeterCommit: commit}
		if err := emit(r); err != nil {
			return err
		}
	}
	return nil
}
