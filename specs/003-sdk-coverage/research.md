# Research: 003 SDK coverage

Phase 0 of the plan. Findings F-S*-* are in `D:\Projects\tinfoil\sdk-coverage-research.md`; decisions in
`decisions.md`. Technical Context has no NEEDS CLARIFICATION item.

## R-01 Module and workspace layout

- Decision: three new modules: `sdkcore` (shared, no SDK requirement), `sdkharness` (vendor SDKs, attestation,
  MCP), `sdktinfoil` (Tinfoil SDK requests with openai-go v3.42.0). A new script writes two uncommitted workspace
  files under `.scratch/` with absolute paths (the root .gitignore is read-only): `.scratch/go.work.003` (sdkcore,
  sdkharness, harness, Perimeter modules) and `.scratch/go.work.003-tinfoil` (sdkcore, sdktinfoil, harness, Perimeter
  modules). The Tinfoil workspace omits connector/tinfoil, connector/mcp and cmd/perimeter, whose tinfoil-go
  v0.17.0-rc.3 requires openai-go v3.80.0, and sdkcore imports harness/oracle but not harness/matchcheck (D-AN-01).
- Rationale: spec 002's files and build list stay unchanged (D-PL-01); openai-go/v3 is needed at two versions
  (D-PL-05).
- Alternatives considered: packages in the harness module; one new module in the existing go.work; one openai-go
  version for both (D-PL-01, D-PL-05).

## R-02 Invocation and output

- Decision: `sdkcheck run --perimeter <checkout> --out <dir>` and `sdkcheck-tinfoil run --perimeter <checkout> --out
  <dir>`; with the `--out` of a `failclosed run`, all files share one folder (contracts/cli.md).
- Rationale: `failclosed` is read-only (D-PL-02); spec 003 has its own records and schema (D-CL-03).
- Alternatives considered: a wrapper script; extending `failclosed run` (D-PL-02).

## R-03 SDK versions and client options

- Decision: the versions the research counted (D-CL-04), each SDK given a custom `http.Client` and a base URL equal to
  the preset origin through the options F-S1-02 lists; google.golang.org/genai v1.79.1 through
  `ClientConfig.HTTPClient` and `HTTPOptions.BaseURL` (D-SP-02); AWS through `aws.Config.HTTPClient` and
  `BaseEndpoint` (F-S1-02).
- Rationale: counts in the success criteria are tied to these versions (FR-020).
- Alternatives considered: latest versions; pinned plus latest comparison (D-CL-04).

## R-04 Capture path

- Decision: each SDK's `http.Client` dials through a function that opens a `net.Pipe`, runs `web.Handler.Serve` on the
  other end with the dialed host:port as target and a gate that records the facts and refuses, and trusts the
  per-run CA (F-S2-01, F-S2-02, F-S2-07); the Setup comes from `web.Parse(config, definition, options, slots)`
  (F-S2-04), as spec 002's `harness/matchcheck/conn.go` does (F-S2-06).
- Rationale: the Perimeter's own path with no socket (D-PL-03).
- Alternatives considered: a loopback TLS listener; a RoundTripper calling spec 002's `Send` (D-PL-03).

## R-05 Connection configs

- Decision: each preset is run with its shipped connection config; where that config serves none of the SDK's hosts,
  a test-supplied config for the same preset that serves the SDK's host is used as well, and the result says which
  config produced it (D-CL-01). Known cases from spec 002: tinfoil (inference.tinfoil.sh) and aws_s3
  (s3-external-1.amazonaws.com) (`RESULTS.md`, not_run by reason).
- Rationale: reaches matching through the real host check (F-S2-02) while keeping the shipped-config outcome visible.
- Alternatives considered: not judged; bypassing the host check (D-CL-01).

## R-06 Credential variants

- Decision: every SDK request is run twice: with a placeholder function that returns "" and a key the connection does
  not recognize (no slot prefix), and with the connection's credential placeholder (F-S2-05, D-S2-01).
- Rationale: FR-006.
- Alternatives considered: one variant only (D-S2-01).

