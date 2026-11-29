package matchcheck

import (
	"slices"
	"encoding/json"
	"net/url"
	"strings"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

// sensitiveSample is the raw value sent under each sensitive query name.
const sensitiveSample = "harnessRAWsensitive7319"

// RunSensitive checks, for every preset that declares sensitive query names, that the facts the gate
// records show a sha256 fingerprint and never the raw value, for a valid, an unknown and an invalid
// request (T032; FR-007, SC-009; F-G1-16).
func RunSensitive(cat oracle.Catalog, ch *Checker, commit string, emit Emit) error {
	for _, p := range cat.Presets {
		var flags struct {
			HTTP *struct {
				SensitiveQuery []string `json:"sensitive_query"`
			} `json:"http"`
		}
		if json.Unmarshal(ch.sources[p.Name], &flags) != nil || flags.HTTP == nil || len(flags.HTTP.SensitiveQuery) == 0 {
			continue
		}
		keys := flags.HTTP.SensitiveQuery
		conn, err := ch.Conn(p.Name)
		var first, valid *Req
		var accepted []string
		if err == nil {
			first, valid, accepted = pickSensitiveOp(conn, p, keys)
		}
		for _, variant := range []string{"valid", "unknown", "invalid"} {
			r := report.Record{Preset: p.Name, OperationID: variant + "-request", FindingID: "F-G1-16",
				Expected: "fingerprint_only", Group: "default", PerimeterCommit: commit}
			base, names := first, keys
			if variant == "valid" {
				base, names = valid, accepted
			}
			if err == nil && first != nil && variant == "valid" && valid == nil {
				r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, "the preset's HTTP operations accept none of its sensitive query names, so no valid request carries one"
				if e := emit(r); e != nil {
					return e
				}
				continue
			}
			if err != nil || base == nil {
				reason := "harness: no operation could be built for this preset"
				if err != nil {
					reason = "harness: " + err.Error()
				}
				r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, reason
				if e := emit(r); e != nil {
					return e
				}
				continue
			}
			u, _ := url.Parse(base.URL)
			switch variant {
			case "unknown":
				u.Path = "/harness-unknown-path"
			case "invalid":
				u.Path = "/harness//invalid"
			}
			q := u.Query()
			for _, k := range names {
				q.Set(k, sensitiveSample)
			}
			u.RawQuery = q.Encode()
			req := *base
			req.URL = u.String()
			res, sendErr := conn.Send(&req)
			switch {
			case sendErr != nil:
				r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, "harness: "+sendErr.Error()
			case strings.Contains(res.Event, sensitiveSample):
				r.Observed, r.Reason = "raw_value_seen", "the recorded facts contain the raw sensitive value"
			case strings.Contains(res.Event, "sha256:"):
				r.Observed = "fingerprint_only"
			default:
				r.Observed, r.Reason = "unknown", "the recorded facts contain neither the raw value nor a fingerprint"
			}
			if r.Outcome == "" {
				r.Outcome = report.Outcome("violating", r.Expected, r.Observed, "")
				if variant == "valid" {
					if out, reason := validVariantOutcome(res); out != "" {
						r.Outcome, r.Reason = out, reason
					}
				}
			}
			if e := emit(r); e != nil {
				return e
			}
		}
	}
	return nil
}

// validVariantOutcome overrides the valid-request outcome when the request matched no operation: then the
// valid case was not exercised, so the record fails (T032).
func validVariantOutcome(res Result) (string, string) {
	if res.OperationID == "" {
		return report.Fail, "the valid-request variant matched no operation (" + res.Err + ")"
	}
	return "", ""
}

// pickSensitiveOp returns the first buildable operation's conforming request, and a conforming request
// for an operation that accepts at least one sensitive query name with the names it accepts (all names when
// it has open_params), or nil when no buildable operation accepts one.
func pickSensitiveOp(conn *Conn, p oracle.PresetOps, keys []string) (first, valid *Req, accepted []string) {
	for _, op := range p.Operations {
		if op.Kind != "http" || RefusedMethods[op.Method] {
			continue
		}
		req, skip, err := BuildConforming(conn, op)
		if err != nil || skip != "" {
			continue
		}
		if first == nil {
			first = req
		}
		var d fullDef
		if valid != nil || json.Unmarshal(op.Def, &d) != nil {
			continue
		}
		var names []string
		for _, k := range keys {
			if d.OpenParams || slices.Contains(d.Params, k) {
				names = append(names, k)
			}
		}
		if len(names) > 0 {
			valid, accepted = req, names
		}
	}
	return first, valid, accepted
}
