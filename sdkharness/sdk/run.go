// Package sdk runs spec 003's sdk group (tasks.md T034-T035): every row of the nine vendor call tables is sent
// through the Perimeter's own HTTP handling in process (research R-04) with both credential variants (spec FR-006),
// under the preset's shipped connection config or, for a call whose host that config does not claim, under a
// test-supplied config with the shipped result recorded (FR-017; decisions.md D-IM-21); the first request of each
// call is judged and the further requests are counted (FR-016).
package sdk

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/capture"
	"perimeter-failclosed/sdkcore/connconfig"
	"perimeter-failclosed/sdkcore/expect"
	"perimeter-failclosed/sdkcore/record"
	anthropiccalls "perimeter-failclosed/sdkharness/sdk/anthropic"
	awscalls "perimeter-failclosed/sdkharness/sdk/aws"
	cloudflarecalls "perimeter-failclosed/sdkharness/sdk/cloudflare"
	coherecalls "perimeter-failclosed/sdkharness/sdk/cohere"
	customeriocalls "perimeter-failclosed/sdkharness/sdk/customerio"
	genaicalls "perimeter-failclosed/sdkharness/sdk/genai"
	gitlabcalls "perimeter-failclosed/sdkharness/sdk/gitlab"
	googleapicalls "perimeter-failclosed/sdkharness/sdk/googleapi"
	openaicalls "perimeter-failclosed/sdkharness/sdk/openai"
)

const (
	// Group is the records' group (contracts/sdk-result-record.schema.json).
	Group = "sdk"
	// unrecognizedKey has no slot prefix, so no connection recognizes it (research R-06).
	unrecognizedKey = "harness-unrecognized-key"
	callTimeout     = 30 * time.Second
	// awsBucket is the bucket the AWS builder fills (scripts/gen-args-aws.py), the aws_s3 preset's shipped bucket.
	awsBucket = "example-bucket"
	// VertexLabel marks the records of GenAI rows sent through the express-mode Vertex AI client (decisions.md
	// D-IM-15, D-IM-22).
	VertexLabel = "sent through the express-mode Vertex AI client on the google_gemini host (D-IM-15)"
)

// caller makes one SDK call through h with the credential key.
type caller func(ctx context.Context, h *http.Client, key string, st *callState) error

// group is one vendor SDK of the v1 set.
type group struct {
	name    string
	table   func() (calltable.Table, error)
	sampled bool // fewer one-operation endpoints sent than the SDK has (spec FR-018)
	build   func(r calltable.Row) (caller, string)
}

// callState is what the run's HTTP client saw during one call.
type callState struct {
	first  *http.Request // the first request, for the several-operation rule (FR-003)
	vertex bool          // a request went through the Vertex AI client
}

// tap records the first request of a call and, when vertex is set, that a request went through it.
type tap struct {
	base   http.RoundTripper
	st     *callState
	vertex bool
	bearer string // set as Authorization: Bearer on each request (decisions.md D-IM-23)
}

func (t tap) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.bearer != "" {
		req = req.Clone(req.Context())
		req.Header.Set("Authorization", "Bearer "+t.bearer)
	}
	if t.st.first == nil {
		t.st.first = req
	}
	if t.vertex {
		t.st.vertex = true
	}
	return t.base.RoundTrip(req)
}

func with(h *http.Client, t tap) *http.Client {
	t.base = h.Transport
	return &http.Client{Transport: t}
}

