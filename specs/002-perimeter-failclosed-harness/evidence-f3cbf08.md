# Verbatim source excerpts at f3cbf08

Copied by `sed -n` from the read-only clone of tinfoilsh/confidential-agent-monitor at
`f3cbf08f2959782e496a37b97cda0b94497e4def` (`git rev-parse HEAD`), so that research.md's new citations can be
checked from inside this workspace. Line numbers are the source file's.

## Dockerfile:2-2

```text
2: FROM docker.io/library/golang:1.27.3-alpine@sha256:f2c872bcee949b7be9c490efd02b48a8a2fbf947cdf533f1c58525ec9d8170fd AS toolchain
```

## dev/manual_tests/go.mod:1-11

```text
1: module github.com/tinfoilsh/confidential-agent-monitor/dev/manual_tests
2: 
3: go 1.27.3
4: 
5: require (
6: 	code.dny.dev/ssrf v0.3.0
7: 	github.com/tinfoilsh/confidential-agent-monitor v0.0.0
8: 	github.com/tinfoilsh/confidential-agent-monitor/connector/credential v0.0.0
9: 	github.com/tinfoilsh/confidential-agent-monitor/connector/slots v0.0.0
10: 	github.com/tinfoilsh/confidential-agent-monitor/connector/web v0.0.0
11: )
```

## dev/manual_tests/go.mod:44-49

```text
44: replace (
45: 	github.com/tinfoilsh/confidential-agent-monitor => ../..
46: 	github.com/tinfoilsh/confidential-agent-monitor/connector/credential => ../../connector/credential
47: 	github.com/tinfoilsh/confidential-agent-monitor/connector/slots => ../../connector/slots
48: 	github.com/tinfoilsh/confidential-agent-monitor/connector/web => ../../connector/web
49: )
```

## dev/manual_tests/main.go:54-59

```text
54: func prepare(tlsConfig func(context.Context, string) *tls.Config, transport http.RoundTripper, name, credentialName, secret, placeholder, origin string) (*liveConnection, error) {
55: 	raw, err := fs.ReadFile(catalog.Shipped, name+".json")
56: 	if err != nil {
57: 		return nil, err
58: 	}
59: 	p, err := catalog.Decode(raw)
```

## dev/manual_tests/main.go:94-104

```text
94: 	setup, err := web.Parse(config, p.Source, options, func(raw json.RawMessage) (web.Slots, error) {
95: 		return slots.Parse(raw, slots.Options{Prefix: "tfm_", MaxSignedBody: 16 << 20})
96: 	})
97: 	if err != nil {
98: 		return nil, err
99: 	}
100: 	value := new(credential.Value)
101: 	if secret != "" {
102: 		value = credential.Static(secret)
103: 	}
104: 	handler := web.Handler{Setup: setup, Transport: transport, MaxBody: 8 << 20, TLS: tlsConfig,
```

## dev/manual_tests/main.go:204-204

```text
204: 		gate := func(_ context.Context, event facts.Event) error {
```

## dev/manual_tests/main.go:228-236

```text
228: 		connect := netx.Connect(func(ctx context.Context, _, host string, port uint32, accept func() (net.Conn, error)) error {
229: 			target := connector.Target{Host: host, Port: port}
230: 			if connection.handler.Setup.Claim(target) < 0 {
231: 				return errors.New("this service does not serve the target")
232: 			}
233: 			conn, err := accept()
234: 			if err == nil {
235: 				connection.handler.Serve(ctx, conn, connection.preset, target, gate)
236: 			}
```

## cmd/perimeter/go.mod:178-187

```text
178: replace (
179: 	github.com/tinfoilsh/confidential-agent-monitor => ../../
180: 	github.com/tinfoilsh/confidential-agent-monitor/connector/credential => ../../connector/credential
181: 	github.com/tinfoilsh/confidential-agent-monitor/connector/email => ../../connector/email
182: 	github.com/tinfoilsh/confidential-agent-monitor/connector/mcp => ../../connector/mcp
183: 	github.com/tinfoilsh/confidential-agent-monitor/connector/mqtt => ../../connector/mqtt
184: 	github.com/tinfoilsh/confidential-agent-monitor/connector/nats => ../../connector/nats
185: 	github.com/tinfoilsh/confidential-agent-monitor/connector/postgres => ../../connector/postgres
186: 	github.com/tinfoilsh/confidential-agent-monitor/connector/redis => ../../connector/redis
187: 	github.com/tinfoilsh/confidential-agent-monitor/connector/session => ../../connector/session
```

## cmd/perimeter/main.go:52-55

