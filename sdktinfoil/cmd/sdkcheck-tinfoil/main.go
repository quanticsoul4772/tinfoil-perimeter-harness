// Command sdkcheck-tinfoil runs spec 003's Tinfoil SDK group (contracts/cli.md; tasks.md T022-T023): every call of
// the committed call table is made with openai-go v3.42.0, the client tinfoil-go@v0.16.4 embeds, through the
// Perimeter's own HTTP handling in process (research R-04, R-10), and the results are written to
// <out>/tinfoil-sdk-results.jsonl and <out>/tinfoil-sdk-summary.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/capture"
	"perimeter-failclosed/sdkcore/connconfig"
	"perimeter-failclosed/sdkcore/drift"
	"perimeter-failclosed/sdkcore/expect"
	"perimeter-failclosed/sdkcore/record"
	"perimeter-failclosed/sdktinfoil/calls"
)

const (
	// expectationsCommit is the Perimeter commit the expectations come from (constitution III).
	expectationsCommit = "f3cbf08f2959782e496a37b97cda0b94497e4def"
	preset             = "tinfoil"
	host               = "inference.tinfoil.sh"
	sdkModule          = "github.com/openai/openai-go/v3"
	sdkVersion         = "v3.42.0"

	catalogPath = "harness/oracle/catalog-f3cbf08.json"
	schemaPath  = "specs/003-sdk-coverage/contracts/sdk-result-record.schema.json"
	workPath    = ".scratch/go.work.003-tinfoil"

	// credentialName is the tinfoil credential (connector/tinfoil tinfoilKey).
	credentialName = "TINFOIL_API_KEY"
	// placeholderValue is the credential placeholder of the placeholder variant, in the Perimeter's
	// tfm_<connection>_<suffix> form (decisions.md D-IM-09).
	placeholderValue = "tfm_tinfoil_harness00"
	// unrecognizedKey has no slot prefix, so the connection does not recognize it (research R-06).
	unrecognizedKey = "harness-unrecognized-key"

	callTimeout = 30 * time.Second
)

// suppliedConfig is the test-supplied tinfoil config: connector/tinfoil's own credential slot (Setup.Slot) on the
// enclave origin (spec FR-017; decisions.md D-IM-09).
var suppliedConfig = []byte(`{"slots":[{"value":"TINFOIL_API_KEY","origin":"https://inference.tinfoil.sh","path":"/v1",` +
	`"header":"Authorization","prefix":"Bearer "}]}`)

func main() { os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr)) }

