# CLI contract: sdkcheck and sdkcheck-tinfoil

Both commands are built from their own modules under their own workspace files (research.md R-01) and write into the
folder given by `--out`. Passing the `--out` of a `failclosed run` places spec 003's files next to spec 002's, whose
files they do not touch (FR-019).

## sdkcheck run

```text
sdkcheck run --perimeter <checkout-dir> --out <dir> [--groups sdk,attestation,mcp]
```

| Flag | Meaning |
|---|---|
| `--perimeter` | Perimeter checkout; its commit is compared with f3cbf08 (constitution III) |
| `--out` | output folder; created if missing |
| `--groups` | subset of `sdk`, `attestation`, `mcp`; default all three |

Writes `<dir>/sdk-results.jsonl` (one record per result, schema `sdk-result-record.schema.json`) and
`<dir>/sdk-summary.md`.

## sdkcheck-tinfoil run

```text
sdkcheck-tinfoil run --perimeter <checkout-dir> --out <dir>
```

Writes `<dir>/tinfoil-sdk-results.jsonl` (same schema, group `tinfoil-sdk`) and `<dir>/tinfoil-sdk-summary.md`.

## Exit status (both)

| Status | When |
|---|---|
| 0 | every record is `pass`, `not_judged`, `not_covered`, or `not_run` with a reason named in the spec (FR-009, D-PL-07 builder gaps) |
| 1 | any record is `fail`, any record fails schema validation, a commit mismatch, or build-list drift on the Perimeter's path |
| 2 | usage or setup error |

## Network

No connection leaves the process; every dial is answered in process (SC-008). A dial to an address the run does not
serve is recorded and makes the run exit 1.
