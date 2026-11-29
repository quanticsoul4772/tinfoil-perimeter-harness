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
	BuildSkipped int // of Judged: recorded not_run with a harness reason (no request built or sent, D-I-02)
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
		if r.Observed == "not_run" && !r.NotRunAllowed {
			counts.BuildSkipped++
		}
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
// violationQuestions are the open questions FR-017 labels violation rows with.
var violationQuestions = map[string]string{"F-G1-01": "Q-G1-1", "F-G1-13": "Q-G1-4", "F-G1-22": "Q-G1-6"}

// httpConfigOf returns a preset's shipped HTTP connection config, or {}.
func httpConfigOf(raw []byte) json.RawMessage {
	var p struct {
		Catalog struct {
			Connection map[string]json.RawMessage `json:"connection"`
		} `json:"catalog"`
	}
	if json.Unmarshal(raw, &p) == nil && len(p.Catalog.Connection["http"]) > 0 {
		return p.Catalog.Connection["http"]
	}
	return json.RawMessage(`{}`)
}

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

var violationSamples = []string{"harness-violation", "-", "_", "zz", "0", "1", "a", "harness.x", "x-1", "harness:x"}

// violatingCandidates returns values to try against a capture pattern: the fixed samples, then the literal
// text of each top-level alternative of the pattern. An exclusion pattern such as [^m].*|m(?:|[^e].*|e.+)
// rejects only its excluded literal ("me"), which this yields.
func violatingCandidates(pat string) []string {
	out := append([]string{}, violationSamples...)
	for _, branch := range topBranches(pat) {
		if lit := literalOf(branch); lit != "" {
			out = append(out, lit)
		}
	}
	return out
}

// topBranches splits a regular expression at its top-level "|", outside groups and bracket expressions.
func topBranches(pat string) []string {
	var out []string
	depth, inClass, start := 0, false, 0
	for i := 0; i < len(pat); i++ {
		switch c := pat[i]; {
		case c == '\\':
			i++
		case inClass:
			if c == ']' {
				inClass = false
			}
		case c == '[':
			inClass = true
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == '|' && depth == 0:
			out = append(out, pat[start:i])
			start = i + 1
		}
	}
	return append(out, pat[start:])
}

