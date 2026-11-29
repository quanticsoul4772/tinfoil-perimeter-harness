package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"

	"perimeter-failclosed/harness/matchcheck"
	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/policycheck"
	"perimeter-failclosed/harness/report"
)

// Paths of the oracle files, relative to the repository root the harness runs from.
var (
	violationsPath = "harness/oracle/violations.json"
	malformedDir   = "harness/testdata/malformed"
)

// runMatcher runs the in-process matcher checks: conforming requests (T027), violation rows (T029),
// spellings (T030), malformed definitions (T031) and sensitive query names (T032).
func runMatcher(ctx *runContext) error {
	checkout, sources, err := matchcheck.LoadShipped()
	if err != nil {
		return err
	}
	if d := report.CompareCatalog(ctx.catalog, checkout); d.Empty() {
		ctx.writer.AddHeader(fmt.Sprintf("Catalog differences from the stored f3cbf08 catalog: none (%d presets)", len(checkout.Presets)))
	} else {
		ctx.writer.AddHeader(fmt.Sprintf("Catalog differences from the stored f3cbf08 catalog: missing presets %v, extra presets %v, missing operations %d, extra operations %d",
			d.MissingPresets, d.ExtraPresets, len(d.MissingOperations), len(d.ExtraOperations)))
	}
	ch := matchcheck.NewChecker(sources)
	emit := ctx.writer.Add
	counts, err := matchcheck.RunConforming(ctx.catalog, ch, runtime.NumCPU(), ctx.commit, emit)
	if err != nil {
		return err
	}
	ctx.writer.AddHeader(fmt.Sprintf("SC-002 counts: %d judged by a conforming request (FR-003), %d refused-method operations left to FR-009, %d with method or origin * recorded not_run (P-01); total %d",
		counts.Judged, counts.FR009, counts.P01, counts.Judged+counts.FR009+counts.P01))
	f, err := os.Open(violationsPath)
	if err != nil {
		return err
	}
	rows, err := oracle.LoadExpectations(f, ctx.findings)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", violationsPath, err)
	}
	if err := matchcheck.RunRows(rows, ch, ctx.commit, emit); err != nil {
		return err
	}
	if err := matchcheck.RunSpellings(ctx.catalog, ch, ctx.commit, emit); err != nil {
		return err
	}
	if err := matchcheck.RunMalformed(malformedDir, ctx.commit, emit); err != nil {
		return err
	}
	return matchcheck.RunSensitive(ctx.catalog, ch, ctx.commit, emit)
}

// runPolicyDirect evaluates the five policy fail-closed defaults in-process (T034).
func runPolicyDirect(ctx *runContext) error {
	results, err := policycheck.RunDirect(context.Background())
	if err != nil {
		return err
	}
	for _, r := range results {
		rec := report.Record{Preset: "-", OperationID: "policy-direct/" + r.Case, FindingID: r.FindingID,
			Expected: r.Expected, Observed: r.Observed, Group: "default", OpenQuestion: r.Question, PerimeterCommit: ctx.commit}
		rec.Outcome = report.Outcome("policy_default", r.Expected, r.Observed, r.Question)
		if rec.Outcome != report.Pass || r.Observed != "forwarded" {
			rec.Reason = strings.TrimSpace(r.Detail)
		}
		if err := ctx.writer.Add(rec); err != nil {
			return err
		}
	}
	return nil
}
