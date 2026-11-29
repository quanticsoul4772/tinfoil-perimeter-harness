# CLI contract: `failclosed`

```text
failclosed run --perimeter <checkout-dir> [--slow] [--out <dir>]
failclosed inventory --perimeter <checkout-dir> [--out <dir>]
failclosed fetch-vendor-specs --perimeter <checkout-dir>
```

| Flag | Meaning |
|---|---|
| `--perimeter` | Perimeter checkout to test; its commit is recorded and compared with f3cbf08 (FR-001) |
| `--slow` | include the slow group (approval timeout; FR-011) |
| `--out` | output directory, default `out/<timestamp>/` |

Network and commit:

- `run` and `inventory` need no internet access and run on a network with no route outside the test
  environment (spec FR-019). Only `fetch-vendor-specs` reaches the internet; it reports each source it
  could not fetch or whose sha256 differs from the lock, and `inventory` reports presets whose stored
  copy is missing as `not_run` with the reason.
- The Perimeter commit is read with `git -C <checkout-dir> rev-parse HEAD` and compared with
  `f3cbf08f2959782e496a37b97cda0b94497e4def` (FR-001). The checkout is not modified; the binary is built
  into `--out`.

Outputs in `--out`:

- `results.jsonl`: one record per expectation (contracts/result-record.schema.json; FR-016)
- `summary.md`: counts and pass/fail per finding ID; header lines give expectations commit,
  Perimeter commit, mismatch yes/no, groups run, duration (FR-001, FR-016, SC-020)
- `inventory.md` (inventory only): vendor operations with no preset operation per preset, and
  stored-copy vs lock sha256 differences (FR-014, D-P2-02)

Exit status: 0 when every expectation that ran passed; 1 when any failed; 2 when the run could not
start (build failure, Perimeter would not unlock). `not_run` results never count as passes; they are
counted separately and listed in `summary.md`.
