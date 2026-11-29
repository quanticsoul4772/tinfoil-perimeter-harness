# Implementation Plan: SDK Coverage for the Perimeter Fail-Closed Harness

**Branch**: `003-sdk-coverage` | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/003-sdk-coverage/spec.md`

## Summary

Requests produced by the vendors' Go SDKs are sent, in process, through the Perimeter's own `web.Handler` capture and
preset matching (D-PL-03, F-S2-07); the operation the Perimeter matches is compared with the operation the stored
f3cbf08 catalog declares for that SDK endpoint (F-S6-03). The Tinfoil attestation refusals reachable with a stub are
produced by calling `connector/tinfoil.Attest` directly (F-S4-01, F-S4-04), and the MCP checks run an agent-side
go-sdk client through `connector/mcp` `Session.Serve` to a go-sdk server upstream, all over `net.Pipe` (F-S5-03,
F-S5-04). Results go to spec 003's own records file and summary next to spec 002's (D-CL-03, D-PL-02). Decisions:
decisions.md (D-SP, D-CL, D-CO, D-PL, D-CK, D-AN and D-ST entries); research: research.md.

## Technical Context

**Language/Version**: Go 1.27.3 (the Perimeter modules require it, F-G6-01; same toolchain as spec 002)

**Primary Dependencies**: Perimeter modules at f3cbf08 through new workspace files (D-PL-01): the root module,
`connector/web`, `connector/slots`, `connector/credential`, `connector/tinfoil`, `connector/mcp`, `cmd/perimeter`
(the Tinfoil workspace omits the last three, D-AN-01);
spec 002's `harness` module (exported APIs only, D-PL-04; sdkcore imports `harness/oracle` only, D-AN-01); the SDK modules at the researched versions (D-CL-04,
research.md R-03): openai-go/v3 v3.42.0 (Tinfoil SDK requests, separate module, D-PL-05), anthropic-sdk-go v1.84.0,
openai-go/v3 v3.108.0, cloudflare-go/v7 v7.15.0, cohere-go/v2 v2.20.1, gitlab client-go/v2 v2.64.0, go-customerio/v3
v3.13.0, google.golang.org/api v0.317.0, google.golang.org/genai v1.79.1, aws-sdk-go-v2 service modules (F-S6-09) with
service/s3 v1.116.2; modelcontextprotocol/go-sdk v1.8.0 (the version connector/mcp requires, F-S5-01)

**Storage**: files in the run's output folder: `sdk-results.jsonl` and `sdk-summary.md` (vendor SDK, attestation and
MCP groups), `tinfoil-sdk-results.jsonl` and `tinfoil-sdk-summary.md` (Tinfoil SDK group); committed call tables per
SDK (D-PL-07)

**Testing**: `go test` for each new module; `sdkcheck run` and `sdkcheck-tinfoil run` produce the results

**Target Platform**: the host used for spec 002 (Windows 11, Go 1.27.3; `README.md`); nothing in spec 003 needs
network isolation, since no connection leaves the process (SC-008)

**Project Type**: CLI test harness (two commands, three Go modules)

**Performance Goals**: not set by the spec; each run reports its duration in the summary

**Constraints**: spec 002's files, build list, records file, summary and schema unchanged (FR-019, D-PL-01); the
Perimeter checkout read-only; no request to a real service or enclave (constitution IV); SDK versions pinned (FR-020)

**Scale/Scope**: 10 SDKs; the one-operation endpoints of the generated call tables sent in full (research estimate 286; FR-024, D-CK-02) plus the samples of 4 SDKs (FR-018); the endpoints with no preset operation (research estimate 346;
SC-009); 10 attestation refusals (6 judged, 4 not run); MCP: gating, 16 token-placement
presets, github_mcp scope, 4 pinning cases

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.* Constitution version 1.1.0.

| Principle | Check | Pre-research | Post-design |
|---|---|---|---|
| I. Evidence-Bound Expectations | every expected operation comes from the stored f3cbf08 catalog through the endpoint's call-table row, which carries the SDK source file:line (D-PL-07, data-model.md Call table row); attestation expectations cite F-S4-04; MCP expectations cite F-S5-02 to F-S5-06 | pass | pass |
| II. Fail-Closed Is Observed | SDK results record the observed operation from the gate's facts; attestation results record the returned error text and whether a connection instance was returned; MCP results record exposure and the blocked result (data-model.md) | pass | pass |
| III. Pinned and Drift-Aware | the summary records the Perimeter commit and reports a mismatch against f3cbf08; SDK versions pinned in go.mod and checked per result (SC-015); build-list differences on the Perimeter's path reported as drift (D-PL-06) | pass | pass |
| IV. Scoped Coverage | SDK requests through capture and matching, stub-reachable attestation refusals, MCP gating, token placement, scope selection and supplied-pin pinning; no real service or enclave | pass | pass |
| V. Plain Reporting | summaries give counts of pass, fail, not_judged and not_run per group and per SDK; no evaluative wording | pass | pass |
| Constraints | Go 1.27.3; no publishing, GitHub posting or tf-test overlap decided (spec Assumptions) | pass | pass |

No principle is violated. Complexity Tracking records the reason for the three-module layout (D-PL-01, D-PL-05).

## Project Structure

### Documentation (this feature)

```text
specs/003-sdk-coverage/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli.md
│   └── sdk-result-record.schema.json
├── checklists/
├── decisions.md
├── status.md
└── tasks.md             # /speckit-tasks output
```

### Source Code (repository root)

```text
sdkcore/                       # module perimeter-failclosed/sdkcore: no SDK requirement (D-PL-05)
├── go.mod
├── capture/                   # per-dial net.Pipe into web.Handler.Serve, per-run CA, request counting (D-PL-03, D-SP-06)
├── connconfig/                # shipped and test-supplied connection configs (D-CL-01)
├── expect/                    # expected operation from the stored catalog: method+path, AWS name+variant (F-S6-03, F-S6-07)
├── calltable/                 # call-table format and loader (D-PL-07)
├── record/                    # spec 003 record writer, schema check, summary (D-CL-03)
├── drift/                     # build-list comparison with the Perimeter's own (D-PL-06)
└── cmd/sdkcalls/              # generator for the call tables from the pinned SDK source text (D-PL-07)

