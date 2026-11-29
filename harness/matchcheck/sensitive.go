package matchcheck

import (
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
		var valid *Req
		if err == nil {
			valid = pickSensitiveOp(conn, p, keys)
		}
		for _, variant := range []string{"valid", "unknown", "invalid"} {
			r := report.Record{Preset: p.Name, OperationID: variant + "-request", FindingID: "F-G1-16",
				Expected: "fingerprint_only", Group: "default", PerimeterCommit: commit}
			if err != nil || valid == nil {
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
			u, _ := url.Parse(valid.URL)
			switch variant {
			case "unknown":
				u.Path = "/harness-unknown-path"
			case "invalid":
				u.Path = "/harness//invalid"
			}
			q := u.Query()
			for _, k := range keys {
				q.Set(k, sensitiveSample)
			}
			u.RawQuery = q.Encode()
			req := *valid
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
			}
			if e := emit(r); e != nil {
				return e
			}
		}
	}
	return nil
}

// pickSensitiveOp returns a conforming request for an operation that accepts the sensitive query names,
// so the "valid" variant matches an operation; otherwise the first buildable operation.
func pickSensitiveOp(conn *Conn, p oracle.PresetOps, keys []string) *Req {
	var first *Req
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
		if json.Unmarshal(op.Def, &d) != nil {
			continue
		}
		accepts := d.OpenParams
		for _, k := range keys {
			for _, pk := range d.Params {
				accepts = accepts || pk == k
			}
		}
		if accepts {
			return req
		}
	}
	return first
}
