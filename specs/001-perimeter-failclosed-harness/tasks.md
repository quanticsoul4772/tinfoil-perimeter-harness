# Tasks: Perimeter Fail-Closed Harness

**Input**: Design documents from `specs/001-perimeter-failclosed-harness/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md
**Tests**: Test-first tasks only for the three components whose errors would silently turn a failure into a pass: oracle loader, verdict mapping, report writer (decisions.md D-P6-01). Each test task is written to fail before its component exists.
**Organization**: Tasks are grouped by user story; each story's checks can be built and run on their own once Phase 2 is done.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1-US4 from spec.md

## Path Conventions

Harness module in `harness/`; environment files in `container/` and `scripts/` (plan.md Project Structure).

## Phase 1: Setup (Shared Infrastructure)

- [ ] T001 Build check: create `container/Dockerfile` (FROM `docker.io/library/golang:1.27.3-alpine@sha256:f2c872bcee949b7be9c490efd02b48a8a2fbf947cdf533f1c58525ec9d8170fd`), `scripts/make-go-work.sh` (writes an uncommitted `go.work` using `harness/` and the checkout's root, `connector/web`, `connector/slots`, `connector/credential` and `cmd/perimeter` modules, with overriding replaces if they conflict), `harness/go.mod` (go 1.27.3) and `harness/internal/buildcheck/buildcheck.go` importing `connector/web`, `connector/catalog`, `cmd/perimeter/config` and `core/facts`; build it and the Perimeter binary (into the run's output directory) in the container. If either build fails, stop implementation and revisit plan research.md R-01
- [ ] T002 Create the CLI in `harness/cmd/failclosed/main.go` with `run --perimeter <dir> [--slow] [--out <dir>]`, `inventory` and `fetch-vendor-specs`, and exit status 0 / 1 / 2 as contracts/cli.md states
- [ ] T003 [P] Extract the shipped catalog at f3cbf08 into `harness/oracle/catalog-f3cbf08.json` with `harness/oracle/extract/main.go` (192 presets, 64,790 HTTP and GraphQL operations; decisions.md D-P5-03)

## Phase 2: Foundational (Blocking Prerequisites)

**CRITICAL**: no user story work begins until this phase is complete.

- [ ] T004 [P] Write failing tests in `harness/oracle/loader_test.go`: a row whose finding ID is not in the research file is refused; `case`, `group` and `open_question` values outside data-model.md's lists are refused
- [ ] T005 Implement the oracle loader in `harness/oracle/loader.go`, enforcing data-model.md verbatim: finding_id "MUST exist in the research file: the oracle loader reads the research file's finding IDs and refuses to load a row whose ID is not among them"; `group` is `default` or `slow`; `open_question` is Q-G1-1..6 or Q-G3-1 when the README and code disagree; rows are never generated from observed output
- [ ] T006 [P] Write failing tests in `harness/report/verdict_test.go`: `not_run` is never a pass and needs a `reason`; on a conforming case `matched_other`, `refused` and `unknown` are failures; an open-question case keeps its label
- [ ] T007 Implement verdict mapping and pass computation in `harness/report/verdict.go` (data-model.md Verdict: "`not_run` is never a pass and carries a `reason`")
- [ ] T008 [P] Write failing tests in `harness/report/writer_test.go`: every record validates against `contracts/result-record.schema.json`; 100% carry `preset`, `operation_id`, `finding_id`, `expected`, `observed`; no record or summary contains a synthetic credential value
- [ ] T009 Implement `harness/report/writer.go`: `results.jsonl` (required fields "`preset`, `operation_id`, `finding_id`, `expected`, `observed` … plus `pass` (bool), `group` and `perimeter_commit`") and `summary.md` with header lines for expectations commit, Perimeter commit, mismatch, groups run, duration and CPU count (FR-016, SC-017, SC-020)
- [ ] T010 Implement `harness/report/commit.go`: read the checkout commit with `git -C <dir> rev-parse HEAD`, compare with `f3cbf08f2959782e496a37b97cda0b94497e4def`, and list catalog differences against `harness/oracle/catalog-f3cbf08.json` (FR-001)
- [ ] T011 Implement per-run Perimeter setup in `harness/e2e/env.go`: new `file://` bucket and owner key in the output directory, start the binary with `-production=false`, unlock, enroll one synthetic agent, add connections with synthetic credentials and `allow_networks` set to the stub network prefix only. First establish from the source how a client performs the owner authentication and the agent SSH session; until this works, every end-to-end case is recorded `not_run` with the reason (research.md R-03, spec FR-019)
- [ ] T012 [P] Implement the stub upstream in `harness/e2e/stub.go`: TLS from a CA created per run, answers for the test connections' vendor host names, logs each connection, request line, headers and body, and flags the synthetic credential value anywhere in them (FR-008 definition). Establish from the source how the binary is made to trust the CA; until then end-to-end cases are `not_run` (research.md R-03)
- [ ] T013 [P] Create `container/run.sh`: runs the harness and the binary on a container network with no route outside it (spec FR-019)
- [ ] T014 Implement the agent-side client in `harness/e2e/client.go` with a 150-second per-request timeout; a timeout is recorded `not_run` with the reason (decisions.md D-P5-06)

