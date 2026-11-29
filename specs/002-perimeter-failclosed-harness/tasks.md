# Tasks: Perimeter Fail-Closed Harness

**Input**: Design documents from `specs/002-perimeter-failclosed-harness/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md
**Tests**: Test-first tasks only for the four components whose errors would silently turn a failure into a pass or miss a credential: oracle loader, verdict mapping, report writer, credential detector (decisions.md D-P6-01). Each test task is written to fail before its component exists.
**Organization**: Tasks are grouped by user story; each story's results can be read from a full run on their own once Phase 2 is done.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1-US4 from spec.md

## Path Conventions

Harness module in `harness/`; environment files in `container/` and `scripts/` (plan.md Project Structure).

## Phase 1: Setup (Shared Infrastructure)

- [X] T001 Build check: create `container/Dockerfile` (FROM `docker.io/library/golang:1.27.3-alpine@sha256:f2c872bcee949b7be9c490efd02b48a8a2fbf947cdf533f1c58525ec9d8170fd`), `scripts/make-go-work.sh` (writes an uncommitted `go.work` using `harness/` and the checkout's root, `connector/web`, `connector/slots`, `connector/credential` and `cmd/perimeter` modules, with overriding replaces in `go.work` if they conflict), `harness/go.mod` (go 1.27.3) and `harness/internal/buildcheck/buildcheck.go` importing `connector/web`, `connector/catalog`, `core/facts`, `cmd/perimeter/config` and `cmd/perimeter/connections`; build it and the Perimeter binary (into the run's output directory) in the container. If either build fails, stop implementation and revisit plan research.md R-01
- [X] T002 Create the CLI in `harness/cmd/failclosed/main.go` with `run --perimeter <dir> [--slow] [--out <dir>]`, `inventory` and `fetch-vendor-specs`, and exit status per contracts/cli.md: 0 when every expectation that ran passed (outcome `pass` or `reported`) and every not_run result is one of the named allowed kinds (P-01 operations, the slow-group timeout without `--slow`, the two SC-022 allowances); 1 on any failure or other not_run; 2 when the run could not start
- [X] T003 [P] Extract the shipped catalog at f3cbf08 into `harness/oracle/catalog-f3cbf08.json` with `harness/oracle/extract/main.go` (192 presets, 64,790 HTTP and GraphQL operations; decisions.md D-P5-03)

## Phase 2: Foundational (Blocking Prerequisites)

**CRITICAL**: no user story work begins until this phase is complete.

- [X] T004 [P] Write failing tests in `harness/oracle/loader_test.go`: a row whose finding ID is not in the research file is refused; `case`, `group` and `open_question` values outside data-model.md's lists are refused
- [X] T005 Implement the oracle loader in `harness/oracle/loader.go`, enforcing data-model.md verbatim: finding_id "MUST exist in the research file: the oracle loader reads the research file's finding IDs and refuses a row whose ID is not among them"; `group` is `default` or `slow`; `open_question` is Q-G1-1..6 or Q-G3-1; rows are never generated from observed output
- [X] T006 [P] Write failing tests in `harness/report/verdict_test.go`: `not_run` gives outcome `not_run` and needs a `reason`; on a conforming case `matched_other`, `refused` and `unknown` give outcome `fail`, or `reported` when the row has an `open_question` label; `not_matched` passes on `matched_other`, `unknown` or `refused` and fails on `matched_self`
- [X] T007 Implement verdict mapping and outcome computation (`pass`, `fail`, `not_run`, `reported`) in `harness/report/verdict.go` (data-model.md Verdict and Outcome)
- [X] T008 [P] Write failing tests in `harness/report/writer_test.go`: every record validates against `contracts/result-record.schema.json`; 100% carry `preset`, `operation_id`, `finding_id`, `expected`, `observed`; no record or summary contains a synthetic credential value
- [X] T009 Implement `harness/report/writer.go`: `results.jsonl` (required fields "the five FR-016 fields `preset`, `operation_id`, `finding_id`, `expected`, `observed` (SC-017), plus `outcome`, `group` and `perimeter_commit`") and `summary.md` with counts of pass, fail, reported and not_run per finding ID, and header lines for expectations commit, Perimeter commit, mismatch, groups run, duration, CPU count and the three SC-002 counts (FR-016, SC-002, SC-017, SC-020)
- [X] T010 Implement `harness/report/commit.go`: read the checkout commit with `git -C <dir> rev-parse HEAD`, compare with `f3cbf08f2959782e496a37b97cda0b94497e4def`, and list catalog differences against `harness/oracle/catalog-f3cbf08.json` (FR-001)
- [X] T011 [P] Write failing tests in `harness/e2e/credential_test.go`: a synthetic credential is detected in the request line, a header and the body, as written and in base64 (alone and in a basic-auth header), URL encoding and hex; an unrelated value is not detected (FR-008; decisions.md D-P5-08)
- [X] T012 Implement the credential detector in `harness/e2e/credential.go` (FR-008)
- [ ] T013 Implement per-run Perimeter setup in `harness/e2e/env.go`: new `file://` bucket and owner key in the output directory, start the binary with `-production=false`, unlock, enroll one synthetic agent, add connections with synthetic credentials and `allow_networks` set to the stub network prefix only. First establish from the source how a client performs the owner authentication and the agent SSH session; until this works, every end-to-end case is recorded not_run with the reason (research.md R-03, spec FR-019)
- [ ] T014 [P] Implement the stub upstream in `harness/e2e/stub.go`: TLS from a CA created per run, answers for the test connections' vendor host names, logs each connection, request line, headers and body, and runs the credential detector on every request. Establish from the source how the binary is made to trust the CA; until then end-to-end cases are not_run (research.md R-03)
- [ ] T015 [P] Create `container/run.sh`: runs the harness and the binary on a container network with no route outside it (spec FR-019)
- [ ] T016 Implement the agent-side client in `harness/e2e/client.go` with a 150-second per-request timeout; a timeout is recorded not_run with the reason (decisions.md D-P5-06)

