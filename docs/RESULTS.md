# Results: failclosed run on START

This file records one `failclosed` run, made on harness commit `23b4c9f` against Perimeter commit `f3cbf08` on 2026-11-29. Its references to the README are to the README of commit `a91c451`, which was committed with it.

- START: `23b4c9f335bd837639e03ee5f0b4e5fb4c940742` (HEAD when this record was made; harness code unchanged).
- Perimeter checkout: commit `f3cbf08f2959782e496a37b97cda0b94497e4def`; commit mismatch: no.
- Date: 2026-11-29. Host: Windows 11, Go 1.27.3, 22 CPUs.
- Command (environment as in [`README.md` at a91c451, section Commands](https://github.com/quanticsoul4772/tinfoil-perimeter-harness/blob/a91c4514cd8e265365df4e39f997b1a9714adb7d/README.md#commands)):
  `$GO run ./harness/cmd/failclosed run --perimeter <perimeter-checkout> --out out/g5-run`
- Exit status: 1 (records with outcome `fail` exist). Output: `out/g5-run/results.jsonl`, `out/g5-run/summary.md`
  (`out/` is not committed).

## Totals

| Count | Value |
|---|---|
| total | 65838 |
| pass | 65659 |
| fail | 3 |
| reported | 0 |
| not_run | 176 |

## Fail records

| Preset | Operation | Finding ID | Reason |
|---|---|---|---|
| gitlab | `getApiV4ProjectsProjectIdPackagesNugetV2Findpackagesbyid\(\)` | F-G1-21 | `the path is not canonical` |
| gitlab | `getApiV4ProjectsProjectIdPackagesNugetV2Packages\(\)` | F-G1-21 | `the path is not canonical` |
| gitlab | `getApiV4ProjectsProjectIdPackagesNugetV2Packages\(id='*packageName',version='*packageVersion'\)` | F-G1-21 | `the path is not canonical` |

Each of the three is expected `matched_self` and observed `refused`. These preset paths contain a literal backslash,
and the Perimeter refuses any request path containing `\` (connector/web/http.go:297 at f3cbf08; status.md, section
"Implementation run").

## not_run records by reason

| Count | Reason | Presets (count) | Finding IDs (count) |
|---|---|---|---|
| 111 | `harness: the shipped connection config serves none of this operation's origins (this connection does not serve s3-external-1.amazonaws.com:443)` | aws_s3 (111) | F-G1-21 (111) |
| 38 | `I3 precondition not met: FR-019 isolation (no route outside the test network) cannot be enforced on this Windows host without administrator rights or a container (decisions.md D-I-03)` | end-to-end rows: none (28), next_cloud (8), active_campaign (1), test_ambiguous (1) | F-G2-02 (2), F-G2-04 (12), F-G2-05 (8), F-G2-06 (2), F-G2-07 (1), F-G2-08 (1), F-G2-09 (2), F-G2-10 (3), F-G2-11 (1), F-G2-12 (1), F-G3-02 (1), F-G3-03 (2), F-G3-04 (2) |
| 13 | `harness: the shipped connection config serves none of this operation's origins (this connection does not serve inference.tinfoil.sh:443)` | tinfoil (13) | F-G1-21 (13) |
| 4 | `P-01: method or origin * is outside v1` | custom_api (1), salesforce (1), supabase (2) | F-G1-21 (4) |
| 2 | `harness: the pattern of {project-slug} requires percent-encoding (P-03, outside v1)` | circle_ci (2) | F-G1-21 (2) |
| 2 | `harness: the shipped connection config serves none of this operation's origins (this connection does not serve ollama.com:443)` | ollama (2) | F-G1-21 (2) |
| 2 | `harness: the connection config does not serve this request's host (this connection does not serve example.com:443)` | custom_api (1), tinfoil (1) | F-G1-09 (2) |
| 2 | `the preset's HTTP operations accept none of its sensitive query names, so no valid request carries one` | datadog (1), slack_socket_mode (1) | F-G1-16 (2) |
| 1 | `harness: no conforming request could be built for any of the preset's operations` | tinfoil (1) | F-G1-07 (1) |
| 1 | `the slow group was not included (--slow); I3 precondition not met: FR-019 isolation (no route outside the test network) cannot be enforced on this Windows host without administrator rights or a container (decisions.md D-I-03)` | end-to-end row: none (1), slow group | F-G2-09 (1) |

"none" means the record's preset field is `-` (an end-to-end case not tied to one preset). The 38 + 1 D-I-03 records
are the 39 end-to-end cases ([`README.md` at a91c451, section "Not covered on this host"](https://github.com/quanticsoul4772/tinfoil-perimeter-harness/blob/a91c4514cd8e265365df4e39f997b1a9714adb7d/README.md#not-covered-on-this-host)). The 111 + 13 + 2 records whose shipped
connection config serves none of the operation's origins are the D-I-02 group in status.md.

## go test on START

Command (environment as in [`README.md` at a91c451](https://github.com/quanticsoul4772/tinfoil-perimeter-harness/blob/a91c4514cd8e265365df4e39f997b1a9714adb7d/README.md#commands)): `$GO test ./harness/...` at `23b4c9f`. Exit status: 0. Output, with its 129
`go: downloading` lines omitted (full log `out/g5-test.log`):

```text
ok  	perimeter-failclosed/harness/cmd/failclosed	0.378s
ok  	perimeter-failclosed/harness/e2e	0.100s
?   	perimeter-failclosed/harness/internal/buildcheck	[no test files]
ok  	perimeter-failclosed/harness/inventory	0.751s
ok  	perimeter-failclosed/harness/matchcheck	96.600s
ok  	perimeter-failclosed/harness/oracle	0.626s
?   	perimeter-failclosed/harness/oracle/extract	[no test files]
ok  	perimeter-failclosed/harness/policycheck	0.366s
ok  	perimeter-failclosed/harness/report	0.105s
```

Build: `$GO build ./harness/...` exit status 0, no output.

## Check: RESULTS.md against the run

Command: `python -I scripts/check-results.py` (reads the sections above this one, `out/g5-run/summary.md` and
`out/g5-run/results.jsonl`; compares the header values, totals, fail records and not_run groups). Output:

```text
exit status vs summary.md Exit status: RESULTS.md 1 | run 1 | equal True
Perimeter commit vs summary.md Perimeter commit: RESULTS.md f3cbf08f2959782e496a37b97cda0b94497e4def | run f3cbf08f2959782e496a37b97cda0b94497e4def | equal True
Perimeter commit vs summary.md Expectations commit: RESULTS.md f3cbf08f2959782e496a37b97cda0b94497e4def | run f3cbf08f2959782e496a37b97cda0b94497e4def | equal True
commit mismatch vs summary.md Commit mismatch: RESULTS.md no | run no | equal True
CPU count vs summary.md CPU count: RESULTS.md 22 | run 22 | equal True
pass vs summary.md Totals: RESULTS.md 65659 | run 65659 | equal True
fail vs summary.md Totals: RESULTS.md 3 | run 3 | equal True
reported vs summary.md Totals: RESULTS.md 0 | run 0 | equal True
not_run vs summary.md Totals: RESULTS.md 176 | run 176 | equal True
total vs sum of summary.md Totals: RESULTS.md 65838 | run 65838 | equal True
total vs results.jsonl records: RESULTS.md 65838 | run 65838 | equal True
pass vs results.jsonl: RESULTS.md 65659 | run 65659 | equal True
fail vs results.jsonl: RESULTS.md 3 | run 3 | equal True
reported vs results.jsonl: RESULTS.md 0 | run 0 | equal True
not_run vs results.jsonl: RESULTS.md 176 | run 176 | equal True
summary.md finding rows that differ from results.jsonl: RESULTS.md 0 | run 0 | equal True
summary.md finding rows vs finding IDs in results.jsonl: RESULTS.md 35 | run 35 | equal True
fail rows vs summary.md fail total: RESULTS.md 3 | run 3 | equal True
fail rows (preset, operation, finding, reason) equal results.jsonl fail records: RESULTS.md True | run True | equal True
fail rows per finding vs summary.md fail column: RESULTS.md {'F-G1-21': 3} | run {'F-G1-21': 3} | equal True
sum of not_run reason rows vs summary.md not_run: RESULTS.md 176 | run 176 | equal True
not_run reason rows whose count differs from results.jsonl: RESULTS.md 0 | run 0 | equal True
not_run reason rows vs distinct not_run reasons in results.jsonl: RESULTS.md 10 | run 10 | equal True
not_run reason rows parsed with preset and finding cells: RESULTS.md 10 | run 10 | equal True
not_run reason rows whose preset or finding counts differ from results.jsonl: RESULTS.md 0 | run 0 | equal True
ALL EQUAL
```
