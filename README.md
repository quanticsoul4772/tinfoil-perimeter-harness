# Tinfoil Perimeter Harness

## Description

This repository tests Tinfoil's Perimeter
([tinfoilsh/confidential-agent-monitor](https://github.com/tinfoilsh/confidential-agent-monitor)) at commit
`f3cbf08`. It runs the Perimeter's own Go code in one process and records, for each check, what the Perimeter was
expected to do and what it did. No check makes an external network call. Every expected result comes from the
Perimeter's source or catalog at f3cbf08.

The repository has three commands:

- `failclosed` (Go module `harness/`) checks the request matching of the HTTP and GraphQL preset operations, and the
  policy defaults for requests that no grant covers.
- `sdkcheck-tinfoil` (Go module `sdktinfoil/`) sends the calls of the Tinfoil SDK (openai-go v3.42.0, the client
  tinfoil-go embeds) through the tinfoil preset and checks which operation the Perimeter matches.
- `sdkcheck` (Go module `sdkharness/`) checks vendor SDK calls, attestation refusals and MCP session gating, in three
  groups: `sdk` sends the calls of vendor SDKs (anthropic, openai, cloudflare, cohere, gitlab, customer.io, Google
  API, Google GenAI, AWS) through their presets; `attestation` produces the Tinfoil attestation refusals that a stub
  server can cause; `mcp` checks the MCP session's tool-call gating, token placement, scope selection and tool pinning.

## Installation

### Requirements

- Go 1.27.3 (the `go` directive in `harness/go.mod`).
- A POSIX shell (Git Bash on Windows).

Set the variables, check out the Perimeter at f3cbf08, and write the workspace files (`go.work` for `failclosed`;
`.scratch/go.work.003` and `.scratch/go.work.003-tinfoil` for `sdkcheck` and `sdkcheck-tinfoil`; none of them is
committed):

```sh
export PERIMETER_CHECKOUT=/path/to/confidential-agent-monitor
export GO=go
export OUT=out/run1
git clone https://github.com/tinfoilsh/confidential-agent-monitor "$PERIMETER_CHECKOUT"
git -C "$PERIMETER_CHECKOUT" checkout f3cbf08f2959782e496a37b97cda0b94497e4def
scripts/make-go-work.sh "$PERIMETER_CHECKOUT"
scripts/make-go-work-003.sh "$PERIMETER_CHECKOUT"
```

## Usage

Run the commands from the repository root. Build, test and run:

```sh
GOWORK="$PWD/go.work" "$GO" build -o .scratch/bin/ ./harness/cmd/failclosed
GOWORK="$PWD/.scratch/go.work.003-tinfoil" "$GO" build -o .scratch/bin/ ./sdktinfoil/cmd/sdkcheck-tinfoil
GOWORK="$PWD/.scratch/go.work.003" "$GO" build -o .scratch/bin/ ./sdkharness/cmd/sdkcheck

GOWORK="$PWD/go.work" "$GO" test -count=1 ./harness/...
GOWORK="$PWD/.scratch/go.work.003-tinfoil" "$GO" test -count=1 ./sdktinfoil/...
GOWORK="$PWD/.scratch/go.work.003" "$GO" test -count=1 ./sdkcore/... ./sdkharness/...

.scratch/bin/failclosed run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
.scratch/bin/sdkcheck-tinfoil run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
.scratch/bin/sdkcheck run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
```

Run `sdkcheck-tinfoil` before `sdkcheck`: `sdkcheck` reads `sdkcheck-tinfoil`'s results from the same folder.
`sdkcheck` runs all three groups unless `--groups` names a subset, as a comma-separated list such as
`--groups sdk,attestation,mcp`.

The commands write into `$OUT` (`out/` is not committed):

- `failclosed`: `results.jsonl`, one JSON record per check, with preset, operation, expected and observed result,
  outcome, reason and the Perimeter commit; `summary.md`, the commits compared, catalog differences and totals; and
  `$OUT/bin/perimeter.exe` on Windows, the Perimeter binary built from the checkout.
- `sdkcheck-tinfoil`: `tinfoil-sdk-results.jsonl` and `tinfoil-sdk-summary.md`.
- `sdkcheck`: `sdk-results.jsonl` and `sdk-summary.md`.

Each SDK results file holds one JSON record per SDK call, attestation refusal or MCP case, with the SDK method and
version, preset, credential variant, connection settings, and expected and observed result. The record schemas are in
[result-record.schema.json](specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json) and
[sdk-result-record.schema.json](specs/003-sdk-coverage/contracts/sdk-result-record.schema.json).

## Documentation

- [RESULTS.md](RESULTS.md): the results of a `failclosed` run at f3cbf08.
- [specs/002-perimeter-failclosed-harness/](specs/002-perimeter-failclosed-harness/): the specification, plan and
  tasks for `failclosed`.
- [specs/003-sdk-coverage/](specs/003-sdk-coverage/): the specification, plan and tasks for `sdkcheck` and
  `sdkcheck-tinfoil`.

## License

MIT. See [LICENSE](LICENSE).