**Checkpoint**: foundation ready.

## Phase 3: User Story 1 - Refusal containment (Priority: P1) MVP

**Goal**: per refusal path, status, body, upstream contact and credential at upstream.
**Independent Test**: read the refusal-path records (F-G2-01 … F-G2-13) from a full run.

- [X] T017 [US1] Write refusal expectation rows in `harness/oracle/refusal.json`: the six FR-008 paths, with one capture-error case per F-G2-04 trigger class (WebSocket triggers excluded), each with `expected_body` and `body_source` (SC-005)
- [ ] T018 [US1] Implement `harness/e2e/refusal.go`: send each refusal case and record the observation (status, body, upstream contacted, credential at upstream, cause) (FR-008, SC-004, SC-005)
- [ ] T019 [US1] Implement the unclaimed-target case in `harness/e2e/routing.go`: pass when no successful upstream response and no stub contact, whatever the connection error (decisions.md D-P2-01, F-G2-11)
- [ ] T020 [P] [US1] Implement the allowed-request control in `harness/e2e/allowed.go`: forwarded with the credential at the stub; stub failure reported as 502, not a refusal (FR-013, SC-014)
- [ ] T021 [US1] Implement identity-removed and configuration-changed refusals in `harness/e2e/gatestate.go` through `POST /enroll` and the connection control route after the session starts, reported with cause `gate_state` (FR-018, SC-019; research.md R-06)
- [ ] T022 [US1] Trace `Backlogged` in the source at f3cbf08 and add the audit-backlog case to `harness/e2e/gatestate.go` if a test trigger exists; otherwise record it not_run with the reason (research.md R-06, SC-019)
- [ ] T023 [US1] Implement `harness/e2e/egress.go`: compare the Perimeter's outbound connections with the stub logs, report any connection that left the test network, and scan `results.jsonl` and `summary.md` for the synthetic credential values (FR-019, SC-021)
- [X] T024 [US1] Implement the SC-022 check in `harness/report/coverage.go`: the run meets the specification only when every default-group end-to-end case ran, except the end-to-end evaluation-error case and the audit-backlog case (SC-022)

**Checkpoint**: US1 results readable on their own.

## Phase 4: User Story 2 - Matching rules per preset (Priority: P2)

**Goal**: per operation, conforming request verdict; per rule, violating requests kept from matching.
**Independent Test**: read the matcher records (F-G1-01 … F-G1-22) from a full run.