```text
52: 	listen           = flag.String("listen", defaultListen, "SSH address; it refuses agents until unlock")
53: 	api              = flag.String("api", defaultAPI, "owner API address")
54: 	bucketURL        = flag.String("bucket", cmp.Or(os.Getenv(storageBucketEnv), os.Getenv(bucketEnv)), "blob URL holding the encrypted state")
55: 	production       = flag.Bool("production", false, "disable development features, including with a file:// bucket")
```

## cmd/perimeter/authorize.go:1-1

```text
1: package main
```

## cmd/perimeter/authorize.go:24-28

```text
24: var (
25: 	errRemoved      = errors.New("this agent's identity was removed")
26: 	errChanged      = errors.New("configuration changed; retry the request")
27: 	errAuditBacklog = errors.New("the Perimeter cannot write its audit log; requests are refused until storage recovers")
28: 	errRuleSaved    = errors.New("approval rule saved; retry the request")
```

## cmd/perimeter/authorize.go:80-86

```text
80: 
81: func (st *settings) observe(connection string, event facts.Event) (requestFacts, error) {
82: 	o, err := event.Decode()
83: 	f := requestFacts{Parameters: o.Parameters, Scope: o.Scope, Title: o.Title, Details: o.Details}
84: 	c := st.connections[connection]
85: 	if c == nil {
86: 		return f, errChanged
```

## cmd/perimeter/authorize.go:157-165

```text
157: 
158: func (s held) decideGrant(ctx context.Context, a *admitted, gr *grant) (*record, error) {
159: 	p, ok := s.identities.Lookup(a.fingerprint)
160: 	if !ok || p.Name != a.name {
161: 		return nil, errRemoved
162: 	}
163: 	if !a.valid() {
164: 		return nil, errChanged
165: 	}
```

## cmd/perimeter/authorize.go:179-182

```text
179: 		}
180: 		if s.audit.Backlogged() {
181: 			return r, errAuditBacklog
182: 		}
```

## cmd/perimeter/api.go:1-1

```text
1: package main
```

## cmd/perimeter/api.go:157-157

```text
157: 	mux.Handle("POST /unlock", jsonHandler(maxDocumentBytes, func(r *http.Request, req unlockInput) (any, error) {
```

## cmd/perimeter/api.go:193-193

```text
193: 	mux.Handle("POST /policy", s.ownerOnly(jsonHandler(maxDocumentBytes, func(r *http.Request, input sourceInput) (any, error) {
```

## cmd/perimeter/api.go:208-208

```text
208: 	mux.Handle("POST /enroll", s.ownerOnly(jsonHandler(maxDocumentBytes, func(r *http.Request, input map[string]config.Enrollment) (any, error) {
```

## cmd/perimeter/api.go:215-215

```text
215: 	mux.Handle("/connections/{name}/{control...}", s.ownerOnly(s.connectionControl))
```

## cmd/perimeter/api.go:220-220

```text
220: 	mux.Handle("GET /requests", ownerLocked(s, func(h held, _ *http.Request, _ struct{}) (any, error) {
```

## cmd/perimeter/api.go:233-233

```text
233: 	mux.Handle("POST /requests/{id}", s.ownerOnly(jsonHandler(maxDocumentBytes, func(r *http.Request, req struct {
```

## cmd/perimeter/api.go:309-314

```text
309: func (s *state) ownerOnly(next http.HandlerFunc) http.HandlerFunc {
310: 	return func(w http.ResponseWriter, r *http.Request) {
311: 		st := s.settings.Load()
312: 		c, err := requestCaller(r)
313: 		if err == nil && st == nil {
314: 			err = errLocked
```

## cmd/perimeter/api.go:340-345

```text
340: func requestCaller(r *http.Request) (caller, error) {
341: 	if c, ok := callerFrom(r.Context()); ok {
342: 		return c, nil
343: 	}
344: 	return caller{}, errOwner
345: }
```

## cmd/perimeter/config/policy.go:1-1

```text
1: package config
```

## connector/web/setup.go:23-23

```text
23: func Parse(config, definition, options json.RawMessage, slots func(json.RawMessage) (Slots, error)) (*Setup, error) {
```

## connector/web/setup.go:64-64

```text
64: func (h *Setup) Claim(target connector.Target) int {
```

## connector/web/preset.go:609-609

```text
609: func (p *Preset) Match(r *Request, config *Setup, f facts.Observation) (facts.Observation, error) {
```

## README.md:37-37

```text
37: You can also open the webui at `localhost:8081/app` to access the local control panel. The key to unlock it is in `~/.local/share/perimeter/server/owner.key`.
```

## core/transport/netx/netx.go:47-57

