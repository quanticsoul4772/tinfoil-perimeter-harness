# SDK coverage research for spec 003 (Perimeter fail-closed harness)

Date: 2026-11-28. Sources: Perimeter checkout `%TEMP%\perimeter-research\confidential-agent-monitor` at
`f3cbf08f2959782e496a37b97cda0b94497e4def` (read-only); spec 002 harness in `D:\Projects\tinfoil\perimeter-failclosed`
(read-only). SDK modules were downloaded into `perimeter-failclosed\.scratch\gomod` (Go module cache, no code run).
Evidence is file:line at f3cbf08 for Perimeter code, module@version + file:line for SDK code, a URL, or a command and its
output. Anything else is labeled **Inference**.

## Decided before research (parallax decide, recorded per the goal)

- D-S0-01 SDK uses ranked by benefit: A vendor Go SDKs as real-traffic generators 80; D tinfoil-go verify negative
  paths 66; B Tinfoil SDK traffic through the `tinfoil` preset 62; C MCP go-sdk checks 55. All four are in scope.
  Priority: A+B (same method, Tinfoil SDK first), then D, then C. Reason for A: spec 002's conforming requests are built
  from the presets themselves, so they cannot show a preset that disagrees with what real clients send.

## S1 SDK inventory

Question: for presets with HTTP operations, which have a vendor-published Go SDK, with module path and version, and can
the SDK take a custom HTTP client or transport and a base URL?

Method (commands run from `perimeter-failclosed`):
- Presets with HTTP or GraphQL operations, from `harness/oracle/catalog-f3cbf08.json` (spec 002's stored f3cbf08
  catalog): **192** (`.scratch/s1-presets.txt`).
- Latest versions from the module proxy: `curl https://proxy.golang.org/<module>/@latest` for 70 candidate module
  paths (`.scratch/s1-proxy.txt`, `.scratch/s1-proxy2.txt`). A candidate list was written from the preset names; a
  vendor-published SDK is one whose module lives under the vendor's own organization.
- Each candidate SDK downloaded with `go mod download -json <module>@<version>` (Go 1.27.3) and searched for
  client-option functions (`.scratch/s1-opts.txt`, `.scratch/s1-opts2.txt`).

### Findings

- **F-S1-01** 192 presets in the f3cbf08 catalog have HTTP or GraphQL operations. Evidence: command above, output
  `192`.
- **F-S1-02** Vendor-published Go SDKs with both a custom HTTP client option and a base-URL option, confirmed in the
  source:

  | Preset(s) | Module@version | HTTP client option | Base URL option |
  |---|---|---|---|
  | tinfoil | github.com/tinfoilsh/tinfoil-go@v0.16.4 | `WithTransport(mode TransportMode)` ehbp_transport.go:74 (selects a transport mode, not an `http.Client`; see S3) | `WithBaseURL` ehbp_transport.go:85 |
  | anthropic | github.com/anthropics/anthropic-sdk-go@v1.84.0 | `option.WithHTTPClient` option/requestoption.go:174 | `option.WithBaseURL` option/requestoption.go:144 |
  | openai (also azure_open_ai through `azure.WithEndpoint` azure/azure.go:76) | github.com/openai/openai-go/v3@v3.108.0 | `option.WithHTTPClient` option/requestoption.go:61 | `option.WithBaseURL` option/requestoption.go:30 |
  | cohere | github.com/cohere-ai/cohere-go/v2@v2.20.1 | `WithHTTPClient` client/options.go:18 | `WithBaseURL` client/options.go:13 |
  | cloudflare_api | github.com/cloudflare/cloudflare-go/v7@v7.15.0 | `option.WithHTTPClient` option/requestoption.go:58 | `option.WithBaseURL` option/requestoption.go:28 |
  | gitlab | gitlab.com/gitlab-org/api/client-go/v2@v2.64.0 | `WithHTTPClient` client_options.go:115 | `WithBaseURL` client_options.go:32 |
  | customer_io | github.com/customerio/go-customerio/v3@v3.13.0 | `WithHTTPClient` options.go:72 | `WithURL` options.go:88 |
  | google_* (22 presets incl. gmail, you_tube, g_suite_admin) | google.golang.org/api@v0.317.0 | `option.WithHTTPClient` option/option.go:268 | `option.WithEndpoint` option/option.go:227 |
  | aws_* (15 presets) and s3 | github.com/aws/aws-sdk-go-v2@v1.48.2 with per-service modules, e.g. service/s3@v1.116.2 | `aws.Config.HTTPClient` aws/config.go:53; s3 `Options.HTTPClient` options.go:182 | `aws.Config.BaseEndpoint` aws/config.go:153 |

- **F-S1-03** Vendor-published SDKs found with only part of the support, or unresolved within this gap's budget:
  stripe-go/v87@v87.2.0 (`HTTPClient *http.Client` stripe.go:224, `SetHTTPClient` stripe.go:2021; base-URL setting not
  found by the search); mailgun-go/v5@v5.20.0 (`SetHTTPClient` mailgun.go:358; base URL not found); genai@v1.79.1
  (`HTTPClient` client.go:141; base URL only seen as an `HTTPOptions` field types.go:2160, not confirmed as the client's
  endpoint); go-pinecone/v6@v6.1.0 (options only in internal generated packages, e.g.
  internal/gen/db_control/db_control_2026-04.oas.go:1409, 2817); okta-sdk-golang/v7@v7.0.0 (`Configuration.HTTPClient`
  okta/configuration.go:122, `Host` :115); grafana-openapi-client-go (`WithHTTPClient`
  client/grafana_http_api_client.go:361, `TransportConfig.WithHost` :200); netlify open-api/v2@v2.63.1
  (`TransportConfig.WithHost` go/plumbing/netlify_client.go:81); weaviate-go-client/v6@v6.0.1 (`WithHost` client.go:164,
  no client option found); datadog-api-client-go/v2@v2.67.0, twilio-go@v1.33.1, sendgrid-go@v3.16.1+incompatible,
  msgraph-sdk-go@v1.107.0, azopenai@v0.9.0, posthog-go@v1.44.1, go-elasticsearch/v9@v9.5.3: no matching option function
  found by the search (their configuration may use other names; unresolved).
