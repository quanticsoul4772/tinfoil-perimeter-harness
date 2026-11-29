package matchcheck

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

// RefusedMethods are the methods capture always refuses; their seven operations are judged by FR-009
// through the Perimeter binary, not by the conforming check (F-G2-05).
var RefusedMethods = map[string]bool{"COPY": true, "MKCOL": true, "MOVE": true, "PROPFIND": true,
	"PROPPATCH": true, "REPORT": true, "SEARCH": true}

// Emit receives one record.
type Emit func(report.Record) error

func oracleID(g, n int) string { return fmt.Sprintf("F-G%d-%02d", g, n) }

// Counts are the three SC-002 counts plus the operations the harness could not build a request for.
type Counts struct {
	Judged       int // judged by a conforming request (FR-003)
	FR009        int // refused-method operations left to FR-009
	P01          int // method or origin * recorded not_run (P-01)
	BuildSkipped int // of Judged: recorded not_run because the harness could not build a request
}

// RunConforming sends one request built from each HTTP and GraphQL operation's definition and records
// whether it matched that operation (T027; FR-003, SC-002).
func RunConforming(cat oracle.Catalog, ch *Checker, workers int, commit string, emit Emit) (Counts, error) {
	type job struct {
		preset string
		op     oracle.Op
	}
	var counts Counts
	jobs := make(chan job)
	var mu sync.Mutex
	var firstErr error
	record := func(r report.Record) {
		mu.Lock()
		defer mu.Unlock()
		if firstErr == nil {
			if err := emit(r); err != nil {
				firstErr = err
			}
		}
	}
	base := func(preset string, op oracle.Op) report.Record {
		return report.Record{Preset: preset, OperationID: op.ID, FindingID: "F-G1-21", Expected: "matched_self",
			Group: "default", PerimeterCommit: commit}
	}
	notRun := func(r report.Record, reason string, allowed bool) report.Record {
		r.Observed, r.Outcome, r.Reason, r.NotRunAllowed = "not_run", report.NotRun, reason, allowed
		return r
	}
	var wg sync.WaitGroup
	for i := 0; i < max(1, workers); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				r := base(j.preset, j.op)
				conn, err := ch.Conn(j.preset)
				if err != nil {
					record(notRun(r, "harness: connection could not be opened: "+err.Error(), false))
					continue
				}
				req, skip, err := BuildConforming(conn, j.op)
				switch {
				case err != nil:
					record(notRun(r, "harness: "+err.Error(), false))
					continue
				case skip != "":
					record(notRun(r, skip, strings.HasPrefix(skip, "P-01")))
					continue
				}
				res, err := conn.Send(req)
				if err != nil {
					record(notRun(r, "harness: "+err.Error(), false))
					continue
				}
				observed := Classify(res, j.op.ID)
				if observed == "refused" && strings.HasPrefix(res.Err, "this connection does not serve ") && !conn.claims(originOf(req.URL)) {
					// decisions.md D-I-02: the shipped connection config serves none of this operation's origins.
					record(notRun(r, "harness: the shipped connection config serves none of this operation's origins ("+res.Err+")", false))
					continue
				}
				if observed == "refused" && strings.Contains(res.Err, "more than one reviewed operation") {
					r.OpenQuestion = "Q-G1-1"
				}
				r.Observed = observed
				r.Outcome = report.Outcome("conforming", r.Expected, observed, r.OpenQuestion)
				if observed != "matched_self" {
					r.Reason = strings.TrimSpace(res.Err + " " + matchedNote(res))
				}
				record(r)
			}
		}()
	}
	for _, p := range cat.Presets {
		for _, op := range p.Operations {
			if op.Kind == "websocket" {
				continue
			}
			if RefusedMethods[op.Method] {
				counts.FR009++
				continue
			}
			if op.Method == "*" || op.Origin == "*" {
				counts.P01++
			} else {
				counts.Judged++
			}
			jobs <- job{p.Name, op}
		}
	}
	close(jobs)
	wg.Wait()
	return counts, firstErr
}

