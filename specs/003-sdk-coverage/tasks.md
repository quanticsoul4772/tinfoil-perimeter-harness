# Tasks: SDK Coverage for the Perimeter Fail-Closed Harness

**Input**: Design documents from `specs/003-sdk-coverage/` (plan.md, spec.md, research.md, data-model.md,
contracts/, quickstart.md)

**Tests**: included. The workspace rules require test first for any code change (CLAUDE.md): each test task is
written and seen failing before its implementation task.

**Organization**: by user story (US1 P1 SDK traffic, US2 P2 attestation refusals, US3 P3 MCP checks).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: US1, US2 or US3

## Path Conventions

Three new modules at the repository root (plan.md Project Structure): `sdkcore/`, `sdkharness/`, `sdktinfoil/`.
Go commands use the environment in `README.md` with `GOWORK` set to `.scratch/go.work.003` (sdkcore, sdkharness) or
`.scratch/go.work.003-tinfoil` (sdktinfoil).

## Phase 1: Setup (Shared Infrastructure)

- [ ] T001 Write `scripts/make-go-work-003.sh <perimeter-checkout>`: writes `.scratch/go.work.003` (go 1.27.3; use
  sdkcore, sdkharness, harness, and the checkout's root, connector/web, connector/slots, connector/credential,
  connector/tinfoil, connector/mcp, cmd/perimeter modules) and `.scratch/go.work.003-tinfoil` (go 1.27.3; use sdkcore,
  sdktinfoil, harness, and only the checkout's root, connector/web, connector/slots and connector/credential modules,
  because connector/tinfoil and cmd/perimeter require tinfoil-go v0.17.0-rc.3, which requires openai-go v3.80.0), all
  paths absolute (research.md R-01; D-PL-01, D-PL-05, D-AN-01)
- [ ] T002 [P] Create `sdkcore/go.mod` (module perimeter-failclosed/sdkcore, go 1.27.3, no SDK requirement; D-PL-05)
- [ ] T003 [P] Create `sdkharness/go.mod` (module perimeter-failclosed/sdkharness) requiring sdkcore and exactly these
  versions (FR-020, D-CL-04): github.com/anthropics/anthropic-sdk-go v1.84.0, github.com/openai/openai-go/v3 v3.108.0,
  github.com/cloudflare/cloudflare-go/v7 v7.15.0, github.com/cohere-ai/cohere-go/v2 v2.20.1,
  gitlab.com/gitlab-org/api/client-go/v2 v2.64.0, github.com/customerio/go-customerio/v3 v3.13.0,
  google.golang.org/api v0.317.0, google.golang.org/genai v1.79.1, github.com/aws/aws-sdk-go-v2 service modules at the
  F-S6-09 versions (bedrockruntime v1.64.2, acm v1.52.2, cognitoidentityprovider v1.80.2, comprehend v1.50.2, dynamodb
  v1.74.3, elasticloadbalancingv2 v1.65.2, iam v1.68.2, lambda v1.118.2, rekognition v1.62.8, s3 v1.116.2, ses v1.43.2,
  sesv2 v1.80.2, sns v1.48.2, sqs v1.53.2, textract v1.51.2, transcribe v1.68.2), github.com/modelcontextprotocol/go-sdk
  v1.8.0
- [ ] T004 [P] Create `sdktinfoil/go.mod` (module perimeter-failclosed/sdktinfoil) requiring sdkcore and
  github.com/openai/openai-go/v3 v3.42.0 (F-S3-02, D-PL-05), and `sdktinfoil/buildlist_test.go` asserting that
  `go list -m github.com/openai/openai-go/v3` under `.scratch/go.work.003-tinfoil` reports v3.42.0 (D-AN-01)

**Checkpoint**: `go build ./sdkcore/...` succeeds under `.scratch/go.work.003`.

## Phase 2: Foundational (Blocking Prerequisites, sdkcore)

- [ ] T005 Write `sdkcore/capture/capture_test.go`: a dial to host:port runs `web.Handler.Serve` on the other end of a
  `net.Pipe` with that target (F-S2-01, F-S2-02); the gate records the facts and refuses with 403; the client trusts
  the per-run CA; requests within one call are numbered, counting every request after the first on any connection the
  call opens (FR-016, FR-023); a dial to an address the run does not serve is recorded (SC-008)