- **F-S1-04** Go modules for these presets exist but are not published by the vendor's own organization:
  github.com/google/go-github (github; latest major at least v82.0.0), github.com/slack-go/slack@v0.36.0 (slack),
  github.com/dropbox/dropbox-sdk-go-unofficial/v6@v6.6.4 (dropbox; "unofficial" in the module path). Evidence:
  `.scratch/s1-proxy.txt`, `.scratch/s1-proxy2.txt`.
- **F-S1-05** No module was found at the proxy for github.com/mistralai/client-go, github.com/zendesk/zendesk-go,
  github.com/shopify/shopify-api-go, github.com/notionhq/notion-sdk-go, github.com/linear/linear-go (proxy answer: not
  found). For the other presets no candidate module was tried. **Inference**: most of the 192 presets have no
  vendor-published Go SDK.
- **F-S1-06** v1 SDK set (decision D-S1-01 below): tinfoil-go, anthropic-sdk-go, openai-go/v3, cohere-go/v2,
  cloudflare-go/v7, gitlab client-go/v2, go-customerio/v3, google.golang.org/api, aws-sdk-go-v2. They cover the presets
  tinfoil, anthropic, openai, cohere, cloudflare_api, gitlab, customer_io, the 22 google presets and the 16 aws/s3
  presets (45 presets; count confirmed in F-S6-01). **Inference**: each google and aws preset maps to a generated API package or service module of
  these SDKs; the per-preset mapping is checked in S6.

### Decision D-S1-01 (parallax decide)

- Question: which v1 SDK set?
- Options and scores: Evidenced set (every SDK with a confirmed client and base-URL option) 86; AI-provider set
  (tinfoil-go, anthropic, openai, cohere) 55; Minimal set (tinfoil-go and anthropic) 38; Broad set (evidenced set plus
  ten partially resolved SDKs) 30. Confidence 0.655. Lead 31.
- Result: Evidenced set (F-S1-06).

S1 result: gap S1, verdict resolved (the v1 set is chosen; the partial SDKs in F-S1-03 stay unresolved), 6 findings, 0
parked.

## S2 Capture path

Question: how does a request captured from an SDK's transport reach connector/web capture and `Preset.Match`
in-process; what Setup, slots and credential placeholders does it need; how does spec 002's harness already call these?

### Call path (Perimeter at f3cbf08, `connector/web` unless noted)

| Step | Code |
|---|---|
| Build the connection setup from the connection config, the preset definition and options | `Parse(config, definition, options, slots)` setup.go:23, `New` setup.go:38; host claims `(*Setup).Claim` setup.go:64 |
| Serve one client connection | `(Handler).Serve(ctx, conn, _, target, gate)` http.go:73; TLS server when the port is not 80, with `h.TLS(ctx, host)` http.go:75-77 |
| Parse each request | `parseRequest` http.go:142 → `parse` http.go:157: the request's host and port must equal the connection's target http.go:162-164 → `capture` http.go:170 |
| Bind credential slots | `h.slots.Bind(r, origin, h.Placeholder)` http.go:220 (`connector/slots` `Set.Bind` slots.go:214) |
| Describe and match | gate call with `facts.Capture(request.Describe(h.Setup))` http.go:97; `Describe` preset.go:27 fingerprints `sensitive_query` values preset.go:28-41 → `describe` preset.go:46 (an invalid request returns its error preset.go:53-54) → `Preset.Match` preset.go:61-62, defined preset.go:609 |
| Gate decision | a gate error answers 403 with the error text http.go:97-100; otherwise the request goes upstream through `h.Transport` http.go:106-111 |

### Findings

- **F-S2-01** `Handler.Serve` (http.go:73) takes any `net.Conn`, a `connector.Target` and a gate function, and calls
  the gate with the captured facts before any upstream call (http.go:97). A gate that records the facts and returns an
  error stops the request with a 403 and no upstream contact (http.go:97-100). Evidence: http.go:73-113.
- **F-S2-02** The connection's target host and port must equal the request's host and port, else the request is
  invalid: "a channel to %s:%d cannot carry a request for %s:%d" (http.go:162-164). An SDK request therefore has to use
  the preset's origin as its host on a connection whose target is that origin.
- **F-S2-03** The facts the gate receives come from `Request.Describe` (preset.go:27), which fingerprints
  `sensitive_query` values (preset.go:28-41) and calls `Preset.Match` for a preset with an HTTP section
  (preset.go:61-62); an invalid request returns its error with the facts (preset.go:53-54).
- **F-S2-04** `Setup` is built by `web.Parse(config, definition, options, slots)` (setup.go:23) from the connection
  config (hosts, slots), the preset JSON and options (the `{origin}` value).
- **F-S2-05** Credential slots: `Set.Bind` (slots.go:214) skips a slot whose placeholder function returns "" for the
  slot's value (slots.go:230-232). A value in a slot's location that contains the set's prefix but not the expected
  placeholder is refused ("contains an unrecognized credential placeholder", slots.go:284-293). An SDK can therefore
  send a dummy key without the prefix when the placeholder function returns "", or send the placeholder to exercise
  credential placement. **Inference**: the field check at slots.go:295-314 refuses prefix-bearing values that match no
  credential; it was not read in full.