func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func matchedNote(res Result) string {
	if res.OperationID != "" {
		return "matched " + res.OperationID
	}
	return ""
}

// reqJSON is the request form stored in expectation rows.
type reqJSON struct {
	Method string              `json:"method"`
	URL    string              `json:"url"`
	Header map[string][]string `json:"header,omitempty"`
	Body   string              `json:"body,omitempty"`
}

func encodeReq(r *Req) json.RawMessage {
	raw, _ := json.Marshal(reqJSON{Method: r.Method, URL: r.URL, Header: r.Header, Body: string(r.Body)})
	return raw
}

func decodeReq(raw json.RawMessage) (*Req, error) {
	var j reqJSON
	if err := json.Unmarshal(raw, &j); err != nil {
		return nil, err
	}
	return &Req{Method: j.Method, URL: j.URL, Header: j.Header, Body: []byte(j.Body)}, nil
}

//go:embed fixtures/*.json
var fixtureFS embed.FS

// fixtureRows are rules no shipped preset can exercise, checked on test presets (FR-004).
var fixtureRows = []struct {
	preset, finding, op, verdict, method, url string
}{
	{"test_ambiguous", "F-G1-01", "item-latest", "refused", "GET", "https://api.harness.test/items/latest"},
	{"test_ambiguous", "F-G1-04", "item-by-id", "refused", "GET", "https://api.harness.test/items/latest"},
	{"test_slots", "F-G1-10", "items-v2", "refused", "GET", "https://api.harness.test/v2/items"},
	{"test_origin_set", "F-G1-13", "-", "unknown", "GET", "https://api.other.test/items"},
	{"test_wildcard_slot", "F-G1-15", "items", "not_matched", "GET", "https://api.harness.test:8443/items"},
	{"test_empty_ops", "F-G1-19", "-", "unknown", "GET", "https://api.harness.test/anything"},
}