## R-07 Expected operations and sampling

- Decision: the expected operation is the stored f3cbf08 catalog's operation with the same method and normalized path
  when exactly one matches (F-S6-03); for AWS, the operation with the SDK's operation name and the request's addressing
  variant (F-S6-07, F-S6-09); several matches use the operations' other matchers, else not judged with the reason
  (FR-003). For the sampled SDKs (D-CL-02), the sample is chosen deterministically: per SDK, and per family preset with a
  one-operation endpoint, the read-only and the change-effect endpoint with the lowest operation ID, or the one present
  when the preset has only one effect class (D-AN-01, finding C1).
- Rationale: one stored oracle shared with spec 002 (D-PL-04); a deterministic sample keeps runs reproducible (D-PL-08)
  (constitution III).
- Alternatives considered: deriving expectations from the SDK's own documentation (not a Perimeter citation,
  constitution I).

## R-08 Call tables

- Decision: a generator (`sdkcore/cmd/sdkcalls`) reads the pinned SDK source text and writes one committed call table
  per SDK (endpoint, SDK source file:line, SDK method), using the extraction rules of the research scripts
  (F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02); a hand-written argument builder per SDK fills required parameters with
  fixed placeholder values; a call the builder cannot fill is recorded not run with the reason.
- Rationale: traceability of each call to its SDK source at this scale (D-PL-07).
- Alternatives considered: hand-written call sites; run-time reflection (D-PL-07).

## R-09 First request and further requests

- Decision: the capture transport numbers the requests of each SDK call; the first is judged, and the count of further
  requests is recorded (D-SP-06).
- Rationale: results do not depend on unread SDK retry behaviour (parked P-01).
- Alternatives considered: judging every request; not recording further requests (D-SP-06).

## R-10 Tinfoil SDK requests

- Decision: openai-go v3.42.0 (the client tinfoil-go@v0.16.4 embeds) with `option.WithHTTPClient` and base URL
  `https://inference.tinfoil.sh/v1/`, plain requests only (F-S3-02, F-S3-07, D-SP-04).
- Rationale: a tinfoil-go `Client` cannot be built without a verified attestation (F-S3-05).
- Alternatives considered: EHBP-encrypted requests (D-SP-04).

## R-11 Attestation refusals

- Decision: `Attest(ctx, worker.Host{Dial, Secret, Configured}, secret, enclave, repo, base)` is called directly with a
  base transport whose dial reaches an in-process stub over `net.Pipe` and trusts the stub's CA (F-S4-01); the stub
  serves each of the 6 reachable refusals (F-S4-04); a result passes when the error text matches the expected text and
  no connection instance is returned (D-SP-05, F-S4-05); the 4 others are recorded not run with the reason (F-S4-03).
- Rationale: the connector's verifier opens no connections (F-S4-02).
- Alternatives considered: any error passes; unjudged (D-SP-05).

## R-12 MCP checks

- Decision: upstream is a go-sdk v1.8.0 server with `NewStreamableHTTPHandler` reached through the `Client.HTTP`
  transport over `net.Pipe` (F-S5-03); the agent side is a go-sdk client with a streamable HTTP transport over
  `net.Pipe` to `Session.Serve` (F-S5-04). Token placement is read from the upstream request (F-S5-02); scope selection
  for github_mcp, tinfoil_websearch reported not covered (F-S5-05, D-SP-03); pinning with a supplied pin in the
  connection config (F-S5-06).
- Rationale: `Open` always uses `StreamableClientTransport` over `Client.HTTP`, so in-memory transports cannot feed it
  (F-S5-03).
- Alternatives considered: go-sdk in-memory transports (F-S5-03).

## R-13 Build-list drift

- Decision: each run compares its build list (`go list -m all` under its workspace file) with the Perimeter's own for
  the modules the Perimeter requires, writes every difference into the summary, and reports a difference on the
  capture, matching, attestation or MCP path as drift (D-PL-06).
- Rationale: constitution III.
- Alternatives considered: failing the build; no check (D-PL-06).