- [ ] T006 Implement `sdkcore/capture/capture.go` to pass T005; sdkcore imports from spec 002 only `harness/oracle`
  (not `harness/matchcheck`, which imports cmd/perimeter) and re-implements the connection setup of
  `harness/matchcheck/conn.go` (D-PL-03, D-PL-04, D-AN-01)
- [ ] T007 [P] Write `sdkcore/connconfig/connconfig_test.go`: the shipped connection config of a preset is loaded; when
  it serves none of the SDK's hosts, a test-supplied config for the same preset serving the SDK's host is produced and
  marked `test-supplied` (FR-017, D-CL-01); cases tinfoil (inference.tinfoil.sh) and aws_s3
  (s3-external-1.amazonaws.com)
- [ ] T008 [P] Implement `sdkcore/connconfig/connconfig.go` to pass T007
- [ ] T009 [P] Write `sdkcore/expect/expect_test.go`: expected operation and effects from the stored f3cbf08 catalog
  (`harness/oracle/catalog-f3cbf08.json`) by method and normalized path when exactly one operation matches; AWS by
  operation name plus addressing variant (`.virtual_hosted`); several matches resolved by the operations' other
  matchers, else `not_judged` with the reason (FR-003, F-S6-03, F-S6-07, F-S6-09)
- [ ] T010 [P] Implement `sdkcore/expect/expect.go` to pass T009
- [ ] T011 [P] Write `sdkcore/calltable/calltable_test.go`: a call-table row has sdk_module, sdk_version, endpoint,
  source (SDK file:line), sdk_method, preset, match (`one`, `several`, `none`) and send (`full`, `sample`, `unmatched`)
  (data-model.md Call table row); the sample rule picks, per SDK and per family preset with a one-operation endpoint, the
  read-only and the change-effect endpoint with the lowest operation ID, or the one present when the preset has only
  one effect class (FR-004, FR-015, FR-018, D-PL-08, D-AN-01)
- [ ] T012 [P] Implement `sdkcore/calltable/calltable.go` and `sdkcore/calltable/sample.go` to pass T011
- [ ] T013 [P] Write `sdkcore/record/record_test.go`: records validate against
  `specs/003-sdk-coverage/contracts/sdk-result-record.schema.json` (outcome one of pass, fail, not_judged, not_run,
  not_covered; reason required for not_judged, not_run, not_covered; SDK records require sdk_module, sdk_version,
  sdk_method, source, preset, credential_variant, connection_config, observed, further_requests); sdk_version must
  equal the pinned version (SC-015); a call not run under FR-021 carries a reason (SC-016); the summary counts outcomes
  per group and per SDK or preset, the count of FR-021 not-run calls per SDK (SC-016), the dials to addresses the run
  does not serve (SC-008), and the commit and mismatch line (FR-007, FR-019, FR-021)
- [ ] T014 [P] Implement `sdkcore/record/writer.go` and `sdkcore/record/summary.go` to pass T013, writing
  `<out>/sdk-results.jsonl` and `<out>/sdk-summary.md` (or the `tinfoil-sdk-` pair) and never writing spec 002's files
  (FR-019, D-CL-03)
- [ ] T015 [P] Write `sdkcore/drift/drift_test.go`: given the Perimeter's build list and the run's build list, every
  difference is listed and a difference in a module on the capture, matching, attestation or MCP path is marked drift
  (FR-022, SC-017)
- [ ] T016 [P] Implement `sdkcore/drift/drift.go` to pass T015 (build lists from `go list -m all` under each workspace
  file; D-PL-06)
- [ ] T017 Write `sdkcore/cmd/sdkcalls/sdkcalls_test.go`: on fixture snippets of each SDK's source pattern (stainless
  `path :=`, cohere `baseURL+`, gitlab `route(...)`+`withMethod`, google `ResolveRelative`+`http.NewRequest`, genai
  `InternalFormatMap`+`sendRequest`, aws `api_op_<Name>.go`, customer.io literals), the generator emits the endpoint,
  file:line and method (research.md R-08; F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02); and a fixed known-call set,
  `sdkcore/cmd/sdkcalls/testdata/known_calls.json`, of real calls from each pinned SDK (method, path or AWS operation
  name, source file:line), at least 3 per SDK: a plain path, a path parameter and a change-effect method, plus a genai
  whole-resource-name parameter and an s3 virtual-hosted call, that the generator must reproduce exactly (FR-024,
  SC-018, D-CK-02, D-CL-06)