**Checkpoint**: foundation ready.

## Phase 3: User Story 1 - Refusal containment (Priority: P1) MVP

**Goal**: per refusal path, status, body, upstream contact and credential at upstream.
**Independent Test**: `failclosed run` with only the refusal group; a per-path table with four observations each.

- [ ] T015 [US1] Write refusal expectation rows in `harness/oracle/refusal.json`: six paths of FR-008, with one capture-error case per F-G2-04 trigger class (WebSocket triggers excluded), each with `expected_body` and `body_source` (SC-005)
- [ ] T016 [US1] Implement `harness/e2e/refusal.go`: send each refusal case and record the observation (status, body, upstream contacted, credential at upstream, cause) (FR-008, SC-004, SC-005)
- [ ] T017 [US1] Implement the unclaimed-target case in `harness/e2e/routing.go`: pass when no successful upstream response and no stub contact, whatever the transport error (decisions.md D-P2-01, F-G2-11)
- [ ] T018 [P] [US1] Implement the allowed-request control in `harness/e2e/allowed.go`: forwarded with the credential at the stub; stub failure reported as 502, not a refusal (FR-013, SC-014)
- [ ] T019 [US1] Implement identity-removed and configuration-changed refusals in `harness/e2e/gatestate.go` through `POST /enroll` and the connection control route after the session starts, reported with cause `gate_state` (FR-018, SC-019; research.md R-06)
- [ ] T020 [US1] Trace `Backlogged` in the source at f3cbf08 and add the audit-backlog case to `harness/e2e/gatestate.go` if a test-only trigger exists; otherwise record it `not_run` with the reason (research.md R-06, SC-019)
- [ ] T021 [US1] Implement `harness/e2e/egress.go`: compare the Perimeter's outbound connections with the stub logs, report any connection that left the test network, and scan `results.jsonl` and `summary.md` for the synthetic credential values (FR-019, SC-021)

**Checkpoint**: US1 runs on its own.

## Phase 4: User Story 2 - Matching rules per preset (Priority: P2)

**Goal**: per operation, conforming request verdict; per rule, violating requests kept from matching.
**Independent Test**: `failclosed run` with only the matcher group; per-operation and per-rule report.