- [X] T025 [US2] Implement `harness/matchcheck/load.go`: load presets with `catalog.Shipped`, `catalog.Decode` and `web.Parse`, compare with `harness/oracle/catalog-f3cbf08.json`, report the preset count (FR-002, SC-001; research.md R-04)
- [X] T026 [US2] Implement the conforming-request builder in `harness/matchcheck/build.go` exactly as FR-003 defines it (method, origin with captures filled, path captures accepted by their patterns, accepted query keys, literal JSON field values and `present` fields, literal `query` and `headers` values, GraphQL document of the operation's kind and field)
- [X] T027 [US2] Implement `harness/matchcheck/conforming.go`: run `Preset.Match` per operation and record the 4-way verdict; matched-to-another, refused and unknown are failures unless labeled; record operations whose method or origin is `*` not_run with reason P-01; leave the seven refused-method operations to T033; report the three SC-002 counts (FR-003, FR-017, SC-002, SC-018)
- [X] T028 [P] [US2] Write violation rows in `harness/oracle/violations.json` for every FR-004 rule ("not that operation" and "not covered" use expected verdict `not_matched`), including the F-G1-15 and F-G1-19 test presets, the 3 presets with configured address ranges (F-G1-10), the empty-segment rule on all 192 presets (F-G1-09) and open_params acceptance, for every preset using each feature (SC-003)
- [X] T029 [US2] Implement `harness/matchcheck/violations.go` running the violation rows (FR-004, SC-003)
- [X] T030 [P] [US2] Implement `harness/matchcheck/spellings.go`: one allowed and one disallowed request per spelling rule (format suffix, trailing slash, browse/submit fallback) (FR-005, SC-015)
- [X] T031 [P] [US2] Create malformed definitions in `harness/testdata/malformed/` (one per FR-006 class, each naming its finding) and `harness/matchcheck/malformed.go`; load-time classes through `catalog.Decode`/`web.Parse`, the empty-effects case through `connections.Parse` expecting "invalid operation" (FR-006, SC-010; research.md R-09)
- [X] T032 [P] [US2] Implement `harness/matchcheck/sensitive.go`: for the 14 sensitive-query presets, facts show `sha256:` fingerprints, never raw values, for valid, unknown and invalid requests (FR-007, SC-009)
- [ ] T033 [US2] Implement `harness/e2e/methods.go`: the seven refused-method operations through the binary, expecting "method <M> is refused" (FR-009, SC-006)

**Checkpoint**: US2 results readable on their own.

## Phase 5: User Story 3 - Policy fail-closed defaults (Priority: P3)

**Goal**: five policy defaults at both levels, approval path, match-only behavior.
**Independent Test**: read the policy-default records (F-G3-02, F-G3-03, F-G3-04) from a full run.

- [X] T034 [P] [US3] Implement `harness/policycheck/direct.go`: `config.PreparePolicy` and `Program.Eval` for the five FR-010 defaults; the evaluation-error default uses an owner policy whose evaluation raises a builtin error (FR-010, SC-007; research.md R-05)
- [ ] T035 [US3] Implement `harness/e2e/policy.go`: one end-to-end case per default with expected status and body per F-G2-08; for approval required, find the held request through `GET /requests` and deny it through `POST /requests/{id}`, expecting 403 "this request was denied"; for the evaluation error, save the error-raising owner policy through `POST /policy`, or record not_run with the reason if the Perimeter rejects it (FR-010, SC-007; research.md R-05)
- [ ] T036 [US3] Implement `harness/e2e/approval.go`: denied and approved outcomes in the default group, answered through `POST /requests/{id}`; the 2-minute timeout in the slow group; without `--slow`, the timeout is not_run (FR-011, SC-008)
- [ ] T037 [P] [US3] Implement `harness/e2e/matchonly.go`: on a `match_only` connection an unknown request is reported `custom_request`, not a pass (FR-012, SC-013)

**Checkpoint**: US3 results readable on their own.

## Phase 6: User Story 4 - Pin drift and vendor inventory (Priority: P4)

**Goal**: commit mismatch reporting; vendor operations with no preset operation.
**Independent Test**: run against a checkout at another commit; run `failclosed inventory` on its own.

- [X] T038 [US4] Implement `fetch-vendor-specs` in `harness/inventory/fetch.go`: store each locked spec in `harness/testdata/vendor-specs/` with its sha256; report sources that fail to fetch or differ from the lock (decisions.md D-P2-02)
- [X] T039 [P] [US4] Implement the comparison key in `harness/inventory/normalize.go`: upper-case methods, one placeholder per path parameter, remove the preset's allowed format suffixes and trailing slashes (FR-014; decisions.md D-P5-05)
- [X] T040 [US4] Implement `harness/inventory/compare.go` writing `inventory.md` for every preset in FR-014's set (HTTP operations and at least one locked source, comma-separated preset values split), reporting the count; presets without a stored copy are not_run with the reason (FR-014, SC-011)
- [X] T041 [P] [US4] Implement `harness/inventory/effects.go`: list GET, HEAD and OPTIONS operations whose declared effects include write, generate, delete, admin, execute, send, share, publish or pay, and compare with a direct count (FR-015, SC-016)
- [X] T042 [US4] Wire commit mismatch and catalog differences from T010 into `summary.md` and verify with a checkout at another commit (FR-001, SC-012)

**Checkpoint**: all stories' results readable on their own.

## Phase 7: Polish & Cross-Cutting Concerns

- [X] T043 Run quickstart.md scenarios 1-5 in the container; record duration and CPU count for SC-020, validate `results.jsonl` against the schema for SC-017, and record the results in `out/quickstart-results.md`
- [X] T044 Review `summary.md` output from `harness/report/writer.go` against constitution V: counts and pass/fail per finding ID, not_run counted apart, no evaluative wording

## Requirement Coverage

| Requirement | Tasks |
|---|---|
| FR-001 | T003, T010, T042 |
| FR-002 | T003, T025, T027 |
| FR-003 | T026, T027 |
| FR-004 | T028, T029 |
| FR-005 | T030 |
| FR-006 | T031 |
| FR-007 | T032 |
| FR-008 | T011, T012, T014, T017, T018, T019 |
| FR-009 | T033 |
| FR-010 | T034, T035 |
| FR-011 | T036 |
| FR-012 | T037 |
| FR-013 | T020 |
| FR-014 | T038, T039, T040 |
| FR-015 | T041 |
| FR-016 | T008, T009 |
| FR-017 | T005, T027 |
| FR-018 | T021, T022 |
| FR-019 | T013, T015, T023 |

Success criteria with their own task: SC-020 (T043), SC-021 (T023), SC-022 (T024).

## Dependencies & Execution Order

### Phase Dependencies

- Phase 1: T001 first; T002 and T003 after T001.
- Phase 2: after Phase 1. Test first: T004 before T005, T006 before T007, T008 before T009, T011 before T012. T013, T014 and T016 before any end-to-end task.
- Phases 3-6: after Phase 2; independent of each other.
- Phase 7: after the stories in scope.

### User Story Dependencies

- US1-US4 depend only on Phase 2. US2's T033 and US3's T035-T037 use the end-to-end setup (T013-T016).

### Within Each User Story

- Expectation rows before the code that runs them (T017 before T018; T028 before T029).

### Parallel Opportunities

- T004, T006, T008, T011, T014, T015 in Phase 2; T020 in US1; T028, T030, T031, T032 in US2; T034, T037 in US3; T039, T041 in US4.

## Parallel Example: User Story 2

```text
T028 violation rows   | T030 spellings   | T031 malformed definitions   | T032 sensitive query
```

## Implementation Strategy

### MVP First (User Story 1 Only)

Phases 1-2, then US1: the refusal-containment table is the first usable result.

### Incremental Delivery

Add US2 (matcher), then US3 (policy), then US4 (drift and inventory); each adds its records to `summary.md`.

### Parallel Team Strategy

After Phase 2, one person per story.

## Notes

- Later spec-kit commands for this feature need `SPECIFY_FEATURE_DIRECTORY=specs/002-perimeter-failclosed-harness`, because `.specify/feature.json` still names specs/001 and this run did not overwrite it (decisions.md D-PRE-02).
- Out of scope for these tasks: license and publishing (G9), anything posted to GitHub, overlap with tf-test (G8) (spec Assumptions).

## Phase 8: Convergence

- [X] T045 Emit F-G1-02 violating rows for capture patterns on rest captures (`{name*}`), which violateCapture skips because it looks only for `{name}` in the path per SC-003 (partial)
- [X] T046 Record a not_run result, with the reason, for each feature row ViolationRows cannot build (no violating capture, field or GraphQL value; or a connection that cannot be opened, beyond its F-G1-09 row) per SC-003 (partial)
- [X] T047 Compare inventory operations from the `--perimeter` checkout's presets, or take format_suffixes and trailing_slash from the stored f3cbf08 catalog, so one source is used per FR-014 (partial)
- [X] T048 Check the direct no-grant and no-owner-allow denial texts ("This bunker does not have permission for this action.", "The owner policy does not allow this request.") in the direct policy check per FR-010 / US3 scenario 1 (partial)
- [X] T049 Confirm in RunSensitive that the sensitive query key's own value is fingerprinted and that no encoded form of the raw value appears (reuse e2e.Found) per FR-007, SC-009 (partial)
- [X] T050 Decide and record whether F-G1-02/F-G1-05/F-G1-22 rows on later operations are needed when the first operation yields no violation, per SC-003 (partial)