- [ ] T018 Implement `sdkcore/cmd/sdkcalls/main.go` to pass T017; it reads the pinned SDK source from the module cache
  and writes one call table per SDK, classifying each row `one`, `several` or `none` against the stored catalog (FR-005,
  D-PL-07)

**Checkpoint**: `go test ./sdkcore/...` passes.

## Phase 3: User Story 1 - Real SDK traffic through the presets (Priority: P1) MVP

**Goal**: every v1 SDK's requests reach the Perimeter's matching, expected and observed operations recorded.

**Independent Test**: run both commands with `--groups sdk`; SC-001, SC-002, SC-003, SC-004, SC-009, SC-010, SC-012,
SC-013, SC-015, SC-016 read from the summaries.

### Tinfoil SDK first (D-S0-01)

- [ ] T019 [US1] Generate `sdktinfoil/calls/calltable.json` with sdkcalls from openai-go v3.42.0 against the tinfoil
  preset (research estimates: 8 one-operation endpoints, 66 with no operation; F-S3-03, F-S6-06, D-CK-02)
- [ ] T020 [US1] Write `sdktinfoil/calls/args_test.go`: every call-table row gets arguments or a not-run reason
  (FR-021); base URL `https://inference.tinfoil.sh/v1/`, `option.WithHTTPClient` with the capture client, plain
  requests only (F-S3-07, D-SP-04)
- [ ] T021 [US1] Implement `sdktinfoil/calls/args.go` to pass T020
- [ ] T022 [US1] Write `sdktinfoil/cmd/sdkcheck-tinfoil/main_test.go`: `run --perimeter --out` writes
  `tinfoil-sdk-results.jsonl` and `tinfoil-sdk-summary.md`; each request runs with credential variants `unrecognized`
  and `placeholder` (FR-006, F-S2-05); the shipped config result and the test-supplied config result are both recorded
  (FR-017); the first request is judged and further requests counted (FR-016); the tinfoil operations without a call in the
  generated call table (research estimate 5) are reported not covered (FR-002); the summary has the commit and mismatch line and the build-list differences with
  drift marked (FR-022, constitution III); exit status per contracts/cli.md
- [ ] T023 [US1] Implement `sdktinfoil/cmd/sdkcheck-tinfoil/main.go` to pass T022

### Vendor SDKs

- [ ] T024 [US1] Generate the call tables `sdkharness/sdk/<name>/calltable.json` for anthropic, openai, cloudflare,
  cohere, gitlab, customerio, googleapi (the google family presets with a package; research estimate 20), genai (google_gemini) and aws
  (the 16 aws family presets) with sdkcalls (F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02)
- [ ] T025 [P] [US1] anthropic: write `sdkharness/sdk/anthropic/args_test.go` (every row gets arguments or a not-run
  reason; base URL and HTTP client options per F-S1-02), then `sdkharness/sdk/anthropic/args.go`
- [ ] T026 [P] [US1] openai: write `sdkharness/sdk/openai/args_test.go`, then `sdkharness/sdk/openai/args.go`
- [ ] T027 [P] [US1] cloudflare: write `sdkharness/sdk/cloudflare/args_test.go`, then `sdkharness/sdk/cloudflare/args.go`
  (sampled SDK, FR-018)
- [ ] T028 [P] [US1] cohere: write `sdkharness/sdk/cohere/args_test.go`, then `sdkharness/sdk/cohere/args.go`
- [ ] T029 [P] [US1] gitlab: write `sdkharness/sdk/gitlab/args_test.go`, then `sdkharness/sdk/gitlab/args.go` (sampled
  SDK, FR-018)
- [ ] T030 [P] [US1] customer.io: write `sdkharness/sdk/customerio/args_test.go`, then
  `sdkharness/sdk/customerio/args.go`
- [ ] T031 [P] [US1] Google API: write `sdkharness/sdk/googleapi/args_test.go`, then `sdkharness/sdk/googleapi/args.go`
  (`option.WithHTTPClient`, `option.WithEndpoint`; sampled per preset, FR-018)
- [ ] T032 [P] [US1] Google GenAI: write `sdkharness/sdk/genai/args_test.go`, then `sdkharness/sdk/genai/args.go`
  (`ClientConfig.HTTPClient`, `HTTPOptions.BaseURL`; D-SP-02)
