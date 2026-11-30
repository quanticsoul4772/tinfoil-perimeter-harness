// Command sdkcheck runs spec 003's vendor SDK, attestation and MCP groups (contracts/cli.md; tasks.md T036, T039,
// T045). The sdk group sends every row of the nine vendor call tables through the Perimeter's own HTTP handling in
// process (sdkharness/sdk); the attestation group produces the Tinfoil attestation refusals a stub can cause
// (sdkharness/attest); the mcp group runs the Perimeter's MCP session checks (sdkharness/mcpcheck). The groups run write <out>/sdk-results.jsonl and <out>/sdk-summary.md. The Tinfoil SDK group's
// results in the same --out (sdkcheck-tinfoil) are counted in the sdk group's checks (spec SC-001, SC-003, SC-009).
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/drift"
	"perimeter-failclosed/sdkcore/expect"
	"perimeter-failclosed/sdkcore/record"
	"perimeter-failclosed/sdkharness/attest"
	"perimeter-failclosed/sdkharness/mcpcheck"
	"perimeter-failclosed/sdkharness/sdk"
)

const (
	// expectationsCommit is the Perimeter commit the expectations come from (constitution III).
	expectationsCommit = "f3cbf08f2959782e496a37b97cda0b94497e4def"

	catalogPath      = "harness/oracle/catalog-f3cbf08.json"
	schemaPath       = "specs/003-sdk-coverage/contracts/sdk-result-record.schema.json"
	workPath         = ".scratch/go.work.003"
	tinfoilTablePath = "sdktinfoil/calls/calltable.json"
)

// allGroups are the groups of contracts/cli.md, all built (tasks.md T036, T039, T045; decisions.md D-IM-26).
var allGroups = []string{"sdk", "attestation", "mcp"}

func main() { os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr)) }

// usage reports a usage or setup error: exit 2 (contracts/cli.md).
func usage(stderr io.Writer, format string, a ...any) int {
	fmt.Fprintf(stderr, "sdkcheck: "+format+"\n", a...)
	fmt.Fprintln(stderr, "usage: sdkcheck run --perimeter <checkout-dir> --out <dir> [--groups sdk,attestation,mcp]")
	return 2
}

func cli(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "run" {
		return usage(stderr, "the command is run")
	}
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	perimeter := fs.String("perimeter", "", "Perimeter checkout")
	out := fs.String("out", "", "output folder")
	groups := fs.String("groups", strings.Join(allGroups, ","), "groups to run")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *perimeter == "" || *out == "" || fs.NArg() != 0 {
		return usage(stderr, "--perimeter and --out are required")
	}
	selected := map[string]bool{}
	for _, g := range strings.Split(*groups, ",") {
		selected[g] = true
		known := false
		for _, a := range allGroups {
			known = known || g == a
		}
		if !known {
			return usage(stderr, "unknown group %q", g)
		}
	}
	code, err := run(*perimeter, *out, selected, stdout)
	if err != nil {
		return usage(stderr, "%v", err)
	}
	return code
}

// findUp returns rel resolved against the working directory or its nearest parent that holds it.
func findUp(rel string) (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("%s not found in the working directory or its parents", rel)
		}
		dir = parent
	}
}