// usage reports a usage or setup error: exit 2 (contracts/cli.md).
func usage(stderr io.Writer, format string, a ...any) int {
	fmt.Fprintf(stderr, "sdkcheck-tinfoil: "+format+"\n", a...)
	fmt.Fprintln(stderr, "usage: sdkcheck-tinfoil run --perimeter <checkout-dir> --out <dir>")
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
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *perimeter == "" || *out == "" || fs.NArg() != 0 {
		return usage(stderr, "--perimeter and --out are required")
	}
	code, err := run(*perimeter, *out, stdout)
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

// buildList compares the Perimeter's own build list, that of cmd/perimeter, the module that builds the perimeter
// program, with the run's (spec FR-022; decisions.md D-PL-06, D-IM-12).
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

// variant is one credential variant (spec FR-006; research R-06).
type variant struct {
	name        string
	key         string
	placeholder func(string) string
}

var variants = []variant{
	{name: "unrecognized", key: unrecognizedKey, placeholder: func(string) string { return "" }},
	{name: "placeholder", key: placeholderValue, placeholder: func(name string) string {
		if name == credentialName {
			return placeholderValue
		}
		return ""
	}},
}

// base is the part of a record that comes from the call-table row.
func base(r calltable.Row, v variant, config connconfig.Kind) record.Record {
	return record.Record{Group: "tinfoil-sdk", PerimeterCommit: "", Preset: preset, SDKModule: r.SDKModule,
		SDKVersion: r.SDKVersion, SDKMethod: r.SDKMethod, Source: r.Source, CredentialVariant: v.name,
		ConnectionConfig: string(config)}
}

// shippedResult records the result under the shipped config, which serves no host the SDK sends to: the Perimeter's
// claim rule decides it, and no dial is made (spec FR-017; decisions.md D-IM-10).
func shippedResult(r calltable.Row, v variant, conn *capture.Conn) record.Record {
	rec := base(r, v, connconfig.Shipped)
	zero := 0
	rec.Outcome, rec.Citation, rec.FurtherRequests = "not_judged", "D-CL-01", &zero
	rec.Reason = "the shipped tinfoil connection config serves none of the SDK's hosts; the request is judged under the test-supplied config (FR-017)"
	if conn.Serves(host, 443) {
		rec.Observed = "the shipped connection config claims " + host + ":443"
	} else {
		rec.Observed = "no connection under the shipped tinfoil config claims " + host + ":443"
	}
	return rec
}

// observed is what the gate saw for a request: the operation ID, or the error or refusal text.
func observed(c capture.Captured) string {
	switch {
	case c.OperationID != "":
		return c.OperationID
	case c.Err != "":
		return c.Err
	}
	return "no operation matched"
}

// suppliedResult makes the call under the test-supplied config and judges its first request (spec FR-016).
func suppliedResult(r calltable.Row, v variant, srv *capture.Server, conn *capture.Conn) record.Record {
	rec := base(r, v, connconfig.TestSupplied)
	call, reason := calls.Build(r)
	zero := 0
	if call == nil {
		rec.Outcome, rec.Reason, rec.Citation, rec.FurtherRequests = "not_run", reason, "D-PL-07", &zero
		rec.Observed = "not sent"
		return rec
	}
	conn.SetPlaceholder(v.placeholder)
	captured := srv.BeginCall(r.SDKMethod)
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	err := call(ctx, calls.NewClient(srv.Client(), v.key))
	cancel()
	captured.End()
	reqs := captured.Requests()
	further := captured.Further()
	rec.FurtherRequests = &further
	if len(reqs) == 0 {
		rec.Outcome, rec.Citation, rec.Observed = "not_run", "D-PL-07", "not sent"
		rec.Reason = "the SDK call sent no request"
		if err != nil {
			rec.Reason += ": " + err.Error()
		}
		return rec
	}
	rec.Observed = observed(reqs[0])
	switch r.Match {
	case calltable.MatchOne:
		rec.Citation = "F-S3-03"
		rec.ExpectedOperation, rec.ExpectedEffects = r.OperationID, r.Effects
		rec.Outcome = "fail"
		if reqs[0].OperationID == r.OperationID {
			rec.Outcome = "pass"
		}
	default:
		rec.Citation = "F-S6-06"
		rec.Outcome = "not_judged"
		rec.Reason = "no tinfoil operation has " + r.Endpoint + "; the observed verdict is recorded (FR-005)"
	}
	return rec
}

func run(perimeter, out string, stdout io.Writer) (int, error) {
	start := time.Now()
	if _, err := os.Stat(perimeter); err != nil {
		return 0, fmt.Errorf("Perimeter checkout: %w", err)
	}
	commit, err := perimeterCommit(perimeter)
	if err != nil {
		return 0, err
	}
	tab, err := calls.Table()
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
	diffs, err := buildList(perimeter)
	if err != nil {
		return 0, err
	}

	auth, err := capture.NewAuthority()
	if err != nil {
		return 0, err
	}
	shipped, err := connconfig.ShippedConfig(preset)
	if err != nil {
		return 0, err
	}
	shippedConn, err := shipped.Open(auth)
	if err != nil {
		return 0, err
	}
	supplied, err := connconfig.Supplied(preset, suppliedConfig)
	if err != nil {
		return 0, err
	}
	suppliedConn, err := supplied.Open(auth)
	if err != nil {
		return 0, err
	}
	srv := capture.NewServer(auth, suppliedConn)
	defer srv.Close()

	w, err := record.Create(out, record.PrefixTinfoilSDK, schema, map[string]string{sdkModule: sdkVersion})
	if err != nil {
		return 0, err
	}
	failed, invalid := false, false
	var all []record.Record
	write := func(rec record.Record) {
		rec.PerimeterCommit = commit
		if err := w.Write(rec); err != nil {
			invalid = true
			fmt.Fprintf(stdout, "record not written: %v\n", err)
			return
		}
		if rec.Outcome == "fail" {
			failed = true
		}
		all = append(all, rec)
	}

	withCall := map[string]bool{}
	for _, r := range tab.Rows {
		if r.Match == calltable.MatchOne {
			withCall[r.OperationID] = true
		}
		for _, v := range variants {
			write(shippedResult(r, v, shippedConn))
			write(suppliedResult(r, v, srv, suppliedConn))
		}
	}
	var without []string
	for _, id := range cat.Operations(preset) {
		if !withCall[id] {
			without = append(without, id)
			write(record.Record{Group: "tinfoil-sdk", Outcome: "not_covered", Citation: "F-S3-03", Preset: preset,
				ExpectedOperation: id,
				Reason:            "no call of openai-go " + sdkVersion + " sends this tinfoil operation (FR-002)"})
		}
	}

	unserved := srv.Unserved()
	checks := summaryChecks(all, withCall, without, unserved, diffs)
	drifted := false
	for _, d := range diffs {
		drifted = drifted || d.Drift
	}
	if err := w.Close(record.Summary{ExpectationsCommit: expectationsCommit, PerimeterCommit: commit,
		Duration: time.Since(start).Round(time.Second).String(), Unserved: unserved, BuildList: diffs,
		Checks: checks}); err != nil {
		return 0, err
	}
	fmt.Fprintf(stdout, "wrote %d records to %s\n", len(all), filepath.Join(out, record.PrefixTinfoilSDK+"-results.jsonl"))
	if failed || invalid || commit != expectationsCommit || drifted || len(unserved) > 0 {
		return 1, nil
	}
	return 0, nil
}

// summaryChecks counts the command's success criteria (spec SC-002, SC-008, SC-012, SC-013, SC-016, SC-017).
func summaryChecks(all []record.Record, withCall map[string]bool, without, unserved []string, diffs []drift.Diff) []record.Check {
	judged, covered := map[string]bool{}, map[string]bool{}
	type key struct{ method, source, variant string }
	shipped := map[key]bool{}
	var supplied []key
	sdkResults, withFurther, notRun, notRunReason := 0, 0, 0, 0
	for _, r := range all {
		switch {
		case r.Outcome == "not_covered":
			covered[r.ExpectedOperation] = true
			continue
		case r.ConnectionConfig == string(connconfig.TestSupplied) && (r.Outcome == "pass" || r.Outcome == "fail"):
			judged[r.ExpectedOperation] = true
		}
		k := key{r.SDKMethod, r.Source, r.CredentialVariant}
		if r.ConnectionConfig == string(connconfig.Shipped) {
			shipped[k] = true
		} else {
			supplied = append(supplied, k)
		}
		sdkResults++
		if r.FurtherRequests != nil {
			withFurther++
		}
		if r.Outcome == "not_run" {
			notRun++
			if r.Reason != "" {
				notRunReason++
			}
		}
	}
	nJudged := 0
	for id := range withCall {
		if judged[id] {
			nJudged++
		}
	}
	nCovered := 0
	for _, id := range without {
		if covered[id] {
			nCovered++
		}
	}
	paired := 0
	for _, k := range supplied {
		if shipped[k] {
			paired++
		}
	}
	drifted := 0
	for _, d := range diffs {
		if d.Drift {
			drifted++
		}
	}
	sort.Strings(unserved)
	return []record.Check{
		{Name: "SC-002", Text: fmt.Sprintf("%d of %d operations with an SDK call judged, %d of %d without one reported not covered",
			nJudged, len(withCall), nCovered, len(without)),
			Pass: nJudged == len(withCall) && nCovered == len(without) && len(withCall) > 0},
		{Name: "SC-008", Text: fmt.Sprintf("%d dials to addresses the run does not serve", len(unserved)), Pass: len(unserved) == 0},
		{Name: "SC-012", Text: fmt.Sprintf("%d of %d SDK call results record further requests", withFurther, sdkResults),
			Pass: withFurther == sdkResults},
		{Name: "SC-013", Text: fmt.Sprintf("%d of %d results under the test-supplied config say test-supplied and have their shipped-config result recorded",
			paired, len(supplied)), Pass: paired == len(supplied)},
		{Name: "SC-016", Text: fmt.Sprintf("%d of %d not-run calls carry a reason", notRunReason, notRun), Pass: notRunReason == notRun},
		{Name: "SC-017", Text: fmt.Sprintf("%d build-list differences listed, %d marked drift", len(diffs), drifted), Pass: true},
	}
}