- **F-S2-06** Spec 002's harness already drives this path in-process (`harness/matchcheck/conn.go`): `web.Parse` with
  `slots.Parse` (prefix `tfm_`) conn.go:190; `web.Handler{Setup, Transport: refusingTransport{}, Placeholder: func(string)
  string { return "" }, TLS: per-host leaf from a per-run CA}` conn.go:196-199; `Send` conn.go:252 opens `net.Pipe`
  conn.go:267, records the event in the gate conn.go:270, runs `Serve` conn.go:281, speaks TLS with the run's CA
  conn.go:285, reads the response conn.go:312, and decodes the operation with `facts.Event(...).Decode()` conn.go:328.
- **F-S2-07** **Inference**: an SDK's traffic can enter the same path if the SDK gets an `http.Client` whose transport,
  for each dialed host:port, runs `Handler.Serve` on one end of a `net.Pipe` with that host:port as the target and
  trusts the harness CA, while the SDK's base URL is the preset's origin (F-S2-02). The SDK then sees a 403 for each
  call (F-S2-01) and nothing leaves the process. The SDK options that allow this are in F-S1-02.

S2 result: gap S2, verdict resolved (call path with file:line), 7 findings, 1 parked.

### Decision D-S2-01 (parallax decide)

- Question: which credential values SDK requests carry through the capture path (F-S2-05). Options and scores: run each
  request with a credential value the connection does not recognize and with the connection's credential placeholder,
  recording which was used 72; placeholder only 66; unrecognized value only 15. Confidence 0.53. Lead 6 (small).
  Result: both values, each result stating which.

## S3 Tinfoil SDK

Question: tinfoil-go client endpoints against the `tinfoil` preset's 13 operations; whether the client attests before
sending; how a test reaches the request without a real enclave.

### Findings

- **F-S3-01** The `tinfoil` preset at f3cbf08 (`connector/catalog/presets/tinfoil.json`) has 13 HTTP operations, all on
  origin `https://inference.tinfoil.sh`, with `http.slots` set; its catalog connection is a `tinfoil` connection
  (`{"enclave": "inference.tinfoil.sh", "repo": "tinfoilsh/confidential-model-router"}`). Evidence: command reading the
  preset JSON (operations listed in the table below).
- **F-S3-02** tinfoil-go@v0.16.4's `Client` embeds `*openai.Client` (tinfoil_client.go:13-14) from
  github.com/openai/openai-go/v3@v3.42.0 (go.mod:8), built with `option.WithHTTPClient(httpClient)` and
  `option.WithBaseURL("https://<enclave>/v1/")` (tinfoil_client.go:35-43). Its request methods and paths are
  openai-go v3.42.0's.
- **F-S3-03** Endpoint-to-operation table (openai-go v3.42.0 paths are relative to the `/v1/` base):

  | Preset operation (method, path, effects) | tinfoil-go call (openai-go@v3.42.0) |
  |---|---|
  | chat POST /v1/chat/completions (generate, pay, send) | `Chat.Completions.New` chatcompletion.go:74; `NewStreaming` :107 |
  | responses POST /v1/responses (generate, pay, send) | `Responses.New` responses/response.go:63; streaming :87 |
  | responses.input_tokens POST /v1/responses/input_tokens (read) | responses/inputtoken.go:45 |
  | completions POST /v1/completions (generate, pay, send) | completion.go:48; streaming :65 |
  | embeddings POST /v1/embeddings (generate, pay, send) | `Embeddings.New` embedding.go:41-45 |
  | audio.speech POST /v1/audio/speech (generate, pay, send) | audiospeech.go:44 |
  | audio.transcriptions POST /v1/audio/transcriptions (generate, pay, send; body any) | audiotranscription.go:52, :71 |
  | models.list GET /v1/models (read) | model.go:61 |
  | messages POST /v1/messages | none found |
  | messages.count_tokens POST /v1/messages/count_tokens | none found |
  | chat.input_tokens POST /v1/chat/completions/input_tokens | none found |
  | decisions POST /v1/decisions | none found |
  | convert.file POST /v1/convert/file | none found |
  | (no operation) GET /v1/chat/completions | `Chat.Completions.List` chatcompletion.go:143-149 |
  | (no operation) POST /v1/responses/compact | responses/response.go:161 |

  8 of the 13 operations have a tinfoil-go call; 5 have none found by the path search; 2 tinfoil-go calls have no preset
  operation. Evidence: `grep 'path := "...'` over openai-go@v3.42.0.
- **F-S3-04** The client attests before its first request. In the default EHBP mode, `ehbpHTTPClient`
  (ehbp_transport.go:236-255) calls `SecureClient.NewTransport` (verifier/client/transport.go:20), which calls
  `registerTransport` and `verifiedState` (transport.go:31-33) when the client is built. `NewDefaultClient` also fetches
  the router list and verifies a candidate (verifier/client/client.go:109-124). In TLS mode `secureClient.HTTPClient()`
  is used (ehbp_transport.go:149-156).
- **F-S3-05** `VerificationOptions` holds only `PinnedRegisters` and `FreshnessMaxAge` (verifier/client/client.go:76-81);
  no option skips or replaces attestation. A tinfoil-go `Client` cannot be built without a verified attestation
  document. Whether a stub enclave could serve one that verifies is S4's question for the Perimeter side; for
  tinfoil-go itself it is unresolved here.
- **F-S3-06** In EHBP mode request bodies are encrypted so that only the verified enclave can decrypt them
  (ehbp_transport.go:24-27), and an `X-Tinfoil-Enclave-Url` header is added when the base URL's origin differs from
  the enclave's (ehbp_transport.go:16-18, 246-247). **Inference**: the `tinfoil` preset's operations declare
  `body: json` (F-S3-01), so a sealed body would not match a JSON body matcher; the Perimeter's own `tinfoil` connection
  (F-S3-01) is what attests and seals, which suggests a client behind the Perimeter sends plain requests.