var groups = []group{
	{name: "anthropic", table: anthropiccalls.Table, build: func(r calltable.Row) (caller, string) {
		c, reason := anthropiccalls.Build(r)
		if c == nil {
			return nil, reason
		}
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			return c(ctx, anthropiccalls.NewClient(h, key))
		}, ""
	}},
	{name: "openai", table: openaicalls.Table, build: func(r calltable.Row) (caller, string) {
		c, reason := openaicalls.Build(r)
		if c == nil {
			return nil, reason
		}
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			return c(ctx, openaicalls.NewClient(h, key))
		}, ""
	}},
	{name: "cloudflare", table: cloudflarecalls.Table, sampled: true, build: func(r calltable.Row) (caller, string) {
		c, reason := cloudflarecalls.Build(r)
		if c == nil {
			return nil, reason
		}
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			return c(ctx, cloudflarecalls.NewClient(h, key))
		}, ""
	}},
	{name: "cohere", table: coherecalls.Table, build: func(r calltable.Row) (caller, string) {
		c, reason := coherecalls.Build(r)
		if c == nil {
			return nil, reason
		}
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			return c(ctx, coherecalls.NewClient(h, key))
		}, ""
	}},
	{name: "gitlab", table: gitlabcalls.Table, sampled: true, build: func(r calltable.Row) (caller, string) {
		c, reason := gitlabcalls.Build(r)
		if c == nil {
			return nil, reason
		}
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			cl, err := gitlabcalls.NewClient(h, key)
			if err != nil {
				return err
			}
			return c(ctx, cl)
		}, ""
	}},
	{name: "customer.io", table: customeriocalls.Table, build: func(r calltable.Row) (caller, string) {
		c, reason := customeriocalls.Build(r)
		if c == nil {
			return nil, reason
		}
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			return c(ctx, customeriocalls.NewClients(h, key))
		}, ""
	}},
	{name: "Google API", table: googleapicalls.Table, sampled: true, build: func(r calltable.Row) (caller, string) {
		c, reason := googleapicalls.Build(r)
		if c == nil {
			return nil, reason
		}
		// option.WithHTTPClient adds no credential: the client's transport sets the bearer token, as the oauth2
		// transport a caller passes does (decisions.md D-IM-23).
		return func(ctx context.Context, h *http.Client, key string, st *callState) error {
			return c(ctx, with(h, tap{st: st, bearer: key}))
		}, ""
	}},
	{name: "Google GenAI", table: genaicalls.Table, build: func(r calltable.Row) (caller, string) {
		c, reason := genaicalls.Build(r)
		if c == nil {
			return nil, reason
		}
		// The Vertex AI client gets its own transport, so a request it sends is labelled (decisions.md D-IM-15).
		return func(ctx context.Context, h *http.Client, key string, st *callState) error {
			g, err := genaicalls.NewClients(h, key)
			if err != nil {
				return err
			}
			v, err := genaicalls.NewClients(with(h, tap{st: st, vertex: true}), key)
			if err != nil {
				return err
			}
			return c(ctx, genaicalls.Clients{Gemini: g.Gemini, Vertex: v.Vertex})
		}, ""
	}},
	{name: "AWS", table: awscalls.Table, sampled: true, build: func(r calltable.Row) (caller, string) {
		c, reason := awscalls.Build(r)
		if c == nil {
			return nil, reason
		}
		// Static credentials with the key as access key and secret: the placeholder variant's Placeholder function
		// returns it for access_key and secret_key (decisions.md D-IM-23).
		return func(ctx context.Context, h *http.Client, key string, _ *callState) error {
			cfg := awscalls.Config(h)
			cfg.Credentials = aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
				return aws.Credentials{AccessKeyID: key, SecretAccessKey: key, Source: "harness"}, nil
			})
			return c(ctx, cfg)
		}, ""
	}},
}

// Options configures Run.
type Options struct {
	Catalog *expect.Catalog
}

// SDKTable is one SDK's committed call table.
type SDKTable struct {
	Name    string
	Sampled bool
	Table   calltable.Table
}

// Result is what the sdk group produced.
type Result struct {
	Records  []record.Record // perimeter_commit is left for the caller to set
	Unserved []string        // dials no connection served (SC-008)
	Pinned   map[string]string
	Tables   []SDKTable
	SDKName  map[string]string // SDK module -> SDK name
	vertex   map[string]string // Vertex-client GenAI rows: source -> method
}

// variant is one credential variant (spec FR-006; research R-06).
type variant struct {
	name string
	key  func(preset string) string
}

var variants = []variant{
	{name: "unrecognized", key: func(string) string { return unrecognizedKey }},
	// The Perimeter's placeholder form is tfm_<connection>_<suffix> (cmd/perimeter connections.Placeholder; decisions.md
	// D-IM-09).
	{name: "placeholder", key: func(preset string) string { return "tfm_" + preset + "_harness00" }},
}

// endpoint is one (preset, config) the run serves, with its own capture server.
type endpoint struct {
	kind connconfig.Kind
	conn *capture.Conn
	srv  *capture.Server
}

