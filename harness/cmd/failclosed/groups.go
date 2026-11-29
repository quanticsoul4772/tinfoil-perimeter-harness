package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"perimeter-failclosed/harness/e2e"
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

// checkoutCatalog reads the presets with HTTP operations from the --perimeter checkout's own preset files,
// so catalog differences describe the checkout under test (FR-001; T042).
func checkoutCatalog(perimeter string) (oracle.Catalog, error) {
	return oracle.ExtractShipped(os.DirFS(filepath.Join(perimeter, "connector", "catalog", "presets")))
}

// workspaceCheckout returns the Perimeter checkout a go.work uses: the first use entry that is not the
// harness module (scripts/make-go-work.sh writes the checkout root right after ./harness).
func workspaceCheckout(goWork string) (string, error) {
	raw, err := os.ReadFile(goWork)
	if err != nil {
		return "", err
	}
	in := false
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "use (":
			in = true
		case line == ")":
			in = false
		case in && line != "" && line != "./harness":
			return filepath.FromSlash(line), nil
		}
	}
	return "", fmt.Errorf("%s names no Perimeter checkout", goWork)
}

// sameDir reports whether two paths name the same directory (case-insensitive, as on Windows).
func sameDir(a, b string) bool {
	clean := func(p string) string {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		return strings.ToLower(filepath.Clean(p))
	}
	return clean(a) == clean(b)
}

// runMatcher runs the in-process matcher checks: conforming requests (T027), violation rows (T029),
// spellings (T030), malformed definitions (T031) and sensitive query names (T032).
func runMatcher(ctx *runContext) error {
	_, sources, err := matchcheck.LoadShipped()
	if err != nil {
		return err
	}
	checkout, err := checkoutCatalog(ctx.perimeter)
	if err != nil {
		return fmt.Errorf("reading the checkout's presets: %w", err)
	}
	same := "unknown (no go.work in the working directory)"
	if ws, err := workspaceCheckout("go.work"); err == nil {
		same = fmt.Sprintf("%s; same checkout as --perimeter: %v", ws, sameDir(ws, ctx.perimeter))
	}
	ctx.writer.AddHeader("In-process checks use the Perimeter code the binary was built against (go.work, scripts/make-go-work.sh); go.work in the working directory uses " + same)
	if d := report.CompareCatalog(ctx.catalog, checkout); d.Empty() {
		ctx.writer.AddHeader(fmt.Sprintf("Catalog differences from the stored f3cbf08 catalog: none (%d presets)", len(checkout.Presets)))
	} else {
		ctx.writer.AddHeader(fmt.Sprintf("Catalog differences from the stored f3cbf08 catalog (%d presets found): missing presets %v; extra presets %v; missing operations %v; extra operations %v; changed operations %v",
			len(checkout.Presets), d.MissingPresets, d.ExtraPresets, d.MissingOperations, d.ExtraOperations, d.ChangedOperations))
	}
	ch := matchcheck.NewChecker(sources)
	emit := ctx.writer.Add
	counts, err := matchcheck.RunConforming(ctx.catalog, ch, runtime.NumCPU(), ctx.commit, emit)
	if err != nil {
		return err
	}
	ctx.writer.AddHeader(fmt.Sprintf("SC-002 counts: %d assigned to a conforming request (FR-003), of which %d judged and %d recorded not_run with a harness reason; %d refused-method operations left to FR-009; %d with method or origin * recorded not_run (P-01); total %d",
		counts.Judged, counts.Judged-counts.BuildSkipped, counts.BuildSkipped, counts.FR009, counts.P01, counts.Judged+counts.FR009+counts.P01))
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

var e2ePath = "harness/oracle/e2e.json"

// e2eNotRunReason is why the end-to-end cases are not run on this host (decisions.md D-I-03).
const e2eNotRunReason = "I3 precondition not met: FR-019 isolation (no route outside the test network) cannot be " +
	"enforced on this Windows host without administrator rights or a container (decisions.md D-I-03)"

// runE2E records the end-to-end cases (T013-T014, T016-T024, T033, T035-T037). On this host the I3
// precondition is not met, so every case is recorded not_run with the reason, and SC-022 is reported.
func runE2E(ctx *runContext) error {
	f, err := os.Open(e2ePath)
	if err != nil {
		return err
	}
	rows, err := oracle.LoadExpectations(f, ctx.findings)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", e2ePath, err)
	}
	var recs []report.Record
	emit := func(r report.Record) error {
		if !ctx.slow && r.Group == "slow" {
			r.Reason = "the slow group was not included (--slow); " + r.Reason
		}
		recs = append(recs, r)
		return ctx.writer.Add(r)
	}
	if err := e2e.RecordNotRun(rows, e2eNotRunReason, ctx.commit, ctx.slow, emit); err != nil {
		return err
	}
	// SC-021 / FR-019 egress check is run-level: no end-to-end run, so it is not run either.
	if err := emit(report.Record{Preset: "-", OperationID: "egress-check", FindingID: "F-G2-02", Expected: "no_egress",
		Observed: "not_run", Outcome: report.NotRun, Group: "default", Reason: e2eNotRunReason, PerimeterCommit: ctx.commit}); err != nil {
		return err
	}
	met, missing := report.SC022(rows, recs)
	status := "met"
	if !met {
		status = fmt.Sprintf("not met: %d required default-group end-to-end cases did not run", missing)
	}
	ctx.writer.AddHeader("SC-022 (end-to-end coverage): " + status)
	return nil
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
		if r.Mismatch != "" {
			rec.Outcome, rec.Reason = report.Fail, r.Mismatch
		}
		if err := ctx.writer.Add(rec); err != nil {
			return err
		}
	}
	return nil
}