- **F-S3-07** **Inference**: a test reaches the requests without an enclave by driving openai-go v3.42.0, the client
  tinfoil-go embeds (F-S3-02), with the harness transport (`option.WithHTTPClient`) and base URL
  `https://inference.tinfoil.sh/v1/`. This produces the method, path and body tinfoil-go builds before its transport
  layers (EHBP sealing, enclave-URL header, user cache secret, recovery; ehbp_transport.go:163-175).

S3 result: gap S3, verdict resolved: the endpoint-to-operation table is F-S3-03; the client attests before sending
(F-S3-04); a test reaches the requests without an enclave through the openai-go client it embeds (F-S3-07), because a
tinfoil-go `Client` itself cannot be built without a verified attestation (F-S3-05). 7 findings, 2 parked.

### Decision D-S3-01 (parallax decide)

- Question: which Tinfoil SDK requests spec 003 requires (F-S3-03, F-S3-06). Options and scores: plain requests only,
  with whether the preset accepts EHBP-encrypted bodies left as a clarification item 60; both plain and EHBP-encrypted
  requests 52; EHBP-encrypted only 12. Confidence 0.54. Lead 8 (small). Result: plain requests only, EHBP acceptance
  kept as a clarification item.

## S4 tinfoil-go verify (Perimeter connector/tinfoil)

Question: inputs to `connector/tinfoil` `Attest`; what a stub must serve to reach each refusal (verifier error,
errKey); whether this runs in-process with no network.

### Findings

- **F-S4-01** Inputs: `Attest(ctx, h worker.Host, secret, enclave, repo string, base *http.Transport)`
  (connector/tinfoil/attested.go:30). `worker.Host` is a struct of function fields `Dial`, `Secret`, `Configured`
  (connector/worker/serve.go:26-29), so a test can supply all three. `Setup.Open` calls `Attest` with
  `base := netx.Transport(h.Dial)` and secret name `TINFOIL_API_KEY` (connector/tinfoil/tinfoil.go:67-69, 29); a test
  that calls `Attest` directly can pass its own `base`.
- **F-S4-02** The connector's tinfoil-go is github.com/tinfoilsh/tinfoil-go@v0.17.0-rc.3.0.20261022181158-836693177e53
  (connector/tinfoil/go.mod:9), not the v0.16.4 client of S3. Its `verify.Verifier` "opens no connections"
  (verify/verifier.go:5-8) and its built-in verification "performs no I/O", with trust anchors embedded or carried by
  the document (verify/verifier.go:32-36); no non-test file in `verify/` imports net/http (command:
  `grep -rln net/http verify`, no output). `VerifyV3` reads the clock once (verify/verifier.go:141-143).
- **F-S4-03** Each attestation fetch uses a fresh random nonce in the URL
  `https://<enclave>/.well-known/tinfoil-attestation?nonce=<hex>` (attested.go:63-67; tinfoil.go:28), and
  `document.Parse(docBytes, nonce)` binds the document to it (verify/verifier.go:186). **Inference**: a recorded
  genuine document cannot be replayed to pass verification, because its nonce will not match.
