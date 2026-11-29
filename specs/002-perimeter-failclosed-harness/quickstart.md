# Quickstart: validating the harness

Reference platform: the pinned Go 1.27.3 container (research.md R-02).

## Prerequisites

- A Perimeter checkout at f3cbf08 (F-G7-01).
- The container image `docker.io/library/golang:1.27.3-alpine@sha256:f2c872bcee949b7be9c490efd02b48a8a2fbf947cdf533f1c58525ec9d8170fd`.
- Stored vendor spec copies (`failclosed fetch-vendor-specs --perimeter <checkout>`, run once; research.md R-08).

## Setup

1. Mount this repository and the Perimeter checkout in the container.
2. Generate the uncommitted `go.work` with the harness's script (research.md R-01).
3. Build the Perimeter binary from the checkout (research.md R-03).

## Scenarios

| # | Command | Expected outcome |
|---|---|---|
| 1 | `failclosed run --perimeter <checkout>` | `summary.md` shows expectations commit f3cbf08, no mismatch, 192 presets (SC-001), a result for each of 64,790 operations (SC-002), the timeout listed as not run (SC-008) |
| 2 | `failclosed run --perimeter <checkout> --slow` | 3 of 3 approval outcomes (SC-008); duration under 30 minutes (SC-020) |
| 3 | same as 1 with a checkout at another commit | mismatch reported (SC-012) |
| 4 | `failclosed inventory --perimeter <checkout>` | every preset in FR-014's set covered and counted (SC-011); read-only-method change-effect list (SC-016) |
| 5 | validate `results.jsonl` against contracts/result-record.schema.json | 100% of records valid (SC-017) |

Per-requirement outcomes: spec.md success criteria.
