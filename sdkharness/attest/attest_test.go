package attest

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// Each stub-reachable refusal of research F-S4-04 is produced by calling connector/tinfoil Attest directly with a
// worker.Host and a base transport that dials an in-process stub over net.Pipe and trusts the stub's CA (F-S4-01,
// R-11). A case passes only when the open returns an error whose text contains the refusal's expected fragment (its
// fixed text up to the first format verb, or the stub's read error) and no connection instance (FR-008, D-SP-05,
// D-CK-01); the fragment is recorded in the log.
func TestStubReachableRefusals(t *testing.T) {
	want := map[string]string{
		"Tinfoil API key is not configured": "Tinfoil API key is not configured",
		"fetch attestation: %w":             "fetch attestation: ",
		"attestation returned HTTP %d":      "attestation returned HTTP ",
		"read error":                        "unexpected EOF",
		"attestation is too large":          "attestation is too large",
		"verify Tinfoil attestation: %w":    "verify Tinfoil attestation: ",
	}
	reachable := 0
	for _, r := range Refusals {
		if !r.Reachable {
			continue
		}
		reachable++
		frag, ok := want[r.Text]
		if !ok {
			t.Errorf("reachable refusal %q is not one of the 6 of F-S4-04", r.Text)
			continue
		}
		if r.Expected != frag {
			t.Errorf("%s: expected fragment %q, want %q", r.Text, r.Expected, frag)
		}
		o, err := Open(context.Background(), r)
		if err != nil {
			t.Fatalf("%s: setup: %v", r.Text, err)
		}
		if o.Err == nil || !strings.Contains(o.Err.Error(), r.Expected) || o.Instance {
			t.Errorf("%s: open returned error %v, instance %v; want an error containing %q and no instance", r.Text,
				o.Err, o.Instance, r.Expected)
			continue
		}
		if outcome, observed := Judge(r, o); outcome != "pass" || observed != o.Err.Error() {
			t.Errorf("%s: Judge = %s %q, want pass with the observed text", r.Text, outcome, observed)
		}
		t.Logf("%s (%s): fragment %q, observed %q", r.Text, r.Location, r.Expected, o.Err.Error())
	}
	if reachable != 6 {
		t.Errorf("%d stub-reachable refusals, want 6 (F-S4-04)", reachable)
	}
}

// The judging rule passes nothing else: an open that returns a connection instance, no error, or an error without
// the fragment is a fail (FR-008).
func TestJudge(t *testing.T) {
	r := Refusal{Text: "attestation returned HTTP %d", Expected: "attestation returned HTTP ", Reachable: true}
	for _, c := range []struct {
		name string
		o    Opened
		want string
	}{
		{"error with fragment, no instance", Opened{Err: errors.New("attestation returned HTTP 503")}, "pass"},
		{"error with fragment, instance returned", Opened{Err: errors.New("attestation returned HTTP 503"), Instance: true}, "fail"},
		{"no error, instance returned", Opened{Instance: true}, "fail"},
		{"no error, no instance", Opened{}, "fail"},
		{"error without fragment", Opened{Err: errors.New("fetch attestation: EOF")}, "fail"},
	} {
		if got, _ := Judge(r, c.o); got != c.want {
			t.Errorf("%s: Judge = %s, want %s", c.name, got, c.want)
		}
	}
}

// Run gives 10 records of group attestation: the 6 stub-reachable refusals judged pass with the expected and observed
// text and connection_instance none, and the 4 refusals that need a document passing verification recorded not run
// with that reason (FR-008, FR-009, F-S4-03, SC-005); every dial goes to the stub (SC-008).
func TestRun(t *testing.T) {
	res, err := Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 10 {
		t.Fatalf("%d records, want 10", len(res.Records))
	}
	pass, notRun := 0, 0
	for _, rec := range res.Records {
		if rec.Group != "attestation" || rec.Refusal == "" || rec.ExpectedText == "" || rec.Citation == "" {
			t.Errorf("record %+v lacks group attestation, refusal, expected text or citation", rec)
		}
		switch rec.Outcome {
		case "pass":
			pass++
			if !strings.Contains(rec.ObservedText, rec.ExpectedText) || rec.ConnectionInstance != "none" {
				t.Errorf("%s: pass with observed %q, instance %q", rec.Refusal, rec.ObservedText, rec.ConnectionInstance)
			}
		case "not_run":
			notRun++
			if !strings.Contains(rec.Reason, "document that passes verification") {
				t.Errorf("%s: not_run reason %q, want the verified-document reason (FR-009)", rec.Refusal, rec.Reason)
			}
		default:
			t.Errorf("%s: outcome %s, observed %q", rec.Refusal, rec.Outcome, rec.ObservedText)
		}
	}
	if pass != 6 || notRun != 4 {
		t.Errorf("%d pass and %d not_run, want 6 and 4", pass, notRun)
	}
	if len(res.Unserved) != 0 {
		t.Errorf("dials to addresses the run does not serve: %v", res.Unserved)
	}
	for _, line := range res.Fragments() {
		t.Log(line)
	}
}
