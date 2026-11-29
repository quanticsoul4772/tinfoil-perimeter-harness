# Perimeter fail-closed harness

This repository holds a test harness for Tinfoil's Perimeter at commit
`f3cbf08f2959782e496a37b97cda0b94497e4def`. It checks whether the Perimeter blocks HTTP and GraphQL requests that
should be blocked and lets through requests that should pass. Each check names a finding ID from
`../perimeter-harness-research.md`, which records why its expected outcome is expected. The specification, plan and
tasks are in `specs/002-perimeter-failclosed-harness/`.

The harness is the Go module in `harness/`. Its command is `failclosed` (`harness/cmd/failclosed`), and it has three
subcommands:

- `run` judges every preset operation and writes one result record per check.
- `inventory` compares the presets with the vendors' published specs.
- `fetch-vendor-specs` stores copies of those vendor specs.

It runs three check groups:

- `matcher` runs in process against the Perimeter's matching code.
- `policy-direct` runs in process against its policy code.
- `e2e` would send requests through a built Perimeter binary.

## Requirements

- Go 1.27.3. `go.work` names `go 1.27.3`.
- A Perimeter checkout at commit f3cbf08. On this host it is at
  `C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor`.
- `../perimeter-harness-research.md` (the finding IDs) next to this folder.

## Commands

Run from this folder in Git Bash. The commands below are the ones used for the run in `RESULTS.md`.

```sh
# 1. Write the uncommitted go.work that joins the harness with the Perimeter checkout's modules
scripts/make-go-work.sh C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor

# 2. Keep Go's caches and temporary files inside .scratch/
S=$(pwd)/.scratch
export GOMODCACHE=$S/gomod GOCACHE=$S/gocache GOTMPDIR=$S/gotmp TMP=$S/tmp TEMP=$S/tmp TMPDIR=$S/tmp \
  APPDATA=$S/appdata GOTOOLCHAIN=local GOWORK=$(pwd)/go.work
GO=/c/Users/rbsmi/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.3.windows-amd64/bin/go.exe   # Go 1.27.3

# 3. Build
$GO build ./harness/...

# 4. Test
$GO test ./harness/...

# 5. Run (default groups; add --slow for the slow group)
$GO run ./harness/cmd/failclosed run \
  --perimeter C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor --out out/<name>

# Optional: compare presets with vendor specs (needs fetch-vendor-specs once)
$GO run ./harness/cmd/failclosed inventory \
  --perimeter C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor --out out/<name>
```

`run` exits with status 1 when any record has outcome `fail`, and with 2 on a usage or setup error.

## Where results are written

`run --out out/<name>` writes into `out/<name>/`. Without `--out`, the folder is `out/<timestamp>`.

| Path | Content |
|---|---|
| `out/<name>/results.jsonl` | one record per check: preset, operation_id, finding_id, expected, observed, outcome (pass, fail, reported, not_run), reason, group, perimeter_commit; schema in `specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json` |
| `out/<name>/summary.md` | commits compared, catalog differences, SC-002 counts, totals, and a table of counts per finding ID |
| `out/<name>/bin/perimeter.exe` | the Perimeter binary the run builds from the checkout |
| `out/<name>/inventory.md` | written by `inventory` instead of `run` |

`out/` and `.scratch/` are not committed (`.gitignore`). The latest run's counts are in `RESULTS.md`.

## Not covered on this host

The 39 end-to-end cases are recorded `not_run`. 38 are rows of `harness/oracle/e2e.json` and 1 is the run-level
egress check; one of the 39, the approval timeout, is in the slow group. They need the Perimeter binary to run in a
network with no route outside the test network (spec FR-019). This Windows host cannot enforce that within the
workspace rules (decision D-I-03 in `specs/002-perimeter-failclosed-harness/decisions.md`):

- Per-program firewall rules need administrator rights and change system settings outside the workspace.
- Outbound traffic is allowed by default.
- WSL and Docker are excluded (D-I-01), and the host has no Windows Sandbox or Hyper-V.
- An AppContainer writes outside the workspace and also blocks loopback.

The tasks for these cases are unchecked in `tasks.md` (listed in `status.md`, section "Current state"). The other
`not_run` records, grouped by reason, are in `RESULTS.md`.