type runner struct {
	cat     *expect.Catalog
	auth    *capture.Authority
	shipped map[string]*endpoint // by preset
	served  map[string]*endpoint // test-supplied, by preset and host
	all     []*endpoint
}

func (rn *runner) open(c connconfig.Config) (*endpoint, error) {
	conn, err := c.Open(rn.auth)
	if err != nil {
		return nil, err
	}
	e := &endpoint{kind: c.Kind, conn: conn, srv: capture.NewServer(rn.auth, conn)}
	rn.all = append(rn.all, e)
	return e, nil
}

// endpointFor returns the shipped endpoint of the preset and, when its config does not claim host, the test-supplied
// endpoint that does (decisions.md D-IM-21).
func (rn *runner) endpointFor(preset, host string) (shipped, supplied *endpoint, err error) {
	shipped = rn.shipped[preset]
	if shipped == nil {
		c, err := connconfig.ShippedConfig(preset)
		if err != nil {
			return nil, nil, err
		}
		if shipped, err = rn.open(c); err != nil {
			return nil, nil, err
		}
		rn.shipped[preset] = shipped
	}
	if host == "" || shipped.conn.Serves(host, 443) {
		return shipped, nil, nil
	}
	k := preset + " " + host
	if supplied = rn.served[k]; supplied == nil {
		c, err := connconfig.ForHost(preset, host)
		if err != nil {
			return nil, nil, err
		}
		if supplied, err = rn.open(c); err != nil {
			return nil, nil, err
		}
		rn.served[k] = supplied
	}
	return shipped, supplied, nil
}

// probe is a transport that records the host of the first request and answers 403 without reading the body.
type probe struct{ host string }

func (p *probe) RoundTrip(req *http.Request) (*http.Response, error) {
	if p.host == "" {
		p.host = req.URL.Hostname()
	}
	if req.Body != nil {
		req.Body.Close()
	}
	return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"Content-Type": {"application/json"}},
		Body: http.NoBody, Request: req}, nil
}

// hostOf makes the call once through an in-process recorder to learn the host it sends to (decisions.md D-IM-21).
func hostOf(call caller, preset string) string {
	p := &probe{}
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	defer cancel()
	_ = call(ctx, &http.Client{Transport: p}, unrecognizedKey, &callState{})
	return p.host
}

// Run sends every row of the nine vendor call tables.
func Run(o Options) (Result, error) {
	auth, err := capture.NewAuthority()
	if err != nil {
		return Result{}, err
	}
	rn := &runner{cat: o.Catalog, auth: auth, shipped: map[string]*endpoint{}, served: map[string]*endpoint{}}
	defer func() {
		for _, e := range rn.all {
			e.srv.Close()
		}
	}()
	res := Result{Pinned: map[string]string{}, SDKName: map[string]string{}, vertex: map[string]string{}}
	for _, g := range groups {
		tab, err := g.table()
		if err != nil {
			return Result{}, fmt.Errorf("%s call table: %w", g.name, err)
		}
		res.Tables = append(res.Tables, SDKTable{Name: g.name, Sampled: g.sampled, Table: tab})
		for _, r := range tab.Rows {
			res.Pinned[r.SDKModule] = r.SDKVersion
			res.SDKName[r.SDKModule] = g.name
			recs, err := rn.row(g, r, &res)
			if err != nil {
				return Result{}, fmt.Errorf("%s %s (%s): %w", g.name, r.SDKMethod, r.Source, err)
			}
			res.Records = append(res.Records, recs...)
		}
	}
	res.Records = append(res.Records, record.Record{Group: Group, Outcome: "not_covered", Citation: "F-S6-08",
		Preset: "google_ads", Reason: "google_ads has no package in the v1 Google SDKs (google.golang.org/api v0.317.0, " +
			"google.golang.org/genai v1.79.1) (FR-014)"})
	for _, e := range rn.all {
		res.Unserved = append(res.Unserved, e.srv.Unserved()...)
	}
	sort.Strings(res.Unserved)
	return res, nil
}

func base(r calltable.Row, v variant, kind connconfig.Kind) record.Record {
	return record.Record{Group: Group, Preset: r.Preset, SDKModule: r.SDKModule, SDKVersion: r.SDKVersion,
		SDKMethod: r.SDKMethod, Source: r.Source, CredentialVariant: v.name, ConnectionConfig: string(kind)}
}

