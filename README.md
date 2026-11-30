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

## Spec 003: SDK calls, attestation refusals and MCP checks

Spec 003 (`specs/003-sdk-coverage/`) adds two commands that send real SDK calls and connection opens through the
Perimeter's own code at f3cbf08, in process, with no connection leaving the process:

- `sdkcheck-tinfoil` (`sdktinfoil/cmd/sdkcheck-tinfoil`, module `sdktinfoil`) sends every call of the Tinfoil SDK's
  call table (openai-go v3.42.0 against `https://inference.tinfoil.sh/v1/`) and judges the first request of each call
  against the tinfoil preset's expected operation (SC-002).
- `sdkcheck` (`sdkharness/cmd/sdkcheck`, module `sdkharness`) runs three groups, selected with `--groups`
  (default all three):
  - `sdk`: every call-table row of nine vendor SDKs (anthropic, openai, cloudflare, cohere, gitlab, customer.io,
    Google API, Google GenAI, AWS), each with an unrecognized credential and the connection's placeholder, judged
    against the expected operation from `harness/oracle/catalog-f3cbf08.json`.
  - `attestation`: the 6 Tinfoil attestation refusals a stub can cause, produced by calling `connector/tinfoil`
    `Attest` directly; the 4 that need a document passing verification are recorded not run.
  - `mcp`: the MCP session's gating (the facts a tool call gives the gate, and the blocked result of a refused call),
    token placement for the 16 presets with `mcp.token`, github_mcp scope selection, and pinning with a supplied pin.
    The gate in these checks is the harness's, not the Perimeter's policy engine.

The call tables are generated by `sdkcore/cmd/sdkcalls` from the pinned SDK source in the module cache; their counts
are in `specs/003-sdk-coverage/recount-3.md`.

### Commands

Run from this folder in Git Bash, with the Go settings of step 2 above but without `GOWORK=$(pwd)/go.work`: each
command has its own workspace file.

```sh
# 1. Write the two uncommitted workspace files .scratch/go.work.003 and .scratch/go.work.003-tinfoil
scripts/make-go-work-003.sh C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor

# 2. Build
GOWORK=$S/go.work.003 $GO build -o .scratch/bin/sdkcheck.exe ./sdkharness/cmd/sdkcheck
GOWORK=$S/go.work.003-tinfoil $GO build -o .scratch/bin/sdkcheck-tinfoil.exe ./sdktinfoil/cmd/sdkcheck-tinfoil

# 3. Test
GOWORK=$S/go.work.003 $GO test -count=1 ./sdkcore/... ./sdkharness/...
GOWORK=$S/go.work.003-tinfoil $GO test -count=1 ./sdktinfoil/...

# 4. Run: sdkcheck-tinfoil first, since sdkcheck counts its results from the same --out in SC-001, SC-003, SC-009
.scratch/bin/sdkcheck-tinfoil.exe run \
  --perimeter C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor --out out/<name>
.scratch/bin/sdkcheck.exe run \
  --perimeter C:/Users/rbsmi/AppData/Local/Temp/perimeter-research/confidential-agent-monitor --out out/<name>
```

The two workspace files are separate because `connector/tinfoil` and `cmd/perimeter` require a tinfoil-go version that
requires openai-go v3.80.0, while the Tinfoil SDK group pins openai-go v3.42.0 (`scripts/make-go-work-003.sh`). Both
commands compare their build list with `cmd/perimeter`'s, so the Go toolchain must be available when they run.

### Where results are written

| Path | Content |
|---|---|
| `out/<name>/tinfoil-sdk-results.jsonl`, `out/<name>/tinfoil-sdk-summary.md` | written by `sdkcheck-tinfoil` |
| `out/<name>/sdk-results.jsonl`, `out/<name>/sdk-summary.md` | written by `sdkcheck`, for the groups it ran |

Records follow `specs/003-sdk-coverage/contracts/sdk-result-record.schema.json`. Each summary gives the commits
compared, counts per group, SDK or preset and connection config, the success-criteria checks, every fail record, and
the build-list differences with on-path ones marked drift. Passing the `--out` of a `failclosed run` places these
files next to spec 002's, whose `results.jsonl` and `summary.md` they do not change (SC-014).

### Exit status

Both commands follow `specs/003-sdk-coverage/contracts/cli.md`: 1 when any record is `fail`, any record fails schema
validation, the checkout is not at f3cbf08, a build-list difference is on the Perimeter's path, or a dial reached an
address the run does not serve; 2 on a usage or setup error; 0 otherwise.

At f3cbf08 both exit 1 (run out/g18, `specs/003-sdk-coverage/status.md`, section "T047"):

- `sdkcheck-tinfoil`: 2 fail records. openai-go v3.42.0 sends `POST /v1/responses/input_tokens?beta=true`, and the
  tinfoil preset's operation declares no query parameters.
- `sdkcheck`: 180 fail records in the sdk group and 2 on-path build-list differences. The fail records are 154 AWS
  comprehend, textract and transcribe calls (the SDKs use the RPCv2 CBOR protocol; the presets describe awsJson), 2
  sesv2 calls (preset paths end in `/`), 14 openai multipart calls, 2 cloudflare, 4 customer.io and 2 Google GenAI
  calls whose request body the preset does not accept, and 2 calls refused at the credential slot under the
  placeholder variant. The drift is golang.org/x/crypto v0.57.0 -> v0.59.0 and golang.org/x/net v0.60.0 -> v0.63.0,
  required by google.golang.org/api v0.317.0 and openai-go v3.108.0.

Each fail record group is classified, with its cause, in `specs/003-sdk-coverage/findings.md`; the credential-slot
refusals are in `specs/003-sdk-coverage/findings-2.md`.