```text
47: // Guard is a net.Dialer Control that refuses private and reserved destinations unless a prefix in allowed holds them.
48: func Guard(allowed []netip.Prefix, network string) func(network, address string, c syscall.RawConn) error {
49: 	var v4, v6 []netip.Prefix
50: 	for _, p := range allowed {
51: 		if p.Addr().Is4() {
52: 			v4 = append(v4, p)
53: 		} else {
54: 			v6 = append(v6, p)
55: 		}
56: 	}
57: 	return ssrf.New(ssrf.WithAnyPort(), ssrf.WithNetworks(network+"4", network+"6"), ssrf.WithAllowedV4Prefixes(v4...), ssrf.WithAllowedV6Prefixes(v6...)).Safe
```

## cmd/perimeter/settings.go:347-356

```text
347: func guardedDialer(allowed []netip.Prefix, network string) *net.Dialer {
348: 	return &net.Dialer{Timeout: connections.DialTimeout, Control: netx.Guard(allowed, network)}
349: }
350: 
351: func (st *settings) client() *http.Client {
352: 	return &http.Client{Transport: connections.Identified{RoundTripper: netx.Transport(guardedDialer(st.AllowNetworks, "tcp").DialContext)}, CheckRedirect: netx.RefuseRedirects}
353: }
354: 
355: func (s *state) opener(st *settings, c *installed) core.Open {
356: 	grants := worker.Grants{Dial: s.routes.RouteDial(c.Hosts, s.identities.Keys, guardedDialer(st.AllowNetworks, c.Network).DialContext), Secrets: map[string]worker.Secret{},
```

## cmd/perimeter/config/config.go:96-96

```text
96: 	AllowNetworks      []netip.Prefix        `json:"allow_networks"`
```

## cmd/perimeter/connections/connections.go:1-1

```text
1: package connections
```

## cmd/perimeter/connections/connections.go:117-129

```text
117: func Parse(spec config.ConnectionSpec) (*Setup, error) {
118: 	parse := parsers[spec.Protocol]
119: 	if parse == nil {
120: 		return nil, fmt.Errorf("unknown kind %s", spec.Protocol)
121: 	}
122: 	p := &Setup{ConnectionSpec: spec, Network: "tcp", Hint: func(*facts.Observation, *RequestContext) error { return nil }}
123: 	if err := parse(spec, p); err != nil {
124: 		return nil, err
125: 	}
126: 	p.Claim = sandbox.RouteClaim(p.Hosts, p.Claim)
127: 	return p, nil
128: }
129: 
```

## cmd/perimeter/connections/connections.go:199-203

```text
199: 			defer transport.CloseIdleConnections()
200: 			web.Handler{Setup: setup, Transport: transport, TLS: h.TLS, Placeholder: h.Placeholder, Secret: h.Secret, MaxBody: maxBodyBytes}.Serve(ctx, conn, name, target, gate)
201: 		}}, nil
202: 	}
203: 	return httpSetup(p, setup, set)
```

## cmd/perimeter/connections/connections.go:233-233

```text
233: func httpSetup(p *Setup, setup *web.Setup, set slots.Set) error {
```

## cmd/perimeter/connections/connections.go:239-243

```text
239: 		p.Operations = map[string]config.OperationSummary{}
240: 		for id, op := range setup.Preset.Operations {
241: 			if len(op.Effects) == 0 {
242: 				return fmt.Errorf("invalid operation %q", id)
243: 			}
```

## cmd/perimeter/connections/connections.go:294-294

```text
294: 	return httpSetup(p, setup, set)
```

## go.dev/ref/mod (fetched with curl, HTTP 200, 2026-11-28; sentences extracted from the page text)

> replace directives only apply in the main module’s go.mod file and are ignored in other modules.

> A use adds a module on disk to the set of main modules in a workspace.

> If there are multiple main modules, all main modules’ go.mod files apply.

> Conflicting replace directives across main modules are disallowed, and must be removed or overridden in a replace in the go.work file .

> It is generally inadvisable to commit go.work files into version control systems, for two reasons: A checked-in go.work file might override a developer’s own go.work file from a parent directory, causing confusion when their use directives don’t apply.

## Command output: preset feature counts at f3cbf08 (analyze run 1 M4)

Run 2026-11-28 in the read-only clone (`git rev-parse HEAD` → `f3cbf08f2959782e496a37b97cda0b94497e4def`), a Python script reading every `connector/catalog/presets/*.json` and counting presets whose `http.operations` is non-empty:

```text
presets with http.operations: 192
presets with http.slots: 3 ; of which with a wildcard (*.) slot: 0
presets with an operation path containing //: 1
```