- [ ] T022 [US2] Implement `harness/matchcheck/load.go`: load presets with `catalog.Shipped`, `catalog.Decode` and `web.Parse`, compare with `harness/oracle/catalog-f3cbf08.json`, report the preset count (FR-002, SC-001; research.md R-04)
- [ ] T023 [US2] Implement the conforming-request builder in `harness/matchcheck/build.go` exactly as FR-003 defines it (method, origin with captures filled, path captures accepted by their patterns, literal query, header and JSON field values, `present` pointers, GraphQL document of the operation's kind and field)
- [ ] T024 [US2] Implement `harness/matchcheck/conforming.go`: run `Preset.Match` per operation, record the 4-way verdict, mark matched-to-another, refused and unknown as failures with open-question labels, leave the seven refused-method operations to T030, and record operations whose method or origin is `*` `not_run` with reason P-01, reporting the three SC-002 counts (FR-003, FR-017, SC-002, SC-018)
- [ ] T025 [P] [US2] Write violation rows in `harness/oracle/violations.json` for every FR-004 rule ("not that operation" and "not covered" use expected verdict `not_matched`, data-model.md), including F-G1-15, the F-G1-19 fixture preset and open_params acceptance, for every preset using each feature (SC-003)
- [ ] T026 [US2] Implement `harness/matchcheck/violations.go` running the violation rows (FR-004, SC-003)
- [ ] T027 [P] [US2] Implement `harness/matchcheck/spellings.go`: one allowed and one disallowed request per spelling rule (format suffix, trailing slash, browse/submit fallback) (FR-005, SC-015)
- [ ] T028 [P] [US2] Create malformed definitions in `harness/testdata/malformed/` (one per FR-006 class, each naming its finding) and `harness/matchcheck/malformed.go`; the empty-effects case expects "invalid operation" at connection setup (FR-006, SC-010)
- [ ] T029 [P] [US2] Implement `harness/matchcheck/sensitive.go`: for the 14 sensitive-query presets, facts show `sha256:` fingerprints, never raw values, for valid, unknown and invalid requests (FR-007, SC-009)
- [ ] T030 [US2] Implement `harness/e2e/methods.go`: the seven refused-method operations through the binary, expecting "method <M> is refused" (FR-009, SC-006)

**Checkpoint**: US2 runs on its own.

## Phase 5: User Story 3 - Policy fail-closed defaults (Priority: P3)

**Goal**: five policy defaults, approval path, match-only behavior.
**Independent Test**: `failclosed run` with only the policy group; five outcomes plus approval and match-only results.

- [ ] T031 [P] [US3] Implement `harness/policycheck/direct.go`: `config.PreparePolicy` and `Program.Eval` for the five FR-010 defaults (FR-010, SC-007; research.md R-05)
- [ ] T032 [US3] Implement `harness/e2e/policy.go`: one end-to-end case per default, expected status and body per F-G2-08; for the approval-required default, find the held request through `GET /requests` and deny it through `POST /requests/{id}`, expecting 403 "this request was denied"; for the evaluation-error default, save an owner policy whose evaluation raises a builtin error, or record `not_run` with the reason if the Perimeter rejects it (FR-010, SC-007; research.md R-05)
- [ ] T033 [US3] Implement `harness/e2e/approval.go`: denied and approved outcomes in the default group, answered through `POST /requests/{id}`; the 2-minute timeout in the slow group; without `--slow`, the timeout is `not_run` (FR-011, SC-008)
- [ ] T034 [P] [US3] Implement `harness/e2e/matchonly.go`: on a `match_only` connection an unknown request is reported `custom_request`, not a pass (FR-012, SC-013)

**Checkpoint**: US3 runs on its own.

## Phase 6: User Story 4 - Pin drift and vendor inventory (Priority: P4)

**Goal**: commit mismatch reporting; vendor operations with no preset operation.
**Independent Test**: run against a checkout at another commit; run `failclosed inventory` alone.

- [ ] T035 [US4] Implement `fetch-vendor-specs` in `harness/inventory/fetch.go`: store each locked spec in `harness/testdata/vendor-specs/` with its sha256; report sources that fail to fetch or differ from the lock (decisions.md D-P2-02)
- [ ] T036 [P] [US4] Implement the comparison key in `harness/inventory/normalize.go`: upper-case methods, one placeholder per path parameter, remove the preset's allowed format suffixes and trailing slashes (FR-014; decisions.md D-P5-05)
- [ ] T037 [US4] Implement `harness/inventory/compare.go` writing `inventory.md` for the 180 presets with a locked source; presets without a stored copy are `not_run` with the reason (FR-014, SC-011)
- [ ] T038 [P] [US4] Implement `harness/inventory/effects.go`: list GET, HEAD and OPTIONS operations whose declared effects include write, generate, delete, admin, execute, send, share, publish or pay, and compare with a direct count (FR-015, SC-016)
- [ ] T039 [US4] Wire commit mismatch and catalog differences from T010 into `summary.md` and verify with a checkout at another commit (FR-001, SC-012)

**Checkpoint**: all stories run on their own.

## Phase 7: Polish & Cross-Cutting Concerns

- [ ] T040 Run quickstart.md scenarios 1-5 in the container; record duration and CPU count for SC-020 and validate `results.jsonl` against the schema for SC-017, in `specs/001-perimeter-failclosed-harness/quickstart.md` results section
- [ ] T041 Review `summary.md` output against constitution V: counts and pass/fail per finding ID, `not_run` counted apart, no evaluative wording, in `harness/report/writer.go`

## Requirement Coverage

| Requirement | Tasks |
|---|---|
| FR-001 | T003, T010, T039 |
| FR-002 | T003, T022 |
| FR-003 | T023, T024 |
| FR-004 | T025, T026 |
| FR-005 | T027 |
| FR-006 | T028 |
| FR-007 | T029 |
| FR-008 | T012, T015, T016 |
| FR-009 | T030 |
| FR-010 | T031, T032 |
| FR-011 | T033 |
| FR-012 | T034 |
| FR-013 | T018 |
| FR-014 | T035, T036, T037 |
| FR-015 | T038 |
| FR-016 | T008, T009 |
| FR-017 | T005, T024 |
| FR-018 | T019, T020 |
| FR-019 | T011, T013, T021 |

## Dependencies & Execution Order

### Phase Dependencies

- Phase 1: T001 first; T002 and T003 after T001.
- Phase 2: after Phase 1. T004 before T005, T006 before T007, T008 before T009 (test first). T011 and T012 before any end-to-end task.
- Phases 3-6: after Phase 2; independent of each other.
- Phase 7: after the stories in scope.

### User Story Dependencies

- US1, US2, US3, US4 depend only on Phase 2. US2's T030 and US3's T032-T034 use the end-to-end setup (T011-T014).

### Within Each User Story

- Oracle rows before the code that runs them (T015 before T016; T025 before T026).

### Parallel Opportunities

- T004, T006, T008, T012, T013 in Phase 2; T018 in US1; T025, T027, T028, T029 in US2; T031, T034 in US3; T036, T038 in US4.

## Parallel Example: User Story 2

```text
T025 violation rows   | T027 spellings   | T028 malformed fixtures   | T029 sensitive query
```

## Implementation Strategy

### MVP First (User Story 1 Only)

Phases 1-2, then US1: the refusal-containment table is the first usable result.

### Incremental Delivery

Add US2 (matcher), then US3 (policy), then US4 (drift and inventory); each adds its own group to `summary.md`.

### Parallel Team Strategy

After Phase 2, one person per story.

## Notes

- `[P]` tasks touch different files and depend on no unfinished task.
- Out of scope for these tasks: license and publishing (G9), anything posted to GitHub, overlap with tf-test (G8) (spec Assumptions).
