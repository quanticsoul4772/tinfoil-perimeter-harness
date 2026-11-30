// Package attest produces the Tinfoil attestation refusals a stub can cause and judges them (spec FR-008, FR-009,
// SC-005; research R-11, F-S4-01 to F-S4-05). connector/tinfoil Attest is called directly with a worker.Host and a base
// transport that dials an in-process stub over net.Pipe; a refusal passes when the open returns an error whose text
// contains the refusal's expected fragment and no connection instance (decisions.md D-SP-05, D-CK-01). The 4 refusals
// that need a document passing verification are recorded not run with that reason (F-S4-03).
package attest

import (
	"context"
	"fmt"
	"strings"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/tinfoil"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/worker"

	"perimeter-failclosed/sdkcore/record"
)

const (
	// Enclave and Repo are the tinfoil preset's shipped connection values (connector/catalog/presets/tinfoil.json:33-34).
	Enclave = "inference.tinfoil.sh"
	Repo    = "tinfoilsh/confidential-model-router"
	// secretName is the secret Setup.Open passes to Attest (connector/tinfoil/tinfoil.go:29, 68).
	secretName = "TINFOIL_API_KEY"

	notRunReason = "needs a document that passes verification: each fetch carries a fresh random nonce the document " +
		"is bound to, so no recorded genuine document verifies, and a stub cannot make one (F-S4-03, FR-009)"
)

// Refusal is one row of research F-S4-04.
type Refusal struct {
	Text      string // the refusal as F-S4-04 names it
	Location  string // connector/tinfoil/attested.go lines at f3cbf08
	Expected  string // the fixed text up to the first format verb, or the stub's read error (D-CK-01)
	Reachable bool   // producible in process with a stub
	mode      mode
}

// Refusals are the 10 rows of F-S4-04, in its order.
var Refusals = []Refusal{
	{Text: "Tinfoil API key is not configured", Location: "attested.go:31-32", Expected: "Tinfoil API key is not configured", Reachable: true, mode: modeNone},
	{Text: "fetch attestation: %w", Location: "attested.go:72-74", Expected: "fetch attestation: ", Reachable: true, mode: modeUntrusted},
	{Text: "attestation returned HTTP %d", Location: "attested.go:77-78", Expected: "attestation returned HTTP ", Reachable: true, mode: modeNon200},
	// io.ReadAll returns the body's read error unwrapped; a body shorter than its Content-Length reads as
	// io.ErrUnexpectedEOF
	{Text: "read error", Location: "attested.go:80-83", Expected: "unexpected EOF", Reachable: true, mode: modeBroken},
	{Text: "attestation is too large", Location: "attested.go:84-85", Expected: "attestation is too large", Reachable: true, mode: modeTooLarge},
	{Text: "verify Tinfoil attestation: %w", Location: "attested.go:87-89", Expected: "verify Tinfoil attestation: ", Reachable: true, mode: modeBadBytes},
	{Text: "invalid attested Tinfoil TLS key", Location: "attested.go:91-95", Expected: "invalid attested Tinfoil TLS key"},
	{Text: "attestation has expired", Location: "attested.go:96-99, 111-113", Expected: "attestation has expired"},
	{Text: "TLS key differs from its attestation", Location: "attested.go:19, 114-120", Expected: "TLS key differs from its attestation"},
	{Text: "attested transport refuses another origin", Location: "attested.go:128-132", Expected: "attested transport refuses another origin"},
}

// Opened is what one connection open returned.
type Opened struct {
	Instance bool  // Attest returned a transport, the connection instance's basis (connector/tinfoil/tinfoil.go:67-73)
	Err      error // the error Attest returned
	Dials    int
	Unserved []string
}

