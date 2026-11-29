# CLI contract: `failclosed`

```text
failclosed run --perimeter <checkout-dir> [--slow] [--out <dir>]
failclosed inventory --perimeter <checkout-dir> [--out <dir>]
failclosed fetch-vendor-specs --perimeter <checkout-dir>
```

| Flag | Meaning |
|---|---|
| `--perimeter` | Perimeter checkout to test, or whose catalog's locked sources are fetched; its commit is recorded and compared with f3cbf08 (FR-001) |
| `--slow` | include the slow group (approval timeout; FR-011) |
| `--out` | output directory, default `out/<timestamp>/` |

The Perimeter commit is read with `git -C <checkout-dir> rev-parse HEAD` and compared with
`f3cbf08f2959782e496a37b97cda0b94497e4def` (FR-001). The checkout is not modified; the binary is built
into `--out`.

Network: `run` and `inventory` need no internet access and run on a network with no route outside the
test environment (spec FR-019). Only `fetch-vendor-specs` reaches the internet; it reports each source it
could not fetch or whose sha256 differs from the lock, and `inventory` records presets whose stored copy
is missing as not run with the reason.

Outputs in `--out`:

- `results.jsonl`: one record per expectation (contracts/result-record.schema.json; FR-016)
- `summary.md`: counts of pass, fail, reported and not_run per finding ID; header lines give
  expectations commit, Perimeter commit, mismatch yes/no, groups run, duration (FR-001, FR-016, SC-020)
- `inventory.md` (inventory only): vendor operations with no preset operation per preset, and
  stored-copy vs lock sha256 differences (FR-014, D-P2-02); the read-only-method change-effect list
  (FR-015)

Exit status: 0 when every expectation that ran passed (outcome `pass` or `reported`) and every not_run
result is one of the named allowed kinds: operations with method or origin `*` (P-01), the slow-group
timeout case when `--slow` was omitted, and the two SC-022 allowances (end-to-end evaluation error,
audit backlog); 1 on any failure or any other not_run; 2 when the run could not start (build failure,
Perimeter would not start). (decisions.md D-P7-03)
