package matchcheck

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

type presetFlags struct {
	HTTP *struct {
		FormatSuffixes []string `json:"format_suffixes"`
		TrailingSlash  bool     `json:"trailing_slash"`
	} `json:"http"`
}

// RunSpellings checks one allowed and one disallowed request per spelling rule (T030; FR-005, SC-015):
// format suffix (F-G1-11), trailing slash (F-G1-12), and the browse/submit fallback of a preset without
// an http section (F-G1-20).
func RunSpellings(cat oracle.Catalog, ch *Checker, commit string, emit Emit) error {
	send := func(preset, opID, finding, expected, question string, req *Req, kind string) error {
		r := report.Record{Preset: preset, OperationID: opID, FindingID: finding, Expected: expected, Group: "default",
			OpenQuestion: question, PerimeterCommit: commit}
		conn, err := ch.Conn(preset)
		var res Result
		if err == nil {
			res, err = conn.Send(req)
		}
		if err != nil {
			r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, "harness: "+err.Error()
			return emit(r)
		}
		r.Observed = Classify(res, opID)
		if kind != "" && res.Err == "" && res.Action == kind {
			r.Observed = "matched_self"
		}
		r.Outcome = report.Outcome("violating", expected, r.Observed, question)
		if r.Outcome != report.Pass {
			r.Reason = strings.TrimSpace(res.Err + " " + matchedNote(res) + " action " + res.Action)
		}
		return emit(r)
	}
	var suffixDone, slashDone, noSlashDone bool
	for _, p := range cat.Presets {
		raw := ch.sources[p.Name]
		var flags presetFlags
		if json.Unmarshal(raw, &flags) != nil || flags.HTTP == nil {
			continue
		}
		conn, err := ch.Conn(p.Name)
		if err != nil {
			continue
		}
		for _, op := range p.Operations {
			if op.Kind != "http" || op.Method != "GET" || RefusedMethods[op.Method] {
				continue
			}
			last := op.Path[strings.LastIndex(op.Path, "/")+1:]
			req, skip, err := BuildConforming(conn, op)
			if err != nil || skip != "" || strings.HasSuffix(op.Path, "/") || last == "" {
				continue
			}
			u, _ := url.Parse(req.URL)
			with := func(path string) *Req {
				out := *req
				v := *u
				v.Path = path
				out.URL = v.String()
				return &out
			}
			if !suffixDone && len(flags.HTTP.FormatSuffixes) > 0 && !strings.Contains(last, "{") {
				if err := send(p.Name, op.ID, "F-G1-11", "matched_self", "Q-G1-3", with(u.Path+flags.HTTP.FormatSuffixes[0]), ""); err != nil {
					return err
				}
				if err := send(p.Name, op.ID, "F-G1-11", "not_matched", "Q-G1-3", with(u.Path+".harnessfmt"), ""); err != nil {
					return err
				}
				suffixDone = true
			}
			if !slashDone && flags.HTTP.TrailingSlash {
				if err := send(p.Name, op.ID, "F-G1-12", "matched_self", "", with(u.Path+"/"), ""); err != nil {
					return err
				}
				slashDone = true
			}
			if !noSlashDone && !flags.HTTP.TrailingSlash && len(flags.HTTP.FormatSuffixes) == 0 {
				if err := send(p.Name, op.ID, "F-G1-12", "not_matched", "", with(u.Path+"/"), ""); err != nil {
					return err
				}
				noSlashDone = true
			}
		}
	}
	name, origin, err := fallbackPreset()
	if err != nil {
		return err
	}
	ch.mu.Lock()
	if _, ok := ch.sources[name]; !ok {
		raw, _ := fs.ReadFile(catalog.Shipped, name+".json")
		ch.sources[name] = raw
	}
	ch.mu.Unlock()
	if err := send(name, "-", "F-G1-20", "matched_self", "", &Req{Method: "POST", URL: origin + "/harness"}, "submit"); err != nil {
		return err
	}
	if err := send(name, "-", "F-G1-20", "matched_self", "", &Req{Method: "GET", URL: origin + "/harness"}, "browse"); err != nil {
		return err
	}
	return send(name, "-", "F-G1-20", "refused", "", &Req{Method: "POST", URL: origin + "/harness//x"}, "")
}

// fallbackPreset finds a shipped preset with an http connection but no http section, and an origin its
// connection serves.
func fallbackPreset() (string, string, error) {
	files, _ := fs.Glob(catalog.Shipped, "*.json")
	sort.Strings(files)
	for _, f := range files {
		raw, err := fs.ReadFile(catalog.Shipped, f)
		if err != nil {
			continue
		}
		var p struct {
			HTTP    json.RawMessage `json:"http"`
			Catalog struct {
				Connection map[string]json.RawMessage `json:"connection"`
			} `json:"catalog"`
		}
		if json.Unmarshal(raw, &p) != nil || len(p.HTTP) != 0 || p.Catalog.Connection["http"] == nil {
			continue
		}
		var conn struct {
			Hosts []string `json:"hosts"`
		}
		json.Unmarshal(p.Catalog.Connection["http"], &conn)
		for _, h := range conn.Hosts {
			if !strings.ContainsAny(h, "*?[") {
				return strings.TrimSuffix(f, ".json"), "https://" + h, nil
			}
		}
		for _, h := range conn.Hosts {
			if rest, ok := strings.CutPrefix(h, "*."); ok && !strings.ContainsAny(rest, "*?[") {
				return strings.TrimSuffix(f, ".json"), "https://harness." + rest, nil
			}
		}
		if o := slotOrigin(p.Catalog.Connection["http"]); o != "" {
			return strings.TrimSuffix(f, ".json"), o, nil
		}
	}
	return "", "", fmt.Errorf("no shipped preset has an http connection without an http section")
}