// literalOf keeps the literal characters of a branch: escapes give their character; bracket expressions,
// group syntax and the operators . * + ? | are dropped.
func literalOf(branch string) string {
	var b strings.Builder
	for i := 0; i < len(branch); i++ {
		c := branch[i]
		switch {
		case c == '\\' && i+1 < len(branch):
			i++
			b.WriteByte(branch[i])
		case c == '[':
			for i++; i < len(branch) && branch[i] != ']'; i++ {
				if branch[i] == '\\' {
					i++
				}
			}
		case c == '(' && strings.HasPrefix(branch[i:], "(?:"):
			i += 2
		case strings.IndexByte("()|.*+?{}^$", c) >= 0:
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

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
			ExpectedVerdict: verdict, Group: "default", OpenQuestion: violationQuestions[finding]})
	}
	// notRunFeatures lists, as rows the run records not_run, each feature the preset's operations use for
	// which no violating row was added (SC-003): capture patterns (F-G1-02), JSON field and present
	// matchers (F-G1-05) and GraphQL matchers (F-G1-22).
	notRunFeatures := func(p oracle.PresetOps, did map[string]bool, reason string) {
		uses := map[string]string{}
		for _, op := range p.Operations {
			if op.Kind == "websocket" || RefusedMethods[op.Method] || op.Method == "*" {
				continue
			}
			var d fullDef
			if json.Unmarshal(op.Def, &d) != nil {
				continue
			}
			if len(d.PathPatterns) > 0 && uses["F-G1-02"] == "" {
				uses["F-G1-02"] = op.ID
			}
			if d.Body == "json" && len(d.Fields) > 0 && uses["F-G1-05"] == "" {
				uses["F-G1-05"] = op.ID
			}
			if d.Body == "json" && len(d.Present) > 0 && uses["F-G1-05-present"] == "" {
				uses["F-G1-05-present"] = op.ID
			}
			if d.GraphQL != nil && uses["F-G1-22"] == "" {
				uses["F-G1-22"] = op.ID
			}
			if d.GraphQL != nil && d.GraphQL.Field != "" && d.GraphQL.Field != "*" && uses["F-G1-22-field"] == "" {
				uses["F-G1-22-field"] = op.ID
			}
			// F-G1-07 query keys: an unlisted key (no open_params), open_params, and a templated key.
			if !d.OpenParams && d.Body != "any" && uses["F-G1-07-closed"] == "" {
				uses["F-G1-07-closed"] = op.ID
			}
			if d.OpenParams && uses["F-G1-07-open"] == "" {
				uses["F-G1-07-open"] = op.ID
			}
			if !d.OpenParams && uses["F-G1-07-template"] == "" {
				for _, key := range d.Params {
					if strings.Contains(key, "{") {
						uses["F-G1-07-template"] = op.ID
						break
					}
				}
			}
		}
		for _, key := range []string{"F-G1-02", "F-G1-05", "F-G1-05-present", "F-G1-07-closed", "F-G1-07-open", "F-G1-07-template", "F-G1-22", "F-G1-22-field"} {
			if uses[key] == "" || did[key] {
				continue
			}
			finding := key[:len("F-G1-00")]
			rows = append(rows, oracle.Expectation{ID: fmt.Sprintf("%s/%s/%s/%d/not-run", finding, p.Name, uses[key], len(rows)),
				FindingID: finding, Preset: p.Name, OperationID: uses[key], Case: "violating", ExpectedVerdict: "not_matched",
				Group: "default", OpenQuestion: violationQuestions[finding], NotRun: reason})
		}
	}
	withConfig := func(config map[string]any) {
		rows[len(rows)-1].ConnectionConfig, _ = json.Marshal(config)
	}
	for _, p := range cat.Presets {
		conn, err := ch.Conn(p.Name)
		if err != nil {
			// The connection cannot be opened: the F-G1-09 row is still listed, and the run records it
			// not_run with the harness error (SC-003 requires a result for every preset).
			origin := "https://example.com"
			for _, op := range p.Operations {
				if strings.HasPrefix(op.Origin, "https://") && !strings.ContainsAny(op.Origin, "{*") {
					origin = op.Origin
					break
				}
			}
			add(p.Name, "-", "F-G1-09", "refused", &Req{Method: "GET", URL: origin + "/harness//empty-segment"})
			notRunFeatures(p, nil, "harness: the connection could not be opened: "+err.Error())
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
			// Only operations whose host the shipped config serves give violation rows (D-I-02); a request the
			// connection refuses for its host would not exercise the rule.
			if res, err := conn.Send(req); err != nil || strings.HasPrefix(res.Err, "this connection does not serve ") {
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
		// A request sent with the preset's own operation path where one exists, else a harness path.
		opID, target := "-", &Req{Method: "GET", URL: conn.AnyOrigin + "/harness/outside"}
		if len(built) > 0 {
			opID, target = built[0].op.ID, built[0].req
		}
		u, _ := url.Parse(target.URL)
		var def struct {
			HTTP struct {
				Slots   bool                `json:"slots"`
				Origins map[string][]string `json:"origins"`
			} `json:"http"`
		}
		json.Unmarshal(ch.sources[p.Name], &def)
		// F-G1-10 (SC-003): with a configured address range that does not include the request's path, the
		// request is refused. The range is a harness slot on the request's origin under /harness-range.
		if def.HTTP.Slots {
			origin := u.Scheme + "://" + u.Host
			add(p.Name, opID, "F-G1-10", "refused", target)
			withConfig(map[string]any{"hosts": []string{u.Hostname()}, "slots": []map[string]string{
				{"origin": origin, "path": "/harness-range", "header": "X-Harness-Key", "value": "key"}}})
		}
		// F-G1-13 (SC-003): for a preset with an origin set or an origin template, a request to a host the
		// connection claims but no origin candidate matches is unknown. The harness adds the host
		// origin.harness-unmatched.test to the shipped config's hosts.
		templated := len(def.HTTP.Origins) > 0
		for _, op := range p.Operations {
			templated = templated || strings.Contains(op.Origin, "{")
		}
		if templated {
			config := map[string]any{}
			json.Unmarshal(httpConfigOf(ch.sources[p.Name]), &config)
			hosts, _ := config["hosts"].([]any)
			config["hosts"] = append(hosts, "origin.harness-unmatched.test")
			// With configured slots, the host also gets a slot, so the F-G1-10 address check passes and
			// the request reaches origin matching. The slot is a wildcard so that slotOrigin still picks
			// the preset's own slot as an {origin} operation's origin.
			if slotList, ok := config["slots"].([]any); ok && len(slotList) > 0 {
				config["slots"] = append(slotList, map[string]any{"origin": "https://*.harness-unmatched.test",
					"path": "/", "header": "X-Harness-Key", "value": "key"})
			}
			req := *target
			req.URL = "https://origin.harness-unmatched.test" + u.EscapedPath()
			add(p.Name, opID, "F-G1-13", "unknown", &req)
			withConfig(config)
		}
		// F-G1-13 base path (SC-003): with the {origin} option carrying a base path, a request that is not
		// under it has no origin candidate, so it is unknown. The request is the operation's conforming
		// request, built for the shipped option without a base path.
		// A preset with an origin set named "origin" uses {origin} for that set, not for the option origin.
		hasOriginOp := false
		_, originIsSet := def.HTTP.Origins["origin"]
		for _, op := range p.Operations {
			if originIsSet {
				break
			}
			if op.Origin == "{origin}" && op.Kind != "websocket" && !RefusedMethods[op.Method] && op.Method != "*" {
				hasOriginOp = true
				break
			}
		}
		if hasOriginOp {
			baseID, baseReq := "-", &Req{Method: "GET", URL: conn.Origin + "/harness/outside-base"}
			for _, b := range built {
				if b.op.Origin == "{origin}" {
					baseID, baseReq = b.op.ID, b.req
					break
				}
			}
			add(p.Name, baseID, "F-G1-13", "unknown", baseReq)
			rows[len(rows)-1].ConnectionOrigin = conn.Origin + "/harness-base"
		}
		if len(built) == 0 {
			notRunFeatures(p, nil, "harness: no conforming request could be built for any of the preset's operations")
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
			// F-G1-05: a JSON field with a different value, and, separately, a missing present field.
			if !did["F-G1-05"] && d.Body == "json" && len(d.Fields) > 0 {
				if req, ok := violateFields(b.req, d); ok {
					add(p.Name, b.op.ID, "F-G1-05", "not_matched", req)
					did["F-G1-05"] = true
				}
			}
			if !did["F-G1-05-present"] && d.Body == "json" && len(d.Present) > 0 {
				if req, ok := violatePresent(b.req, d); ok {
					add(p.Name, b.op.ID, "F-G1-05", "not_matched", req)
					rows[len(rows)-1].ID += "/present"
					did["F-G1-05-present"] = true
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
			// F-G1-06 second case: a query key repeated where its selector expects one string value.
			if !did["F-G1-06-query"] {
				// The key must have no query matcher, so the repeated value reaches the selector (a matcher on
				// it is P-02, outside v1).
				if key := stringQuerySelector(d.Scope); key != "" && d.Query[key] == nil {
					u, _ := url.Parse(b.req.URL)
					q := u.Query()
					if q.Get(key) != "" {
						q.Add(key, "harness2")
						u.RawQuery = q.Encode()
						req := *b.req
						req.URL = u.String()
						add(p.Name, b.op.ID, "F-G1-06", "refused", &req)
						did["F-G1-06-query"] = true
					}
				}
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
			// F-G1-22 field rule, on the first operation with a single named field (it may be a later one):
			// a second top-level field, or a single field with another name, does not match.
			if !did["F-G1-22-field"] && d.GraphQL != nil && d.GraphQL.Field != "" && d.GraphQL.Field != "*" {
				{
					same := cmpOr(d.GraphQL.Operation, "query")
					two := *b.req
					two.Body, _ = json.Marshal(map[string]string{"query": fmt.Sprintf("%s { %s harness_other }", same, d.GraphQL.Field)})
					add(p.Name, b.op.ID, "F-G1-22", "not_matched", &two)
					// A single top-level field with another name.
					one := *b.req
					one.Body, _ = json.Marshal(map[string]string{"query": fmt.Sprintf("%s { harness_field }", same)})
					add(p.Name, b.op.ID, "F-G1-22", "not_matched", &one)
				}
				did["F-G1-22-field"] = true
			}
		}
		notRunFeatures(p, did, "harness: no violating request could be built from the preset's buildable operations")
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
		// The capture may be a single-segment {name} or a rest capture {name*}.
		holder := "{" + name + "}"
		if !strings.Contains(d.Path, holder) {
			holder = "{" + name + "*}"
			if !strings.Contains(d.Path, holder) {
				continue
			}
		}
		re, err := regexp.Compile(`\A(?:` + d.PathPatterns[name] + `)\z`)
		if err != nil {
			continue
		}
		for _, bad := range violatingCandidates(d.PathPatterns[name]) {
			if re.MatchString(bad) {
				continue
			}
			patterns := map[string]string{}
			for k, v := range d.PathPatterns {
				patterns[k] = v
			}
			delete(patterns, name)
			path := strings.ReplaceAll(d.Path, holder, bad)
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
		case nil:
			changed = "harness" // the field must be absent; sending it violates the matcher
		default:
			continue
		}
		setPointer(obj, at, changed)
		out := *r
		out.Body, _ = json.Marshal(obj)
		return &out, true
	}
	return nil, false
}

// violatePresent returns the request with the operation's first present pointer missing (F-G1-05).
func violatePresent(r *Req, d fullDef) (*Req, bool) {
	if len(d.Present) == 0 {
		return nil, false
	}
	var obj map[string]any
	if json.Unmarshal(r.Body, &obj) != nil {
		obj = map[string]any{}
	}
	// The conforming body keeps its other required values (BuildConforming sets every present pointer);
	// only the first present pointer is removed.
	deletePointer(obj, d.Present[0])
	out := *r
	out.Body, _ = json.Marshal(obj)
	return &out, true
}

// deletePointer removes the member a JSON pointer names from nested objects, if present.
func deletePointer(obj map[string]any, pointer string) {
	parts := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	for i, part := range parts {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		if i == len(parts)-1 {
			delete(obj, part)
			return
		}
		next, ok := obj[part].(map[string]any)
		if !ok {
			return
		}
		obj = next
	}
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

// stringQuerySelector returns the query key of a required string-typed (or untyped) query selector, the
// first in name order, or "".
func stringQuerySelector(scope map[string]json.RawMessage) string {
	names := make([]string, 0, len(scope))
	for n := range scope {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		var s selectorSpec
		if json.Unmarshal(scope[n], &s) == nil && s.From == "query" && s.At != "" && !s.Optional && (s.Type == "" || s.Type == "string") {
			return s.At
		}
	}
	return ""
}

// RunRows sends each row's request and records the outcome against the row's expected verdict (T029).
func RunRows(rows []oracle.Expectation, ch *Checker, commit string, emit Emit) error {
	if err := ch.AddFixtures(); err != nil {
		return err
	}
	for _, row := range rows {
		r := report.Record{Preset: row.Preset, OperationID: row.OperationID, FindingID: row.FindingID,
			Expected: row.ExpectedVerdict, Group: row.Group, OpenQuestion: row.OpenQuestion, PerimeterCommit: commit}
		if row.NotRun != "" {
			r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, row.NotRun
			if err := emit(r); err != nil {
				return err
			}
			continue
		}
		conn, err := ch.ConnWith(row.Preset, row.ConnectionConfig, row.ConnectionOrigin)
		var res Result
		if err == nil {
			var req *Req
			if req, err = decodeReq(row.Request); err == nil {
				res, err = conn.Send(req)
			}
		}
		if err != nil {
			r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, "harness: "+err.Error()
		} else if strings.HasPrefix(res.Err, "this connection does not serve ") && row.FindingID != "F-G1-15" {
			// F-G1-15 tests a host:port the wildcard slot does not cover; there the refusal is the rule's result.
			// D-I-02 for violation rows: the refusal is about the host, so the row's rule was not exercised.
			r.Observed, r.Outcome, r.Reason = "not_run", report.NotRun, "harness: the connection config does not serve this request's host ("+res.Err+")"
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
