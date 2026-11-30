// Command failclosed runs the Perimeter fail-closed harness (specs/002-perimeter-failclosed-harness,
// contracts/cli.md).
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"perimeter-failclosed/harness/e2e"
	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

func main() {
	// The Perimeter's HTTP handling logs each refusal; the harness records them in results.jsonl instead.
	log.SetOutput(io.Discard)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// group is one family of checks that writes records for a run.
type group struct {
	name string
	run  func(ctx *runContext) error
}

// groups lists the check families this build of the harness runs, in order.
var groups = []group{
	{"matcher", runMatcher},
	{"policy-direct", runPolicyDirect},
	{"e2e", runE2E},
}

type runContext struct {
	perimeter string
	commit    string
	slow      bool
	catalog   oracle.Catalog
	findings  map[string]bool
	writer    *report.Writer
	stderr    io.Writer
}

const usage = `usage:
  failclosed run --perimeter <checkout-dir> [--slow] [--out <dir>]
  failclosed inventory --perimeter <checkout-dir> [--out <dir>]
  failclosed fetch-vendor-specs --perimeter <checkout-dir>
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "inventory":
		return cmdInventory(args[1:], stdout, stderr)
	case "fetch-vendor-specs":
		return cmdFetch(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n%s", args[0], usage)
		return 2
	}
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	perimeter := fs.String("perimeter", "", "Perimeter checkout to test")
	slow := fs.Bool("slow", false, "include the slow group (approval timeout)")
	out := fs.String("out", "", "output directory (default out/<timestamp>)")
	schemaPath := fs.String("schema", "specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json", "result record schema")
	catalogPath := fs.String("catalog", "harness/oracle/catalog-f3cbf08.json", "stored f3cbf08 catalog")
	research := fs.String("research", "docs/research/perimeter-harness-research.md", "research file defining the finding IDs")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *perimeter == "" {
		fmt.Fprintln(stderr, "run: --perimeter is required")
		return 2
	}
	started := time.Now()
	if *out == "" {
		*out = filepath.Join("out", started.Format("20060102-150405"))
	}
	commit, err := report.CheckoutCommit(*perimeter)
	if err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	binary, err := buildPerimeter(*perimeter, *out)
	if err != nil {
		fmt.Fprintln(stderr, "run: building the Perimeter binary:", err)
		return 2
	}
	schema, err := report.LoadSchema(*schemaPath)
	if err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	stored, err := oracle.ReadCatalog(*catalogPath)
	if err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	rf, err := os.Open(*research)
	if err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	findings, err := oracle.ResearchFindingIDs(rf)
	rf.Close()
	if err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	groupNames := "default"
	if *slow {
		groupNames = "default+slow"
	}
	info := report.RunInfo{ExpectationsCommit: oracle.PinnedCommit, PerimeterCommit: commit, Groups: groupNames,
		Started: started, CPUCount: runtime.NumCPU()}
	ctx := &runContext{perimeter: *perimeter, commit: commit, slow: *slow, catalog: stored, findings: findings, stderr: stderr}
	var names []string
	for _, g := range groups {
		names = append(names, g.name)
	}
	built := "(none)"
	if len(names) > 0 {
		built = strings.Join(names, ", ")
	}
	info.Header = append(info.Header, "Check groups in this build: "+built, "Perimeter binary: "+binary)
	w, err := report.NewWriter(*out, schema, info, nil)
	if err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	w.Detect = e2e.Found
	ctx.writer = w
	for _, g := range groups {
		if err := g.run(ctx); err != nil {
			fmt.Fprintf(stderr, "run: group %s: %v\n", g.name, err)
			w.Close()
			return 2
		}
	}
	if err := w.Close(); err != nil {
		fmt.Fprintln(stderr, "run:", err)
		return 2
	}
	fmt.Fprintf(stdout, "wrote %s and %s\n", filepath.Join(*out, "results.jsonl"), filepath.Join(*out, "summary.md"))
	return w.Tally.ExitStatus()
}