func perimeterCommit(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("Perimeter checkout %s: git rev-parse HEAD: %w", dir, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// buildList compares cmd/perimeter's build list, the module that builds the perimeter program, with the run's (spec
// FR-022; decisions.md D-PL-06, D-IM-12).
func buildList(perimeter string) ([]drift.Diff, error) {
	gobin := filepath.Join(runtime.GOROOT(), "bin", "go")
	work := os.Getenv("GOWORK")
	if work == "" || work == "off" {
		w, err := findUp(workPath)
		if err != nil {
			return nil, err
		}
		work = w
	}
	theirs, err := drift.BuildList(gobin, filepath.Join(perimeter, "cmd", "perimeter"), "off")
	if err != nil {
		return nil, fmt.Errorf("Perimeter build list: %w", err)
	}
	ours, err := drift.BuildList(gobin, filepath.Dir(work), work)
	if err != nil {
		return nil, fmt.Errorf("run build list: %w", err)
	}
	return drift.Compare(theirs, ours, drift.OnPath), nil
}

// tinfoilRecords reads the Tinfoil SDK group's results from --out, when sdkcheck-tinfoil wrote them there.
func tinfoilRecords(out string) ([]record.Record, error) {
	f, err := os.Open(filepath.Join(out, record.PrefixTinfoilSDK+"-results.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var recs []record.Record
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		var r record.Record
		if err := json.Unmarshal(s.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("%s-results.jsonl: %w", record.PrefixTinfoilSDK, err)
		}
		recs = append(recs, r)
	}
	return recs, s.Err()
}

// outcome is what decides the exit status (contracts/cli.md).
type outcome struct {
	commit          string
	failed, invalid bool
	diffs           []drift.Diff
	unserved        []string
}

func (o outcome) code() int {
	drifted := false
	for _, d := range o.diffs {
		drifted = drifted || d.Drift
	}
	if o.failed || o.invalid || o.commit != expectationsCommit || drifted || len(o.unserved) > 0 {
		return 1
	}
	return 0
}

func run(perimeter, out string, groups map[string]bool, stdout io.Writer) (int, error) {
	start := time.Now()
	if _, err := os.Stat(perimeter); err != nil {
		return 0, fmt.Errorf("Perimeter checkout: %w", err)
	}
	commit, err := perimeterCommit(perimeter)
	if err != nil {
		return 0, err
	}
	cp, err := findUp(catalogPath)
	if err != nil {
		return 0, err
	}
	cat, err := expect.Load(cp)
	if err != nil {
		return 0, err
	}
	sp, err := findUp(schemaPath)
	if err != nil {
		return 0, err
	}
	schema, err := record.LoadSchema(sp)
	if err != nil {
		return 0, err
	}
	tp, err := findUp(tinfoilTablePath)
	if err != nil {
		return 0, err
	}
	tinTable, err := calltable.Load(tp)
	if err != nil {
		return 0, err
	}
	tinRecs, err := tinfoilRecords(out)
	if err != nil {
		return 0, err
	}
	diffs, err := buildList(perimeter)
	if err != nil {
		return 0, err
	}

	var res sdk.Result
	if groups["sdk"] {
		if res, err = sdk.Run(sdk.Options{Catalog: cat}); err != nil {
			return 0, err
		}
	}
	var att attest.Result
	if groups["attestation"] {
		if att, err = attest.Run(context.Background()); err != nil {
			return 0, err
		}
	}
	var mc mcpcheck.Result
	if groups["mcp"] {
		if mc, err = mcpcheck.Run(context.Background()); err != nil {
			return 0, err
		}
	}
	w, err := record.Create(out, record.PrefixSDK, schema, res.Pinned)
	if err != nil {
		return 0, err
	}
	unserved := append(append(append([]string(nil), res.Unserved...), att.Unserved...), mc.Unserved...)
	o := outcome{commit: commit, diffs: diffs, unserved: unserved}
	written := 0
	for _, rec := range append(append(append([]record.Record(nil), res.Records...), att.Records...), mc.Records...) {
		rec.PerimeterCommit = commit
		if err := w.Write(rec); err != nil {
			o.invalid = true
			fmt.Fprintf(stdout, "record not written: %v\n", err)
			continue
		}
		written++
		if rec.Outcome == "fail" {
			o.failed = true
		}
	}
	var checks []record.Check
	var sections []record.Section
	if groups["sdk"] {
		checks = append(checks, res.Checks(tinRecs, tinTable)...)
		sections = append(sections, res.VertexSection())
	}
	if groups["attestation"] {
		// SC-005, and SC-008 over the attestation group's dials (the sdk group's SC-008 counts its own)
		checks = append(checks, att.Checks()...)
		sections = append(sections, record.Section{Title: "Attestation refusals (research F-S4-04)", Lines: att.Fragments()})
	}
	if groups["mcp"] {
		// FR-010, SC-006, SC-007, SC-011, and SC-008 over the mcp group's dials
		checks = append(checks, mc.Checks()...)
		sections = append(sections, record.Section{Title: "MCP checks (research F-S5-02 to F-S5-06)", Lines: mc.Lines()})
	}
	drifted := 0
	for _, d := range diffs {
		if d.Drift {
			drifted++
		}
	}
	checks = append(checks, record.Check{Name: "SC-017",
		Text: fmt.Sprintf("%d build-list differences against cmd/perimeter's build list listed, %d on the Perimeter's path marked drift",
			len(diffs), drifted), Pass: true})
	note := ""
	if groups["sdk"] {
		tinNote := fmt.Sprintf("%d Tinfoil SDK records read from %s-results.jsonl", len(tinRecs), record.PrefixTinfoilSDK)
		sections = append(sections, record.Section{Title: "Tinfoil SDK group", Lines: []string{"- " + tinNote}})
		note = "; " + tinNote
	}
	if err := w.Close(record.Summary{ExpectationsCommit: expectationsCommit, PerimeterCommit: commit,
		Duration: time.Since(start).Round(time.Second).String(), Unserved: unserved, BuildList: diffs, Checks: checks,
		Sections: sections}); err != nil {
		return 0, err
	}
	fmt.Fprintf(stdout, "wrote %d records to %s%s\n", written, filepath.Join(out, record.PrefixSDK+"-results.jsonl"), note)
	return o.code(), nil
}