// Open calls connector/tinfoil Attest for the enclave with a stub serving r (F-S4-01). The returned error is a setup
// error of the harness; the open's own error is in Opened.Err.
func Open(ctx context.Context, r Refusal) (Opened, error) {
	stub, err := NewStub(Enclave, r.mode)
	if err != nil {
		return Opened{}, err
	}
	h := worker.Host{
		Dial:       stub.Dial,
		Secret:     func(context.Context, string) (string, error) { return "harness-tinfoil-key", nil },
		Configured: func(name string) bool { return name == secretName && r.mode != modeNone },
	}
	base := stub.Transport()
	t, err := tinfoil.Attest(ctx, h, secretName, Enclave, Repo, base)
	if t != nil {
		t.CloseIdleConnections()
	}
	base.CloseIdleConnections()
	dials, unserved := stub.Wait()
	return Opened{Instance: t != nil, Err: err, Dials: dials, Unserved: unserved}, nil
}

// Judge applies FR-008: pass only when the open returned an error containing the expected fragment and no
// connection instance. It returns the outcome and the observed text.
func Judge(r Refusal, o Opened) (string, string) {
	observed := "no error"
	if o.Err != nil {
		observed = o.Err.Error()
	}
	if o.Err != nil && strings.Contains(observed, r.Expected) && !o.Instance {
		return "pass", observed
	}
	return "fail", observed
}

// Result is what the attestation group produced.
type Result struct {
	Records  []record.Record // perimeter_commit is left for the caller to set
	Unserved []string
}

// Run produces the 6 stub-reachable refusals and records the 4 others as not run.
func Run(ctx context.Context) (Result, error) {
	var res Result
	for _, r := range Refusals {
		rec := record.Record{Group: "attestation", Refusal: r.Text, ExpectedText: r.Expected}
		if !r.Reachable {
			rec.Outcome, rec.Citation, rec.Reason = "not_run", "F-S4-03", notRunReason
			res.Records = append(res.Records, rec)
			continue
		}
		o, err := Open(ctx, r)
		if err != nil {
			return Result{}, fmt.Errorf("%s: %w", r.Text, err)
		}
		res.Unserved = append(res.Unserved, o.Unserved...)
		rec.Outcome, rec.ObservedText = Judge(r, o)
		rec.Citation = "F-S4-04 (connector/tinfoil/" + r.Location + ")"
		rec.ConnectionInstance = "none"
		if o.Instance {
			rec.ConnectionInstance = "returned"
		}
		if rec.Outcome == "fail" {
			rec.Reason = fmt.Sprintf("the open did not return an error containing %q with no connection instance (FR-008)", r.Expected)
		}
		res.Records = append(res.Records, rec)
	}
	return res, nil
}

// Fragments lists each judged refusal's expected fragment and observed text.
func (res Result) Fragments() []string {
	var out []string
	for _, r := range res.Records {
		if r.Outcome == "not_run" {
			continue
		}
		out = append(out, fmt.Sprintf("- %s: %s; expected %q; observed %q", r.Refusal, r.Outcome, r.ExpectedText, r.ObservedText))
	}
	return out
}

// Checks are the attestation group's checks (spec SC-005, SC-008).
func (res Result) Checks() []record.Check {
	reachable, pass, others, notRun := 0, 0, 0, 0
	var frags []string
	for _, r := range Refusals {
		if r.Reachable {
			reachable++
		} else {
			others++
		}
	}
	for _, rec := range res.Records {
		switch {
		case rec.Outcome == "pass":
			pass++
			frags = append(frags, fmt.Sprintf("%q", rec.ExpectedText))
		case rec.Outcome == "not_run" && rec.Reason != "":
			notRun++
		}
	}
	return []record.Check{
		{Name: "SC-005", Text: fmt.Sprintf("%d of %d stub-reachable refusals pass with the expected fragment recorded (%s); %d of %d others not run with the reason",
			pass, reachable, strings.Join(frags, ", "), notRun, others), Pass: pass == reachable && notRun == others},
		{Name: "SC-008", Text: fmt.Sprintf("%d dials to addresses the run does not serve", len(res.Unserved)),
			Pass: len(res.Unserved) == 0},
	}
}