- **F-S4-04** Refusal-path table (attested.go at f3cbf08):

  | Refusal (text) | Location | What the test or stub must do | Reachable in-process, no network |
  |---|---|---|---|
  | "Tinfoil API key is not configured" | :31-32 | `Host.Configured` returns false | yes, no stub |
  | "fetch attestation: %w" | :72-74 | the base transport's dial or TLS handshake fails | yes |
  | "attestation returned HTTP %d" | :77-78 | stub answers the attestation path with a non-200 status (base trusts the stub's CA; `Attest` called directly) | yes |
  | read error | :80-83 | stub closes the connection mid-body | yes (**Inference**) |
  | "attestation is too large" | :84-85 | stub serves more than 32 MiB (tinfoil.go:31) | yes |
  | "verify Tinfoil attestation: %w" (verifier error) | :87-89 | stub serves 200 with bytes `VerifyV3` rejects; malformed bytes fail at `document.Parse` as a UsageError (verify/verifier.go:186-189) | yes (F-S4-02) |
  | "invalid attested Tinfoil TLS key" | :91-95 | a document that verifies but has no valid TLS key fingerprint | no: needs a document that verifies (F-S4-03) |
  | "attestation has expired" | :96-99, :111-113 | a verified document whose freshness has passed | no: needs a document that verifies |
  | errKey "TLS key differs from its attestation" | :19, :114-120; retry once :142-158 | a verified pin and an enclave TLS certificate whose public key differs | no: needs a document that verifies |
  | "attested transport refuses another origin" | :128-132 | a `Transport` from a successful `Attest`, then a request to another host | no: needs a successful `Attest` |

  6 of 10 refusals are reachable in-process with a stub; 4 need a document that passes verification.
- **F-S4-05** A failed `Attest` makes `Setup.Open` return the error and no connection instance
  (tinfoil.go:69-73). **Inference**: requests for the `tinfoil` preset are then not served through this connection; how
  the Perimeter reports a failed open to the agent was not read (parked P-04).

S4 result: gap S4, verdict resolved: the refusal-path table (F-S4-04) covers all 10 refusals, 6 reachable in-process
with a stub and 4 marked unreachable without a document that verifies, with the reason (F-S4-03). 5 findings, 1
parked.

### Decision D-S4-01 (parallax decide)

- Question: which attestation refusals spec 003 requires (F-S4-03, F-S4-04). Options and scores: produce the 6
  stub-reachable refusals and record the 4 others as not run with the reason 86; leave attestation refusals out 25;
  require all 10 12. Confidence 0.805. Lead 61. Result: the 6 produced, the 4 recorded as not run.

## S5 MCP go-sdk

Question: how can connector/mcp `Open`, `Session`, pin and `Request.Describe` run in-process; does go-sdk offer an
in-memory or loopback transport; which MCP presets exercise `mcp.scope`, `mcp.token` and pinning?

### Findings

- **F-S5-01** `Open(ctx, setup, c Client)` (connector/mcp/mcp.go:103) calls `connect` (mcp.go:176), which connects with
  github.com/modelcontextprotocol/go-sdk@v1.8.0 (connector/mcp/go.mod:6): `sdk.NewClient(...).Connect(ctx,
  &sdk.StreamableClientTransport{Endpoint: setup.URL, HTTPClient: client, DisableStandaloneSSE: true}, nil)`
  (mcp.go:188-189), then lists the server's tools with `inspect` (pin.go:18-28) and keeps the tools `c.Expose` returns
  (mcp.go:199-200). The upstream connection is always streamable HTTP through `Client.HTTP` (mcp.go:44, 179).
- **F-S5-02** A token needs an https server URL ("an MCP token needs an https server URL", mcp.go:180-183) and is
  placed by `bearer.RoundTrip` per `Placement`: header with prefix, query key, or basic username or password
  (mcp.go:118-135; `Placement` mcp.go:259-264).
- **F-S5-03** go-sdk@v1.8.0 has `NewInMemoryTransports()` (mcp/transport.go:183; `InMemoryTransport` :168).
  **Inference**: it cannot feed `Open`, which always uses `StreamableClientTransport` over `Client.HTTP` (F-S5-01). An
  in-process upstream is instead a go-sdk server (`sdk.NewServer` with `sdk.NewStreamableHTTPHandler`, the pair the
  Perimeter itself uses in `Serve`, mcp.go:160-173) reached through a `Client.HTTP` transport that serves that handler
  over `net.Pipe` or calls it directly.
- **F-S5-04** `Session.Serve(ctx, conn, _, target, gate)` (mcp.go:155-174) serves the agent side on any `net.Conn` with a
  stateless streamable HTTP handler, TLS when the target port is 443 (mcp.go:157-159). Each tool call goes to the gate
  with `facts.Capture((&Request{Tool, Arguments, ReadOnly, Destructive}).Describe(m.setup))` (mcp.go:165); a gate error
  returns a tool result with `IsError` and "blocked by policy: <error>" (mcp.go:166-167); otherwise the call is
  forwarded upstream (mcp.go:169). **Inference**: an agent-side go-sdk client with a streamable HTTP transport over a
  `net.Pipe` to `Serve` reaches this path in-process, as spec 002's harness does for `web.Handler` (F-S2-06).
- **F-S5-05** `Request.Describe` (mcp.go:225-248): action `read.<tool>` when the read-only hint is set, else
  `use.<tool>` (mcp.go:227-230); destructive effects when the destructive hint is set, the tool is not read-only and the
  catalog action declares no effects (mcp.go:238-240); with a preset `mcp` section, `facts.Select(p.scope, args)` fills
  parameters and `facts.Project(scope, p.Grant)` the scope, and a selection error is returned with the facts
  (mcp.go:241-245).
- **F-S5-06** Pinning: the pin comes from the connection config (`Setup.Pin`, json `pin`, mcp.go:33). The Perimeter
  passes `Expose: setup.Pin.Expose` and reports `setup.Pin.Status(...)` as connection details
  (cmd/perimeter/connections/connections.go:359-360, 372). `Approved` exposes a tool only if the instructions equal the
  pinned instructions and the tool's canonical JSON equals the pinned tool's (pin.go:46-56). With no pin the pinned tool
  map is empty (pin.go:35-39), so no tool is approved.
- **F-S5-07** An MCP connection with a `repo` attests its host with `tinfoil.Attest` before opening
  (connections.go:351-357), the same function as S4.
- **F-S5-08** MCP presets at f3cbf08 (command over `connector/catalog/presets/*.json`):

  | Feature | Presets | Count |
  |---|---|---|
  | `catalog.connection.mcp` (MCP connection) | all listed by the command | 179 |
  | `mcp.token` (token placement) | aiera, bigdata_com, contentstudio, cortellis_regulatory_intelligence, daloopa, exa, graphos_tools, hunter, mermaid_chart, pagerduty, razorpay, semrush, sentry, similarweb, unthread, wix | 16 |
  | `mcp.scope` | github_mcp; tinfoil_websearch (also `grant`, `sends`, `observes`; its catalog has no `mcp` connection) | 2 |
  | shipped `pin` | none: the connection configs carry only `url` | 0 |
  | `url` given as the `{url}` template | docuseal, mcp, medidata, mixpanel, pagerduty, paypal, pendo, pylon, ramp, salesforce_mcp, shopify_mcp, typeform, umami, webflow, wordpress_mcp, zoom | 16 |

  Pinning is therefore exercised by a pin the test supplies in the connection config, for any MCP preset (F-S5-06).

S5 result: gap S5, verdict resolved: the preset table is F-S5-08 and the in-process route is F-S5-01 to F-S5-04
(the upstream route is an **Inference**, F-S5-03). 8 findings, 1 parked.

### Decision D-S5-01 (parallax decide)

- Question: which MCP checks spec 003 requires (F-S5-04, F-S5-06, F-S5-08). Options and scores: session gating, token
  placement for the 16 presets, scope selection for the MCP-scope presets, and pinning with a supplied pin 84; the same
  with pinning only against shipped pins (0 ship) 48; session gating only 33. Confidence 0.68. Lead 36. Result: the
  first option.

## S6 Oracle

Question: for each SDK in the v1 set, how to pick calls covering read and write effects, and how the expected operation
ID and effects are derived from the preset.

Method (commands from `perimeter-failclosed`, scripts and outputs in `.scratch/`): `s6-effects.txt` counts each v1
preset's operations by declared effects in the stored f3cbf08 catalog; `s6_match.py` extracts each SDK's (method, path)
pairs from its source (path literals next to the HTTP method), normalizes path parameters to `{}`, adds the SDK's base
path (`/v1` for openai-go, `/client/v4` for cloudflare-go, `/drive/v3` for drive/v3), and looks up preset operations
with the same method and normalized path (outputs `s6-match2.txt`, `s6-match3.txt`).

Budget extension: on 2026-11-28 the user extended this gap's budget beyond rule 4's 10 calls (answer "Extend S6
budget") to derive gitlab's paths and count the google and aws family presets. `s6_family.py` (output
`s6-family3.txt`) does both:

- gitlab: it reads the `route("...")` templates and takes each `withPath(route…)` call's method from the `withMethod`
  in the same `do[...]` call, defaulting to GET.
- google: it uses each generated package's `basePath` host and path plus its `ResolveRelative` template, matched to
  preset operations on the same host. A `{+x}` or `{x*}` parameter spans segments, and any other parameter matches only
  a preset parameter.
- aws: it uses the operation names from each service module's `api_op_<Name>.go` files, matched to preset operation
  IDs.

### Findings

- **F-S6-01** Operations of the v1 presets by declared effects (`s6-effects.txt`); "change" means any of write,
  generate, delete, admin, execute, send, share, publish, pay; no operation lacks effects:

  | Group | Presets | Operations | Read only | Change |
  |---|---|---|---|---|
  | tinfoil | 1 | 13 | 4 | 9 |
  | anthropic | 1 | 386 | 197 | 189 |
  | openai | 1 | 424 | 179 | 245 |
  | cohere | 1 | 45 | 18 | 27 |
  | cloudflare_api | 1 | 3,874 | 1,953 | 1,921 |
  | gitlab | 1 | 2,131 | 891 | 1,240 |
  | customer_io | 1 | 241 | 131 | 110 |
  | google (22 presets) | 22 | 1,382 | 535 | 847 |
  | aws (16 presets) | 16 | 1,374 | 547 | 827 |
  | total | 45 | 9,870 | 4,455 | 5,415 |

- **F-S6-02** SDK endpoints matched to preset operations by method and normalized path (`s6-match3.txt`); "one op"
  counts endpoints that match exactly one preset operation, "several" those that match more than one:

  | SDK (module@version) | SDK endpoints found | Matched | Preset ops covered: read only / change | One op | Several |
  |---|---|---|---|---|---|
  | tinfoil-go via openai-go/v3@v3.42.0 | 74 | 8 | 2 / 6 | 8 | 0 |
  | anthropic-sdk-go@v1.84.0 | 246 | 243 | 176 / 175 | 135 | 108 |
  | openai-go/v3@v3.108.0 | 107 | 107 | 52 / 76 | 90 | 17 |
  | cloudflare-go/v7@v7.15.0 | 2,832 | 2,718 | 1,403 / 1,334 | 2,699 | 19 |
  | cohere-go/v2@v2.20.1 | 16 | 16 | 8 / 8 | 16 | 0 |
  | go-customerio/v3@v3.13.0 | 11 | 10 | 0 / 10 | 10 | 0 |
  | google.golang.org/api@v0.317.0 drive/v3 (google_drive) | 62 | 62 | 29 / 35 | 60 | 2 |
  | aws-sdk-go-v2/service/s3@v1.116.2 (aws_s3), matched by operation name (F-S6-07) | 112 | 108 | 89 / 123 | 4 | 104 |

  The tinfoil row agrees with F-S3-03 (8 operations).
- **F-S6-03** Derivation of the expected result: for an SDK call whose (method, normalized path) matches exactly one
  preset operation, the expected operation ID and effects are that operation's ID and declared `effects` in the preset
  (the same definitions spec 002 stores in `harness/oracle/catalog-f3cbf08.json`). For a call that matches several
  operations (108 for anthropic, 17 openai, 19 cloudflare, 2 drive/v3), the preset tells them apart by other matchers
  (body fields, query or headers); **Inference**: the expected operation for those calls must be chosen from the
  operations' own matcher definitions against the request the SDK actually sent, or the calls are left out.
- **F-S6-04** Picking calls covering read and change effects: from the matched one-op endpoints, take calls whose
  expected operation is read only and calls whose expected operation has a change effect. The counts available per SDK
  are in F-S6-02 (for example cohere 8 read only and 8 change; customer.io has only change operations among its matched
  endpoints, 0 read only). **Inference**: a call sends a request only if the test supplies the arguments the SDK method
  needs; the per-method argument cost was not measured.
- **F-S6-05** gitlab client-go/v2@v2.64.0 builds each request in four steps:
  - It declares a route template through `route("...")`, which registers the template and returns it unchanged as a
    format string (route.go:54; example `routeProjectsIDRepositoryBranchesID = route("projects/%s/repository/branches/%s")`,
    branches.go:25).
  - Each call passes the template to `withPath(route…, args)` and the method to `withMethod(http.Method…)` inside one
    `do[...]` call (branches.go:111-118).
  - The method defaults to GET (request_handler.go:240).
  - The client appends `api/v4/` to the base URL path (gitlab.go:52, 973-974).

  The earlier extractor missed the templates because it looked for `= "..."` string literals.

  Counts from `s6_family.py` (output `s6-family3.txt`):
  - 702 route templates and 1,155 `withPath` calls, giving 1,093 distinct (method, path) endpoints.
  - 997 endpoints match gitlab preset operations by method and normalized path: 868 match one operation and 129 match
    several. They cover 470 read-only and 656 change operations.
  - 96 endpoints match no operation (samples: `DELETE /api/v4/groups/{}/epics/{}`, `GET /api/v4/groups/{}/integrations/telegram`,
    `PUT /api/v4/user/avatar`).

  The several-operation matches come from preset operations that differ only by a format-variant ID suffix (sample:
  `headApiV4ProjectsIdRepositoryFilesFilePath` and `headApiV4ProjectsIdRepositoryFilesFilePath.json.1938f078e6f7` for
  `HEAD /api/v4/projects/{}/repository/files/{}`).
- **F-S6-07** aws service/s3@v1.116.2 names each operation (112 `awsRestxml_serializeOp<Name>` serializers; paths such
  as `/{Key+}?x-id=AbortMultipartUpload` with the bucket in the host, serializers.go:47, 137), and the aws_s3 preset's
  operation IDs use the same names, with a `.virtual_hosted` variant (sample IDs `AbortMultipartUpload`,
  `AbortMultipartUpload.virtual_hosted`). 108 of the 112 SDK operations match preset operation IDs by name; 104 of them
  match two (the path-style operation and its `.virtual_hosted` variant), covering 89 read-only and 123 change
  operations (command: `.scratch/s6_gitlab_aws.py`, output `.scratch/s6-gitlab-aws.txt`). **Inference**: the variant is
  determined by whether the request puts the bucket in the host or in the path, so the expected operation follows from
  the operation name plus the request's addressing style.
- **F-S6-06** Some SDK calls have no preset operation: for tinfoil, `Chat.Completions.List` and
  `POST /v1/responses/compact` (F-S3-03). **Inference**: across the v1 SDKs the unmatched endpoints are
  246-243=3 (anthropic), 2,832-2,718=114 (cloudflare), 11-10=1 (customer.io), 74-8=66 (openai-go v3.42.0 against
  the 13-operation tinfoil preset), 96 (gitlab, F-S6-05), 0 (google family packages that match the preset, F-S6-08)
  and 55 (aws family modules, F-S6-09, which include the 4 aws_s3 operations of F-S6-07): 335 in total. Calls to them
  show what the preset does with a request it does not declare.
- **F-S6-08** google family, 22 presets, google.golang.org/api@v0.317.0 (`s6-family3.txt`). In the table, "endpoints"
  counts the endpoints of the packages that match the preset. The two presets with origin `{origin}` take their host
  from the package `basePath`: bigquery/v2 `https://bigquery.googleapis.com/bigquery/v2/` and firestore/v1
  `https://firestore.googleapis.com/` (`const basePath` in each package's `*-gen.go`):

  | Preset | Ops | Package(s) | Endpoints | One op | Several | Covered read only / change |
  |---|---|---|---|---|---|---|
  | gmail | 91 | gmail/v1 | 73 | 72 | 1 | 30 / 44 |
  | g_suite_admin | 132 | admin/directory/v1 | 125 | 118 | 7 | 47 / 85 |
  | you_tube | 101 | youtube/v3 | 75 | 73 | 2 | 29 / 51 |
  | google_ads | 177 | none | 0 | 0 | 0 | 0 / 0 |
  | google_analytics | 66 | analyticsadmin/v1beta, analyticsdata/v1beta | 37 | 32 | 5 | 34 / 32 |
  | google_big_query | 49 | bigquery/v2 | 41 | 31 | 10 | 22 / 24 |
  | google_books | 51 | books/v1 | 51 | 51 | 0 | 31 / 20 |
  | google_business_profile | 73 | 7 businessprofile/mybusiness* packages | 31 | 25 | 6 | 28 / 23 |
  | google_calendar | 43 | calendar/v3 | 38 | 33 | 5 | 12 / 31 |
  | google_chat | 59 | chat/v1 | 33 | 29 | 4 | 25 / 31 |
  | google_cloud_natural_language | 12 | language/v1, language/v2 | 12 | 12 | 0 | 0 / 12 |
  | google_cloud_storage | 102 | storage/v1 | 85 | 77 | 8 | 33 / 63 |
  | google_contacts | 24 | people/v1 | 23 | 21 | 2 | 11 / 13 |
  | google_docs | 3 | docs/v1 | 3 | 3 | 0 | 1 / 2 |
  | google_drive | 76 | drive/v3 | 62 | 60 | 2 | 29 / 35 |
  | google_firebase_cloud_firestore | 74 | firestore/v1 | 40 | 31 | 9 | 38 / 36 |
  | google_gemini | 151 | none | 0 | 0 | 0 | 0 / 0 |
  | google_perspective | 2 | commentanalyzer/v1alpha1 | 2 | 2 | 0 | 0 / 2 |
  | google_sheets | 21 | sheets/v4 | 17 | 13 | 4 | 7 / 14 |
  | google_slides | 5 | slides/v1 | 5 | 4 | 1 | 3 / 2 |
  | google_tasks | 14 | tasks/v1 | 14 | 14 | 0 | 4 / 10 |
  | google_translate | 56 | translate/v2, translate/v3 | 37 | 29 | 8 | 23 / 33 |

  20 of 22 presets have at least one one-op endpoint, 730 one-op endpoints in total. google_drive agrees with F-S6-02
  (60 one op, 2 several). google_ads (`googleads.googleapis.com`) and google_gemini
  (`generativelanguage.googleapis.com`) have no package in google.golang.org/api@v0.317.0
  (`ls api@v0.317.0/googleads* api@v0.317.0/generativelanguage*`: no such file).
- **F-S6-09** aws family, 16 presets, matched by operation name. Each module is aws-sdk-go-v2/service/<name> at the
  version given by `go mod download -json …@latest` (`s6-aws-dl.txt`), with operations taken from its `api_op_<Name>.go`
  files (`s6-family3.txt`):

  | Preset | Ops | Module | SDK operations | One op | Several | Covered read only / change |
  |---|---|---|---|---|---|---|
  | aws_bedrock | 11 | bedrockruntime@v1.64.2 | 11 | 11 | 0 | 3 / 8 |
  | aws_certificate_manager | 40 | acm@v1.52.2 | 40 | 40 | 0 | 18 / 22 |
  | aws_cognito | 132 | cognitoidentityprovider@v1.80.2 | 153 | 132 | 0 | 42 / 90 |
  | aws_comprehend | 85 | comprehend@v1.50.2 | 85 | 85 | 0 | 34 / 51 |
  | aws_dynamo_db | 58 | dynamodb@v1.74.3 | 62 | 58 | 0 | 27 / 31 |
  | aws_elb | 51 | elasticloadbalancingv2@v1.65.2 | 51 | 51 | 0 | 19 / 32 |
  | aws_iam | 180 | iam@v1.68.2 | 181 | 180 | 0 | 72 / 108 |
  | aws_lambda | 88 | lambda@v1.118.2 | 91 | 88 | 0 | 38 / 50 |
  | aws_rekognition | 75 | rekognition@v1.62.8 | 75 | 75 | 0 | 29 / 46 |
  | aws_s3 | 221 | s3@v1.116.2 | 112 | 4 | 104 | 89 / 123 |
  | aws_ses | 188 | ses@v1.43.2, sesv2@v1.80.2 | 174 | 160 | 14 | 70 / 118 |
  | aws_sns | 42 | sns@v1.48.2 | 42 | 42 | 0 | 17 / 25 |
  | aws_sqs | 23 | sqs@v1.53.2 | 23 | 23 | 0 | 6 / 17 |
  | aws_textract | 25 | textract@v1.51.2 | 38 | 25 | 0 | 10 / 15 |
  | aws_transcribe | 44 | transcribe@v1.68.2 | 45 | 44 | 0 | 19 / 25 |
  | s3 | 111 | s3@v1.116.2 | 112 | 104 | 0 | 44 / 60 |

  16 of 16 presets have at least one one-op operation, 1,122 in total. Module choice was checked (`s6_check.py`):
  - The bedrock control-plane module (bedrock@v1.75.2, 133 operations) matches 0 aws_bedrock IDs, and bedrockruntime
    matches all 11.
  - Classic elasticloadbalancing@v1.42.2 shares 9 names with the preset, and elasticloadbalancingv2 matches all 51.
  - ses and sesv2 together match all 188 aws_ses IDs.

  The s3 preset and aws_s3 are matched against the same 112 s3 operations.

S6 result: gap S6, verdict resolved for 9 of the 9 v1 SDKs. The method and counts are in F-S6-02 and F-S6-05
(gitlab), F-S6-07, F-S6-08 (google family) and F-S6-09 (aws family). google_ads and google_gemini have no
google.golang.org/api package (F-S6-08). 9 findings, 1 parked.

### Decisions D-S6-01 and D-S6-02 (parallax decide)

- D-S6-01 Question: gitlab is in the v1 set (D-S1-01) but its request paths could not be extracted (F-S6-05); what is
  its scope? Options and scores: keep it in the v1 set with its calls recorded as not judged with the reason, the open
  question kept in [NEEDS CLARIFICATION] 80; remove it from the v1 set 45; keep it and require route derivation before
  implementation with no not-judged fallback 25. Confidence 0.675. Lead 35. Result: keep, recorded as not judged. Superseded after the budget extension: gitlab's paths are now derived
  (F-S6-05), so gitlab stays in the v1 set and its calls are judged like the other SDKs'. The not-judged fallback no
  longer applies.
- D-S6-02 Question: the google and aws families were counted through one preset each (google_drive, aws_s3), the other
  21 google and 15 aws presets not counted; how should the success criteria treat them? Options and scores: require the
  other family presets to be counted and add a criterion that every family preset with a matched endpoint has a judged
  call 78; leave the family counts out and add a clarification item 45; use the representative counts and state the
  rest are not counted 35. Confidence 0.665. Lead 33. Result: the first option. Applied: all 38 family presets are now
  counted (F-S6-08, F-S6-09).

Scope choices per gap: S1 D-S1-01; S2 D-S2-01; S3 D-S3-01; S4 D-S4-01; S5 D-S5-01; S6 D-S6-01 (superseded) and
D-S6-02.

## Stage 1 exit

Six sections written (S1-S6), 42 findings (F-S1-01..06, F-S2-01..07, F-S3-01..07, F-S4-01..05, F-S5-01..08,
F-S6-01..09), 6 parked items below.

## Parked

- P-06 (from S6) Whether google_gemini should be covered through google.golang.org/genai (a separate module, v1.79.1 is
  in the module cache) and google_ads through any vendor Go client; neither is in the v1 set (F-S6-08). Does not block
  S6.
- P-05 (from S5) How tinfoil_websearch's `mcp` section is served without an `mcp` connection (which connection type
  carries it). Does not block S5.
- P-04 (from S4) How the Perimeter reports a failed `tinfoil` connection open to an agent request (refusal text,
  facts recorded). Does not block S4.
- P-02 (from S3) Whether the Perimeter's `tinfoil` connection accepts EHBP-sealed requests from a tinfoil-go client, or
  only plain requests. Does not block S3.
- P-03 (from S3) Whether a stub can serve an attestation document that tinfoil-go's verifier accepts (it checks
  hardware-signed measurements). Does not block S3.
- P-01 (from S2) How each v1 SDK reacts to the 403 the gate returns: retries, error type, whether it sends a second
  request. Does not block S2; relevant to planning.