- [ ] T033 [P] [US1] AWS: write `sdkharness/sdk/aws/args_test.go`, then `sdkharness/sdk/aws/args.go`
  (`aws.Config.HTTPClient`, `BaseEndpoint`; path-style and virtual-hosted s3 requests; sampled per preset, FR-018)
- [ ] T034 [US1] Write `sdkharness/sdk/run_test.go`: the sdk group sends every `full` and `unmatched` row and the
  `sample` rows (FR-001, FR-005, FR-018), with both credential variants (FR-006) and the config rule (FR-017); judges
  the first request (FR-016); google_ads reported not covered (FR-014); each family preset with a one-operation
  endpoint has at least one judged call (FR-015); each SDK with both effect classes has one judged call of each
  (FR-004)
- [ ] T035 [US1] Implement `sdkharness/sdk/run.go` to pass T034
- [ ] T036 [US1] Write `sdkharness/cmd/sdkcheck/main_test.go` for `run --perimeter --out --groups` (contracts/cli.md:
  files `sdk-results.jsonl`, `sdk-summary.md`; exit 0, 1 or 2; a commit mismatch and drift give 1; FR-022), then
  implement `sdkharness/cmd/sdkcheck/main.go`

**Checkpoint**: quickstart scenarios 1 and 2.

## Phase 4: User Story 2 - Tinfoil attestation refusals (Priority: P2)

**Goal**: the 6 stub-reachable refusals produced and judged; 4 recorded not run.

**Independent Test**: `sdkcheck run --groups attestation`; SC-005.

