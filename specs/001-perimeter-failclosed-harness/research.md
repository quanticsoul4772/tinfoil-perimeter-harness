# Phase 0 Research: Perimeter Fail-Closed Harness

Each item resolves a Technical Context unknown with a decision, rationale and alternatives. Sources:
finding IDs from `D:\Projects\tinfoil\perimeter-harness-research.md`; new citations are
`file:line @ f3cbf08`, copied verbatim into `evidence-f3cbf08.md` in this folder, or a URL with fetch
status. Decision records with scores: `decisions.md`.

## R-01 Language and structure

- **Decision**: Go 1.27.3, a separate harness module in this repository. An uncommitted `go.work`
  uses the harness module plus a Perimeter checkout's modules at f3cbf08: the root module,
  `connector/web`, `connector/slots`, `connector/credential` (all four required by `dev/manual_tests`,
  `dev/manual_tests/go.mod:5-11`) and `cmd/perimeter`. Matcher and policy checks
  call Perimeter packages in-process; refusal, approval and gate-state checks go through a Perimeter
  binary (R-03). Tests run with `go test`. (decisions.md D-P4-01)
- **Rationale**: FR-010 needs the policy decision evaluated directly (D-P3-02), which needs
  `cmd/perimeter/config` in-process (F-G3-06). The modules require go 1.27.3 (F-G6-01).
- **Import path**: `cmd/perimeter` uses relative `replace` directives (`cmd/perimeter/go.mod:178-187 @ f3cbf08`).
  go.dev/ref/mod (HTTP 200, 2026-11-28): "replace directives only apply in the main module's go.mod
  file and are ignored in other modules"; "A use adds a module on disk to the set of main modules in
  a workspace"; "If there are multiple main modules, all main modules' go.mod files apply.
  Conflicting replace directives across main modules are disallowed, and must be removed or
  overridden in a replace in the go.work file." So with the Perimeter modules in `go.work`, their
  replace directives apply, and any conflict is overridden in `go.work`. The same page calls
  committing `go.work` "generally inadvisable", so a script generates it. Precedent: the repository's
  own `dev/manual_tests` module imports `connector/web`, `connector/slots`, `connector/credential` and
  the root module through relative replaces (`dev/manual_tests/go.mod:1-11`, `44-49 @ f3cbf08`).
- **Still unverified**: whether it compiles, whether the replaces conflict, and whether third-party
  dependencies use cgo (F-G6-05, F-G6-06). The first task in tasks.md (P6) is the build check; if it fails, implementation stops
  and the plan is revisited.
- **Alternatives considered**: non-Go black-box (score 12), tests inside a Perimeter checkout (28), Go
  black-box only (30).

## R-02 Reference platform

- **Decision**: a Linux container from `docker.io/library/golang:1.27.3-alpine@sha256:f2c872bcee949b7be9c490efd02b48a8a2fbf947cdf533f1c58525ec9d8170fd`,
  the toolchain image the Perimeter's own Dockerfile builds with (`Dockerfile:2 @ f3cbf08`).
  SC-020 is measured there. (decisions.md D-P4-02)
- **Rationale**: pinned by digest (constitution III); avoids the unverified windows/amd64 build
  (F-G6-06) and the host toolchain mismatch (F-G6-01, F-G6-02). The spec allows any environment with
  the toolchain (D-P2-03).
- **Alternatives considered**: Windows host with auto-download (35), any OS unpinned (12).

## R-03 Perimeter instance for end-to-end checks

- **Decision**: a Perimeter binary built from the pin, run as a subprocess in development mode with a
  `file://` state bucket and a stub upstream that records each contact and its headers.
  (decisions.md D-P4-03)
- **Rationale**: the gate and its policy mapping live in package `main` (`cmd/perimeter/authorize.go:1`,
  `api.go:1 @ f3cbf08`), so no outside module can import them; only the binary exercises them. The
  unclaimed-target case is refused in core routing before the HTTP handler (F-G2-11), which an
  in-process handler would skip.
- **How the binary is driven** (`cmd/perimeter/main.go:52-55 @ f3cbf08`): `-listen` is the SSH
  address for agents ("it refuses agents until unlock"), `-api` the owner API, `-bucket` the state
  URL, and `-production=false` keeps development features, including `file://` buckets. Owner API
  routes (`cmd/perimeter/api.go @ f3cbf08`): `POST /unlock` (157), `POST /policy` (193),
  `POST /enroll` (208), `/connections/{name}/{control...}` (215), `GET /requests` (220),
  `POST /requests/{id}` to answer an approval (233). Owner routes require an authenticated owner
  caller (`api.go:309-314`, `340-345`). The local owner key is at
  `~/.local/share/perimeter/server/owner.key` (`README.md:37`).
- **Still unverified**: the owner authentication handshake and the agent SSH session, as a client
  must perform them. A task in tasks.md (P6), before any end-to-end test task, establishes both from the source;
  until it passes, every end-to-end result is reported as `not_run`, never as passed.
- **Fresh state per run**: each run creates a new `file://` bucket directory and a new owner key in
  its output directory, unlocks that instance, and enrolls one synthetic agent and connections with
  synthetic credentials. It never reads `~/.local/share/perimeter/server/owner.key` or any real
  credential (spec FR-019).
- **Reaching the stub upstream**: the binary dials through a guard that "refuses private and reserved
  destinations unless a prefix in allowed holds them" (`core/transport/netx/netx.go:47-57`), fed from
  the config's `allow_networks` (`cmd/perimeter/settings.go:347-356`,
  `cmd/perimeter/config/config.go:96 @ f3cbf08`). The end-to-end environment is a container network
  with no route outside it; the stub upstream answers for the vendor host names the test connections
  use, and `allow_networks` holds only the stub's network prefix. If redirection fails, the Perimeter
  has no route to the real service, so the case ends with no upstream contact and is reported as
  `not_run` with the reason (spec FR-019, SC-021).