sdkharness/                    # module perimeter-failclosed/sdkharness: vendor SDKs, attestation, MCP
├── go.mod                     # pins the SDK versions (FR-020)
├── cmd/sdkcheck/              # `sdkcheck run` (contracts/cli.md)
├── sdk/<name>/                # one package per vendor SDK: call table + argument builder
├── attest/                    # Attest called directly with a worker.Host and a stub (F-S4-01, F-S4-04)
└── mcpcheck/                  # agent client → Session.Serve → go-sdk server, over net.Pipe (F-S5-03, F-S5-04)

sdktinfoil/                    # module perimeter-failclosed/sdktinfoil: openai-go v3.42.0 (D-PL-05)
├── go.mod
├── cmd/sdkcheck-tinfoil/      # `sdkcheck-tinfoil run`
└── calls/                     # call table + argument builder (research estimate 8 + 66 endpoints; F-S3-03, F-S6-06)

scripts/make-go-work-003.sh    # writes .scratch/go.work.003 and .scratch/go.work.003-tinfoil with absolute paths (uncommitted; the root .gitignore is read-only)
```

**Structure Decision**: three new modules at the repository root. `sdkcore` holds the code both SDK modules share
and requires only the Perimeter and spec 002 modules; `sdkharness` and `sdktinfoil` each require `sdkcore` and their
SDKs, so openai-go v3.42.0 and v3.108.0 never meet in one build list (D-PL-05). Spec 002's `harness/`, `go.work` and
`scripts/` files stay unchanged (D-PL-01).

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| Three new Go modules and two workspace files | openai-go/v3 is pinned at two versions (D-PL-05) and spec 002's build list must not change (D-PL-01) | one module with one version of openai-go changes a pinned version and its counts (D-PL-05 options B and C); adding to spec 002's module or workspace changes its files or build list (D-PL-01 options B and C) |