- [ ] T037 [US2] Write `sdkharness/attest/attest_test.go`: `Attest` called directly with a `worker.Host{Dial, Secret,
  Configured}` and a base transport dialing an in-process stub over `net.Pipe` that trusts the stub's CA (F-S4-01); one
  case per stub-reachable refusal of F-S4-04 (key not configured; dial or handshake failure; non-200; broken read;
  more than 32 MiB; bytes `VerifyV3` rejects); pass only when the error text contains the expected fragment (fixed text
  up to the first format verb, or the stub's read error) and no connection instance is returned, the fragment recorded
  (FR-008, D-SP-05, D-CK-01); the 4 refusals needing a verified document recorded not run with the reason (FR-009,
  F-S4-03)
- [ ] T038 [US2] Implement `sdkharness/attest/attest.go` and `sdkharness/attest/stub.go` to pass T037
- [ ] T039 [US2] Add the attestation group to `sdkharness/cmd/sdkcheck/main.go` (`--groups attestation`) with a test
  case in `sdkharness/cmd/sdkcheck/main_test.go`

**Checkpoint**: quickstart scenario 3.

## Phase 5: User Story 3 - MCP session checks (Priority: P3)

**Goal**: gating, token placement, scope selection and pinning checked.

**Independent Test**: `sdkcheck run --groups mcp`; SC-006, SC-007, SC-011.

- [ ] T040 [US3] Write `sdkharness/mcpcheck/session_test.go`: an agent-side go-sdk client over `net.Pipe` to
  `Session.Serve`, upstream a go-sdk server with `NewStreamableHTTPHandler` reached through `Client.HTTP` over
  `net.Pipe` (F-S5-03, F-S5-04); facts carry `read.<tool>` or `use.<tool>` and the hint-implied effects (F-S5-05); a
  gate refusal returns `IsError` with "blocked by policy: <error>" (FR-010)
- [ ] T041 [US3] Implement `sdkharness/mcpcheck/session.go` to pass T040
- [ ] T042 [P] [US3] Write `sdkharness/mcpcheck/token_test.go`: for each of the 16 presets with `mcp.token` (F-S5-08)
  the upstream request carries the token where `Placement` puts it (header with prefix, query key, basic username or
  password; https server URL required; F-S5-02, FR-011), then implement `sdkharness/mcpcheck/token.go`
- [ ] T043 [P] [US3] Write `sdkharness/mcpcheck/scope_test.go`: github_mcp scope selection through `facts.Select` and
  `facts.Project`, a selection error returned with the facts (F-S5-05); tinfoil_websearch recorded `not_covered` with
  the reason "its catalog has no MCP connection" (FR-012, D-SP-03), then implement `sdkharness/mcpcheck/scope.go`
- [ ] T044 [P] [US3] Write `sdkharness/mcpcheck/pin_test.go`: with a supplied pin in the connection config, an
  unchanged tool is exposed; a changed tool and changed instructions are not; no pin exposes no tool (FR-013, F-S5-06),
  then implement `sdkharness/mcpcheck/pin.go`
- [ ] T045 [US3] Add the mcp group to `sdkharness/cmd/sdkcheck/main.go` (`--groups mcp`) with a test case in
  `sdkharness/cmd/sdkcheck/main_test.go`

**Checkpoint**: quickstart scenario 4.

## Phase 6: Polish & Cross-Cutting Concerns

- [ ] T046 Run `failclosed run` into one `--out`, record the sha256 of its `results.jsonl`, `summary.md` and of
  `specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json`, then run `sdkcheck run` and
  `sdkcheck-tinfoil run` with the same `--out` and compare the hashes again (SC-014); validate every spec 003 record against the schema; write the command outputs to `.scratch/` and the counts to
  `specs/003-sdk-coverage/status.md` (append)
- [ ] T047 Record per success criterion SC-001 to SC-018 the measured count or pass/fail with its evidence in
  `specs/003-sdk-coverage/status.md` (append)

## Dependencies & Execution Order

### Phase Dependencies

- Setup (T001-T004) → Foundational (T005-T018) → US1 (T019-T036) → US2 (T037-T039) → US3 (T040-T045) → Polish
  (T046-T047). US2 and US3 depend only on Foundational and T036 (the command) and can run after it in any order.

### User Story Dependencies

- US1 is the MVP. US2 and US3 add groups to the `sdkcheck` command written in T036.

### Within Each User Story

- Each test task is written and seen failing before its implementation task (CLAUDE.md, test first).
- Call tables (T019, T024) before argument builders; builders before the group runner; runner before the command.

### Parallel Opportunities

- T002-T004; T007-T016 in pairs (each test with its implementation); T025-T033 (one SDK each); T042-T044.

## Parallel Example: User Story 1

```text
T025 anthropic, T026 openai, T027 cloudflare, T028 cohere, T029 gitlab, T030 customer.io, T031 Google API,
T032 Google GenAI, T033 AWS: separate packages under sdkharness/sdk/, no shared files.
```

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Phase 1 and Phase 2.
2. Tinfoil SDK (T019-T023), then the vendor SDKs (T024-T036).
3. Stop and validate quickstart scenarios 1 and 2.

### Incremental Delivery

US1 → US2 (attestation) → US3 (MCP), each adding one group to `sdkcheck` and one quickstart scenario.

## Requirement Coverage

| Requirement | Tasks |
|---|---|
| FR-001 | T005, T006, T024-T035 |
| FR-002 | T019-T023 |
| FR-003 | T009, T010 |
| FR-004 | T011, T012, T034, T035 |
| FR-005 | T017, T018, T034, T035 |
| FR-006 | T022, T023, T034, T035 |
| FR-007 | T013, T014 |
| FR-008 | T037, T038 |
| FR-009 | T037, T038 |
| FR-010 | T040, T041 |
| FR-011 | T042 |
| FR-012 | T043 |
| FR-013 | T044 |
| FR-014 | T034, T035 |
| FR-015 | T011, T012, T034, T035 |
| FR-016 | T005, T006, T022, T034 |
| FR-017 | T007, T008, T022, T034 |
| FR-018 | T011, T012, T027, T029, T031, T033, T034 |
| FR-019 | T013, T014, T046 |
| FR-020 | T003, T004, T013 |
| FR-021 | T013, T020, T025-T033 |
| FR-022 | T015, T016, T022, T036 |
| FR-023 | T005, T006 |
| FR-024 | T017, T018 |

| Success criterion | Measured in |
|---|---|
| SC-001 to SC-004, SC-009, SC-010, SC-012, SC-013, SC-015, SC-016 | T046, T047 (summaries of T023, T036) |
| SC-005 | T047 (T039) |
| SC-006, SC-007, SC-011 | T047 (T045) |
| SC-008 | T005 (unserved dial recorded), T047 |
| SC-014 | T046 |
| SC-017 | T015, T047 |
| SC-018 | T017, T047 |

## Notes

- [P] tasks touch different files with no dependency on an incomplete task.
- Spec 002's files are never edited; spec 003 code imports spec 002's exported APIs only (D-PL-04).
