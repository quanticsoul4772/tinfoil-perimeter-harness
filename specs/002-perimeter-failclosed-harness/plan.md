# Implementation Plan: Perimeter Fail-Closed Harness

**Branch**: `002-perimeter-failclosed-harness` | **Date**: 2026-11-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/002-perimeter-failclosed-harness/spec.md`

## Summary

A Go test harness that checks whether Tinfoil's Perimeter fails closed on HTTP and GraphQL requests,
with expectations derived at f3cbf08 and each tied to a finding ID. Matcher and policy checks run
in-process against the Perimeter's own packages; refusal, approval and gate-state checks run through a
Perimeter binary built from the pin, against a stub upstream that records contact and credentials.
Results are JSON Lines records plus a Markdown summary. Decisions: decisions.md D-P4-01..05; research:
research.md.

## Technical Context

**Language/Version**: Go 1.27.3 (modules require it, F-G6-01; research.md R-01)

**Primary Dependencies**: Perimeter modules at f3cbf08 through an uncommitted `go.work`: the root module
(packages `connector/catalog`, `core/facts`), `connector/web`, `connector/slots`, `connector/credential`,
and `cmd/perimeter` (package `config`), as `dev/manual_tests/go.mod:1-11,44-49 @ f3cbf08` does; Go
standard library (`net/http/httptest` for the stub upstream, `testing`, `encoding/json`). No other
third-party module.

**Storage**: files: `results.jsonl`, `summary.md`, `inventory.md`; stored vendor spec copies with sha256
(research.md R-08)

**Testing**: `go test` for the harness's own tests; `failclosed run` produces the results

**Target Platform**: Linux container `golang:1.27.3-alpine` pinned by digest (research.md R-02)

**Project Type**: CLI test harness

**Performance Goals**: full run including the slow group under 30 minutes on the reference platform
(SC-020)

**Constraints**: the Perimeter checkout is not modified (the binary is built into the run's output
directory); `go.work` is generated, not committed; no internet access during `run` (spec FR-019); the
harness is unpublished and independent of tf-test (spec Assumptions; constitution Constraints)

**Scale/Scope**: 192 presets (F-G4-02); 64,790 HTTP and GraphQL operations (F-G4-05, F-G4-09); about 180
presets with a locked vendor source (F-G5-02 counted 180 without splitting combined preset values; the run
reports the exact count, spec FR-014)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Pre-research | Post-design |
|---|---|---|---|
| I. Evidence-Bound Expectations | every expectation row carries a finding ID; the oracle loader refuses a row whose ID is not in the research file (data-model.md Expectation); the schema checks the ID's format | pass | pass |
| II. Fail-Closed Is Observed | end-to-end cases record status, body, upstream contact and credential at upstream (data-model.md Observation); match-only reported as `custom_request`, not a pass | pass | pass |
| III. Pinned and Drift-Aware | run records expectations commit and Perimeter commit and reports a mismatch (data-model.md Run; contracts/cli.md); PR #100 not used | pass | pass |
| IV. Scoped v1 | HTTP and GraphQL matchers, policy fail-closed defaults; WebSocket, MCP and protocol presets excluded | pass | pass |
| V. Plain Reporting | summary counts pass, fail, reported and not_run per finding ID; `not_run` is never a pass, and any not_run outside the named allowed kinds gives exit status 1 (contracts/cli.md) | pass | pass |
| Constraints | Go 1.27.3 via the pinned container, not the host's 1.23.4; no publishing, GitHub posting or tf-test overlap | pass | pass |

No violations; Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/002-perimeter-failclosed-harness/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli.md
│   └── result-record.schema.json
├── checklists/
├── decisions.md
├── evidence-f3cbf08.md  # verbatim source excerpts behind research.md's new citations
└── tasks.md             # /speckit-tasks output
```

### Source Code (repository root)

```text
harness/
├── go.mod                    # go 1.27.3
├── cmd/failclosed/           # CLI (contracts/cli.md)
├── internal/buildcheck/      # imports the Perimeter packages; the first build check (research.md R-01)
├── oracle/                   # expectation rows, each with a finding ID; catalog-f3cbf08.json (stored
│                             #   expected presets and operations, decisions.md D-P5-03)
│   └── extract/              # one-time extraction of catalog-f3cbf08.json
├── matchcheck/               # in-process matcher checks (FR-002..FR-007; research.md R-04)
├── policycheck/              # in-process policy defaults (FR-010 direct; research.md R-05)
├── e2e/                      # binary subprocess, stub upstream, owner API client (FR-008, FR-009,
│                             #   FR-010 end-to-end, FR-011..FR-013, FR-018; research.md R-03, R-06)
├── inventory/                # vendor spec comparison and effects check (FR-014, FR-015)
├── report/                   # JSON Lines records, summary.md, commit check (FR-001, FR-016, FR-017)
└── testdata/
    ├── malformed/            # malformed preset definitions (FR-006)
    └── vendor-specs/         # stored copies + sha256 (research.md R-08)
scripts/
└── make-go-work.sh           # writes the uncommitted go.work (research.md R-01)
container/
├── Dockerfile                # FROM the pinned golang:1.27.3-alpine image (research.md R-02)
└── run.sh                    # runs the harness and the binary in the container
```

**Structure Decision**: one Go module (`harness/`) with one package per check family, so each user
story's checks can be built and run on their own. `scripts/` and `container/` hold environment setup.

## Complexity Tracking

None.