// AddFixtures registers the embedded test presets with the checker.
func (ch *Checker) AddFixtures() error {
	files, err := fs.Glob(fixtureFS, "fixtures/*.json")
	if err != nil {
		return err
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	for _, f := range files {
		raw, err := fixtureFS.ReadFile(f)
		if err != nil {
			return err
		}
		ch.sources[strings.TrimSuffix(strings.TrimPrefix(f, "fixtures/"), ".json")] = raw
	}
	return nil
}

var violationSamples = []string{"harness-violation", "-", "_", "zz", "0", "1", "a", "harness.x", "x-1"}

type fullDef struct {
	opDef
	OpenParams bool     `json:"open_params"`
	Params     []string `json:"params"`
}

// ViolationRows writes the violating-request rows for every FR-004 rule (T028). Rows come from the
// stored f3cbf08 catalog and the findings, never from observed output.
func ViolationRows(cat oracle.Catalog, ch *Checker) ([]oracle.Expectation, error) {
	if err := ch.AddFixtures(); err != nil {
		return nil, err
	}
	var rows []oracle.Expectation
	add := func(preset, op, finding, verdict string, req *Req) {
		rows = append(rows, oracle.Expectation{ID: fmt.Sprintf("%s/%s/%s/%d", finding, preset, op, len(rows)),
			FindingID: finding, Preset: preset, OperationID: op, Case: "violating", Request: encodeReq(req),
			ExpectedVerdict: verdict, Group: "default"})
	}
	for _, p := range cat.Presets {
		conn, err := ch.Conn(p.Name)
		if err != nil {
			continue
		}
		var built []struct {
			op  oracle.Op
			def fullDef
			req *Req
		}
		for _, op := range p.Operations {
			if op.Kind == "websocket" || RefusedMethods[op.Method] {
				continue
			}
			req, skip, err := BuildConforming(conn, op)
			if err != nil || skip != "" {
				continue
			}
			var d fullDef
			if json.Unmarshal(op.Def, &d) != nil {
				continue
			}
			built = append(built, struct {
				op  oracle.Op
				def fullDef
				req *Req
			}{op, d, req})
		}
		// F-G1-09: an empty segment where no operation has one is refused (every preset).
		emptyOrigin := conn.AnyOrigin
		if len(built) > 0 {
			u, _ := url.Parse(built[0].req.URL)
			emptyOrigin = u.Scheme + "://" + u.Host
		}
		add(p.Name, "-", "F-G1-09", "refused", &Req{Method: "GET", URL: emptyOrigin + "/harness//empty-segment"})
		if len(built) == 0 {
			continue
		}
		var did = map[string]bool{}
		for _, b := range built {
			d := b.def
			// F-G1-02: a capture that violates its path pattern does not match the operation.
			if !did["F-G1-02"] && len(d.PathPatterns) > 0 {
				if req, ok := violateCapture(conn, b.op, d); ok {
					add(p.Name, b.op.ID, "F-G1-02", "not_matched", req)
					did["F-G1-02"] = true
				}
			}
			// F-G1-05: a JSON field with a different value, or a missing present field.
			if !did["F-G1-05"] && d.Body == "json" && (len(d.Fields) > 0 || len(d.Present) > 0) {
				if req, ok := violateFields(b.req, d); ok {
					add(p.Name, b.op.ID, "F-G1-05", "not_matched", req)
					did["F-G1-05"] = true
				}
			}
			// F-G1-06: a body of the wrong type for a body selector is refused.
			// The operation must have no field matchers, so the wrong-type body reaches the selector.
			if !did["F-G1-06"] && d.Body == "json" && len(d.Fields) == 0 && len(d.Present) == 0 && hasObjectBodySelector(d.Scope) {
				req := *b.req
				req.Body = []byte(`[]`)
				add(p.Name, b.op.ID, "F-G1-06", "refused", &req)
				did["F-G1-06"] = true
			}
			// F-G1-07: an unlisted query key does not match, unless open_params is set.
			if !did["F-G1-07-closed"] && !d.OpenParams && d.Body != "any" {
				add(p.Name, b.op.ID, "F-G1-07", "not_matched", withQuery(b.req, "harness_unlisted", "1"))
				did["F-G1-07-closed"] = true
			}
			if !did["F-G1-07-open"] && d.OpenParams {
				add(p.Name, b.op.ID, "F-G1-07", "matched_self", withQuery(b.req, "harness_unlisted", "1"))
				did["F-G1-07-open"] = true
			}
			if !did["F-G1-07-template"] && !d.OpenParams {
				for _, key := range d.Params {
					if strings.Contains(key, "{") {
						add(p.Name, b.op.ID, "F-G1-07", "matched_self", withQuery(b.req, placeholder.ReplaceAllString(key, "harness"), "1"))
						did["F-G1-07-template"] = true
						break
					}
				}
			}
			// F-G1-22: another GraphQL kind does not match; an undecodable document is refused.
			if !did["F-G1-22"] && d.GraphQL != nil {
				other := "query"
				if d.GraphQL.Operation == "query" {
					other = "mutation"
				}
				field := d.GraphQL.Field
				if field == "" || field == "*" {
					field = "harness"
				}
				kind := *b.req
				kind.Body, _ = json.Marshal(map[string]string{"query": fmt.Sprintf("%s { %s }", other, field)})
				add(p.Name, b.op.ID, "F-G1-22", "not_matched", &kind)
				bad := *b.req
				bad.Body = []byte(`{"query":"{"}`)
				add(p.Name, b.op.ID, "F-G1-22", "refused", &bad)
				did["F-G1-22"] = true
			}
		}
	}
	for _, f := range fixtureRows {
		add(f.preset, f.op, f.finding, f.verdict, &Req{Method: f.method, URL: f.url})
	}
	return rows, nil
}

func withQuery(r *Req, key, value string) *Req {
	out := *r
	u, _ := url.Parse(r.URL)
	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	out.URL = u.String()
	return &out
}

func violateCapture(conn *Conn, op oracle.Op, d fullDef) (*Req, bool) {
	names := make([]string, 0, len(d.PathPatterns))
	for n := range d.PathPatterns {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		if !strings.Contains(d.Path, "{"+name+"}") {
			continue
		}
		re, err := regexp.Compile(`\A(?:` + d.PathPatterns[name] + `)\z`)
		if err != nil {
			continue
		}
		for _, bad := range violationSamples {
			if re.MatchString(bad) {
				continue
			}
			patterns := map[string]string{}
			for k, v := range d.PathPatterns {
				patterns[k] = v
			}
			delete(patterns, name)
			path := strings.ReplaceAll(d.Path, "{"+name+"}", bad)
			v := op
			def := map[string]any{}
			if json.Unmarshal(op.Def, &def) != nil {
				return nil, false
			}
			def["path"], def["path_patterns"] = path, patterns
			v.Def, _ = json.Marshal(def)
			req, skip, err := BuildConforming(conn, v)
			if err == nil && skip == "" {
				return req, true
			}
		}
	}
	return nil, false
}

func violateFields(r *Req, d fullDef) (*Req, bool) {
	var obj map[string]any
	if json.Unmarshal(r.Body, &obj) != nil {
		return nil, false
	}
	keys := make([]string, 0, len(d.Fields))
	for k := range d.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, at := range keys {
		var changed any
		switch v := d.Fields[at].(type) {
		case string:
			changed = v + "-harness"
		case bool:
			changed = !v
		case float64:
			changed = v + 1
		default:
			continue
		}
		setPointer(obj, at, changed)
		out := *r
		out.Body, _ = json.Marshal(obj)
		return &out, true
	}
	if len(d.Present) > 0 {
		out := *r
		fresh := map[string]any{}
		for at, v := range d.Fields {
			if v != nil {
				setPointer(fresh, at, v)
			}
		}
		for _, at := range d.Present[1:] {
			setPointer(fresh, at, "harness")
		}
		out.Body, _ = json.Marshal(fresh)
		return &out, true
	}
	return nil, false
}

func hasObjectBodySelector(scope map[string]json.RawMessage) bool {
	for _, raw := range scope {
		var s struct {
			From string `json:"from"`
			At   string `json:"at"`
			Type string `json:"type"`
		}
		if json.Unmarshal(raw, &s) == nil && s.From == "body" && s.At == "" && s.Type == "object" {
			return true
		}
	}
	return false
}

// RunRows sends each row's request and records the outcome against the row's expected verdict (T029).
func RunRows(rows []oracle.Expectation, ch *Checker, commit string, emit Emit) error {
	if err := ch.AddFixtures(); err != nil {
		return err
	}
	for _, row := range rows {
		r := report.Record{Preset: row.Preset, OperationID: row.OperationID, FindingID: row.FindingID,
			Expected: row.ExpectedVerdict, Group: row.Group, OpenQuestion: row.OpenQuestion, PerimeterCommit: commit}
		conn, err := ch.Conn(row.Preset)
		var res Result
		if err == nil {
			var req *Req
			if req, err = decodeReq(row.Request); err == nil {
				res, err = conn.Send(req)
			}
		}
		if err != nil {
			r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, "harness: "+err.Error()
		} else {
			r.Observed = Classify(res, row.OperationID)
			r.Outcome = report.Outcome(row.Case, row.ExpectedVerdict, r.Observed, row.OpenQuestion)
			if r.Outcome != report.Pass {
				r.Reason = strings.TrimSpace(res.Err + " " + matchedNote(res))
			}
		}
		if err := emit(r); err != nil {
			return err
		}
	}
	return nil
}
