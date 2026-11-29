package report

import "perimeter-failclosed/harness/oracle"

// sc022Allowed are the two end-to-end cases the plan allows to be not run (spec SC-007, SC-019, SC-022).
var sc022Allowed = map[string]bool{"e2e/policy/evaluation-error": true, "e2e/gate-state/audit-backlog": true}

// SC022 reports whether every default-group end-to-end case ran, except the two allowed cases, and how
// many required cases did not run (T024). rows are the end-to-end expectation rows; recs are the run's
// records, matched to rows by preset, operation ID and finding ID.
func SC022(rows []oracle.Expectation, recs []Record) (met bool, missing int) {
	ran := map[[3]string]bool{}
	for _, r := range recs {
		if r.Outcome != NotRun {
			ran[[3]string{r.Preset, r.OperationID, r.FindingID}] = true
		}
	}
	for _, row := range rows {
		if row.Group != "default" || sc022Allowed[row.ID] {
			continue
		}
		if !ran[[3]string{row.Preset, row.OperationID, row.FindingID}] {
			missing++
		}
	}
	return missing == 0, missing
}
