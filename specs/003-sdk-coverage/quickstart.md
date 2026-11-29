# Quickstart: validating spec 003

Host and Go environment as in `README.md` (Go 1.27.3, caches under `.scratch/`). No network isolation is needed:
no connection leaves the process (SC-008).

## Setup

1. Write the workspace files: `scripts/make-go-work-003.sh <perimeter-checkout>` (research.md R-01).
2. Build and test each module under its workspace file:
   `GOWORK=$(pwd)/.scratch/go.work.003 $GO test ./sdkcore/... ./sdkharness/...` and
   `GOWORK=$(pwd)/.scratch/go.work.003-tinfoil $GO test ./sdktinfoil/...`.

## Scenarios

| # | Command | Expected outcome |
|---|---|---|
| 1 | `sdkcheck-tinfoil run --perimeter <checkout> --out out/<name>` | every tinfoil operation with a call in the generated call table judged, the others reported not covered (SC-002; research estimates 8 and 5); results under the test-supplied config say so (SC-013) |
| 2 | `sdkcheck run --perimeter <checkout> --out out/<name> --groups sdk` | 10 of 10 SDKs with a judged call across both commands (SC-001); every full-coverage endpoint in the generated call tables judged and each sampled SDK meets its sample rule (SC-003); every unmatched endpoint in the call tables recorded (SC-009); generator reproduces the known-call set (SC-018); generated counts listed next to the research estimates 286 and 346; every family preset with a one-operation endpoint in the call tables has a judged call (SC-010) |
| 3 | `sdkcheck run ... --groups attestation` | 6 of 6 refusals pass, 4 not run with the reason (SC-005) |
| 4 | `sdkcheck run ... --groups mcp` | 16 of 16 token-placement presets (SC-006); 4 of 4 pinning cases (SC-007); github_mcp scope checked, tinfoil_websearch not covered (SC-011) |
| 5 | `failclosed run` and both commands with the same `--out` | spec 002's results.jsonl, summary.md and schema unchanged; every spec 003 record validates against contracts/sdk-result-record.schema.json (SC-014) |
| 6 | read both summaries | no dial left the process (SC-008); every SDK result records further requests (SC-012) and the pinned version (SC-015); build-list differences listed (D-PL-06) |

Per-requirement outcomes: spec.md success criteria.