- **TLS trust** (unverified): the stub serves TLS with a certificate from a CA the harness creates per
  run. How the binary's upstream transport is made to trust that CA is not established; the same setup
  task as the owner handshake establishes it from the source, and until then end-to-end results are
  `not_run`.
- **Per-request timeout**: 150 seconds, above the 2-minute approval wait (F-G2-09); a timed-out case
  is recorded as `not_run` with the reason, never as passed. (decisions.md D-P5-06)
- **Alternatives considered**: in-process handler only (22), both (55).

## R-04 In-process matcher entry points

- **Decision**: load each shipped preset with `catalog.Shipped` and `catalog.Decode`, build its setup
  with `web.Parse`, check host claims with `Setup.Claim`, and get verdicts from `Preset.Match`
  (`dev/manual_tests/main.go:54-59`, `94-104`, `228-236`; `connector/web/setup.go:23`, `64`;
  `connector/web/preset.go:609 @ f3cbf08`).
- **Rationale**: `Match` returns unknown as a null operation and malformed or ambiguous requests as
  errors (F-G1-21); in-process calls keep 64,790 operations (F-G4-05) within SC-020. Capture
  refusals (method list, canonical path; F-G2-04, F-G2-05) happen in the handler, not in `Match`, so
  refused-method operations (FR-009) are checked through the binary (R-03).
- **Alternatives considered**: sending all 64,790 conforming requests through the binary (rejected:
  every request then crosses SSH, the gate and the policy, which adds cost per request against
  SC-020 and mixes policy outcomes into match verdicts); calling the handler with a harness gate as
  `dev/manual_tests/main.go:204` does (kept as the route for matcher-level checks that need capture,
  if the build-check task shows the handler builds; not required by any FR).

## R-05 Policy evaluation in-process

- **Decision**: `config.PreparePolicy`, then `Program.Eval(ctx, "decision", input, &Decision)`, for
  each of the five FR-010 defaults (F-G3-06; `cmd/perimeter/config/policy.go:1` is package `config`),
  plus one end-to-end check per default through the binary, where the client response is mapped as in
  F-G2-08. (decisions.md D-P3-02)
- **Rationale**: the direct evaluation isolates the policy result; the end-to-end check confirms the
  Go mapping to status and body (F-G2-08) that the direct call does not exercise.
- **End-to-end evaluation error (default 5)**: the policy is prepared with `StrictBuiltinErrors(true)`
  (F-G3-06), and an evaluation error is answered 403 with the error (F-G2-08). The end-to-end case saves,
  through `POST /policy` (`api.go:193`), an owner policy whose evaluation raises a builtin error
  (inference from F-G3-06, not yet run). If the Perimeter rejects that policy when it is saved, the
  end-to-end case for default 5 is recorded `not_run` with the reason; the direct check still runs
  (spec SC-007).
- **End-to-end approval required (default 4)**: the held request is found through `GET /requests`
  (`api.go:220`) and denied through `POST /requests/{id}` (`api.go:233`); the client then gets 403
  "this request was denied" (F-G2-09), without the 2-minute wait.
- **Alternatives considered**: client response only (62), direct evaluation only (35) (D-P3-02).

## R-06 Gate-state refusals (FR-018)

- **Decision**: trigger each refusal through the owner API on a running binary, and assert the exact
  error text plus cause `gate_state`.
  - Identity removed: an identity lookup miss returns `errRemoved`
    (`cmd/perimeter/authorize.go:24-28`, `157-165 @ f3cbf08`). Trigger: remove the agent's enrollment
    through `POST /enroll` (`api.go:208`) after its session starts, then send.
  - Configuration changed: a missing connection or an invalid admission returns `errChanged`
    (`authorize.go:80-86`, `157-165`). Trigger: remove or change the connection
    (`api.go:215`) after the session starts.
  - Audit backlog: `s.audit.Backlogged()` returns `errAuditBacklog` (`authorize.go:179-182`; F-G2-10). How to
    induce a backlog is **not established**; a task in tasks.md (P6) traces `Backlogged` in the source. If no
    test-only trigger exists, SC-019 reports this case as `not_run` (2 of 3 run), never as passed.
- **Rationale**: the three errors share the 403 path with matcher refusals (F-G2-10); only their
  text and the step that caused them tell them apart.
- **Alternatives considered**: patching the binary to force each state (rejected: modifies the code
  under test, against constitution III); omitting audit backlog from v1 (rejected: FR-018 lists it;
  the `not_run` rule keeps the report accurate if it cannot be triggered).

## R-07 Result format

- **Decision**: JSON Lines, one object per result (contracts/result-record.schema.json), plus a
  Markdown summary table per run. (decisions.md D-P4-04)
- **Rationale**: FR-016 five named fields; SC-017 checkable per line; streams at 64,790+ records.
- **Alternatives considered**: JSON array (62), CSV (45), `go test -json` only (25).

## R-08 Vendor spec oracle (FR-014)

- **Decision**: store each locked vendor spec when the harness's data is built, with its sha256;
  report when the stored copy differs from the lock. (decisions.md D-P2-02)
- **Rationale**: commit-pinned items reproduce (F-G5-04); URL-only items drift, and the lock holds the
  hash but not the content (F-G5-05), so a stored copy is the only fixed oracle for them.
- **Alternatives considered**: commit-pinned specs only (35; breaks SC-011's 180 of 180), live fetch
  each run (8; results change with no Perimeter change) (D-P2-02).