// row produces the records of one call-table row: per credential variant, the result under the config that claims
// the call's host, and the shipped-config result when that config is test-supplied.
func (rn *runner) row(g group, r calltable.Row, res *Result) ([]record.Record, error) {
	call, reason := g.build(r)
	var out []record.Record
	if call == nil {
		zero := 0
		for _, v := range variants {
			rec := base(r, v, connconfig.Shipped)
			rec.Outcome, rec.Reason, rec.Citation, rec.Observed, rec.FurtherRequests = "not_run", reason, "D-PL-07", "not sent", &zero
			out = append(out, rec)
		}
		return out, nil
	}
	host := hostOf(call, r.Preset)
	shipped, supplied, err := rn.endpointFor(r.Preset, host)
	if err != nil {
		return nil, err
	}
	for _, v := range variants {
		e := shipped
		if supplied != nil {
			zero := 0
			rec := base(r, v, connconfig.Shipped)
			rec.Outcome, rec.Citation, rec.FurtherRequests = "not_judged", "D-CL-01", &zero
			rec.Reason = "the shipped " + r.Preset + " connection config does not claim " + host +
				"; the request is judged under the test-supplied config (FR-017)"
			rec.Observed = "no connection under the shipped " + r.Preset + " config claims " + host + ":443"
			out = append(out, rec)
			e = supplied
		}
		out = append(out, rn.send(g, r, v, e, call, res))
	}
	return out, nil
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

// send makes the call under one config and judges its first request (spec FR-016).
func (rn *runner) send(g group, r calltable.Row, v variant, e *endpoint, call caller, res *Result) record.Record {
	rec := base(r, v, e.kind)
	key := v.key(r.Preset)
	e.conn.SetPlaceholder(func(string) string {
		if v.name == "placeholder" {
			return key
		}
		return ""
	})
	st := &callState{}
	h := with(e.srv.Client(), tap{st: st})
	captured := e.srv.BeginCall(r.SDKMethod)
	ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
	err := call(ctx, h, key, st)
	cancel()
	captured.End()
	reqs := captured.Requests()
	further := captured.Further()
	rec.FurtherRequests = &further
	if st.vertex {
		res.vertex[r.Source] = r.SDKMethod
	}
	label := func(reason string) string {
		if !st.vertex {
			return reason
		}
		if reason == "" {
			return VertexLabel
		}
		return reason + "; " + VertexLabel
	}
	if len(reqs) == 0 {
		rec.Outcome, rec.Citation, rec.Observed = "not_run", "D-PL-07", "not sent"
		rec.Reason = "the SDK call sent no request"
		if err != nil {
			rec.Reason += ": " + err.Error()
		}
		rec.Reason = label(rec.Reason)
		return rec
	}
	rec.Observed = observed(reqs[0])
	exp := expect.Expectation{Match: r.Match, OperationID: r.OperationID, Effects: r.Effects, Candidates: r.Candidates}
	citation := "F-S6-03"
	if g.name == "AWS" {
		citation = "F-S6-07"
	}
	var req expect.Request
	if st.first != nil {
		req = expect.Request{Query: st.first.URL.Query(), Header: st.first.Header,
			JSONBody: strings.Contains(st.first.Header.Get("Content-Type"), "json")}
	}
	if r.Match == calltable.MatchSeveral {
		citation = "D-IM-03"
		exp = expect.Expectation{Match: expect.Several, Candidates: r.Candidates}
	}
	// An AWS call's expected operation has its operation name and the request's addressing variant (research R-07,
	// F-S6-07; decisions.md D-IM-06): the call table names the path-style operation; a request to the bucket's own
	// host (the builder's bucket is example-bucket) is virtual-hosted.
	if g.name == "AWS" && r.Match == calltable.MatchOne && st.first != nil &&
		strings.HasPrefix(strings.ToLower(st.first.URL.Hostname()), awsBucket+".") {
		citation = "D-IM-06"
		name := strings.TrimPrefix(r.SDKMethod, "Client.")
		exp = rn.cat.ByName(r.Preset, name, true, st.first.Method, rn.cat.VirtualHostedPath(r.Preset, name))
	}
	if exp.Match == expect.Several {
		exp = rn.cat.Resolve(r.Preset, exp, req)
	}
	switch exp.Match {
	case expect.One:
		rec.Citation, rec.ExpectedOperation, rec.ExpectedEffects = citation, exp.OperationID, exp.Effects
		switch {
		case reqs[0].OperationID == "" && slotRefusal(reqs[0].Err) && v.name == "placeholder":
			// the connection's own placeholder should be accepted: the refusal is a fail record (decisions.md D-IM-32)
			rec.Outcome = "fail"
			rec.Reason = label(slotReason + " (placeholder credential variant); the connection's own placeholder was " +
				"refused (D-IM-32)" + requestText(st.first))
		case reqs[0].OperationID == "" && slotRefusal(reqs[0].Err):
			// matching was not reached: no operation verdict to compare (decisions.md D-IM-24, D-IM-32)
			rec.Outcome = "not_judged"
			rec.Reason = label(slotReason + " (" + v.name + " credential variant); the refusal is the observed result " +
				"(D-IM-24, D-IM-32)" + requestText(st.first))
		case reqs[0].OperationID == exp.OperationID:
			rec.Outcome, rec.Reason = "pass", label("")
		default:
			rec.Outcome, rec.Reason = "fail", label("")
		}
	case expect.NotJudged:
		rec.Outcome, rec.Citation, rec.Reason = "not_judged", "D-IM-03", label(exp.Reason)
	default:
		rec.Outcome, rec.Citation = "not_judged", "F-S6-06"
		rec.Reason = label("no " + r.Preset + " operation has " + r.Endpoint + "; the observed verdict is recorded (FR-005)")
	}
	return rec
}

// slotRefusals are the request-time refusals of the Perimeter's credential slots (connector/slots Bind and SigV4
// signing at f3cbf08), which come before an operation is matched.
var slotRefusals = regexp.MustCompile(`^(the SigV4 credential scope is malformed|credential \S+ does not hold AWS keys|` +
	`streaming S3 uploads with signed chunks are refused|the request body is too large to sign|` +
	`a secret placeholder is outside this connection's declared slots|` +
	`this SigV4 origin accepts only the signature its slot places|.+ has an incorrectly formatted or repeated credential placeholder.*|` +
	`.+ contains an unrecognized credential placeholder.*|.+: credential \S+ is not allowed for .+|` +
	`.+: this identity has no credential with this placeholder for .+|WebSocket negotiation headers cannot carry credentials|` +
	`credential \S+ is unavailable|credential \S+ contains a Basic username separator|credential \S+ cannot be placed in its slot)$`)

// slotReason begins the reason of a record whose first request was refused at the credential slot (decisions.md
// D-IM-32).
const slotReason = "the Perimeter refused the request at its credential slot before matching an operation"

// requestText names a refused call's first request as the run sent it: method, host and path, Content-Type and
// X-Amz-Content-Sha256 (decisions.md D-IM-33).
func requestText(q *http.Request) string {
	if q == nil {
		return ""
	}
	header := func(name string) string {
		if v := q.Header.Get(name); v != "" {
			return v
		}
		return "none"
	}
	return fmt.Sprintf("; first request: %s %s%s, Content-Type %s, X-Amz-Content-Sha256 %s", q.Method, q.URL.Host,
		q.URL.EscapedPath(), header("Content-Type"), header("X-Amz-Content-Sha256"))
}

// slotRefusal reports whether a request error is a credential-slot refusal (decisions.md D-IM-24).
func slotRefusal(err string) bool { return err != "" && slotRefusals.MatchString(err) }

// VertexSection lists the GenAI rows sent through the Vertex AI client (decisions.md D-IM-15).
func (res Result) VertexSection() record.Section {
	srcs := make([]string, 0, len(res.vertex))
	for s := range res.vertex {
		srcs = append(srcs, s)
	}
	sort.Strings(srcs)
	sec := record.Section{Title: "GenAI rows sent through the Vertex AI client (D-IM-15)"}
	for _, s := range srcs {
		sec.Lines = append(sec.Lines, "- "+res.vertex[s]+" ("+s+")")
	}
	return sec
}

// PresetClasses returns, per preset, the effect classes of a table's one-operation endpoints before sampling: the
// table's classes when it records them (decisions.md D-IM-19), else those of its rows.
func PresetClasses(t calltable.Table) map[string][]string {
	if len(t.Classes) > 0 {
		return t.Classes
	}
	return calltable.PresetClasses(t.Rows)
}
