# Tinfoil Perimeter Harness

[![License](https://img.shields.io/github/license/quanticsoul4772/tinfoil-perimeter-harness)](LICENSE) [![Release](https://img.shields.io/github/v/release/quanticsoul4772/tinfoil-perimeter-harness)](https://github.com/quanticsoul4772/tinfoil-perimeter-harness/releases) [![Go 1.27.3](https://img.shields.io/badge/go-1.27.3-00ADD8)](https://go.dev/) [![Perimeter f3cbf08](https://img.shields.io/badge/perimeter-f3cbf08-lightgrey)](https://github.com/tinfoilsh/confidential-agent-monitor/tree/f3cbf08f2959782e496a37b97cda0b94497e4def)

The Tinfoil Perimeter ([tinfoilsh/confidential-agent-monitor](https://github.com/tinfoilsh/confidential-agent-monitor)) lets you control how services and their credentials get used by your workloads, without handing over any secrets. This harness tests whether the Perimeter fails closed: whether it refuses every request its connector presets do not allow, and passes the requests they do allow.

## Background

The Perimeter sits between an AI agent and the outside services the agent uses, and it holds the owner's credentials for those services. It adds a credential to a request only when it lets the request through. A refused request gets a 403 and goes nowhere.

Each outside service has a preset: the Perimeter's built-in description of the requests that service accepts. A preset lists operations, and each operation describes one kind of request by its method, origin, path, query keys, JSON body fields or GraphQL operation. The Perimeter matches every request to an operation, and its gate then refuses the request, asks the owner, or lets it through, according to the owner's access level for that connection (off, read, ask or allow). At commit `f3cbf08`, 192 presets have HTTP operations, with 64,801 operations between them.

Failing closed means that when the Perimeter is unsure, or something goes wrong, it blocks the request rather than letting it through. The harness checks that from outside the Perimeter, using the Perimeter's own presets and code at `f3cbf08`. Every expected outcome is tied to a finding about the Perimeter's code, recorded with its file and line in [docs/research/perimeter-harness-research.md](docs/research/perimeter-harness-research.md) and [docs/research/sdk-coverage-research.md](docs/research/sdk-coverage-research.md).

## How it works

The harness has three commands.

### `failclosed`

`failclosed` checks every preset operation against expectations stored in `harness/oracle/`:

- `catalog-f3cbf08.json`: every preset and operation as shipped at `f3cbf08`. Each run compares it with the checkout's presets, and the checkout's commit with `f3cbf08`.
- `violations.json`: requests that should not match, each with the verdict expected for it. Examples: an empty path segment (`//`), a query key the operation does not declare, a JSON array where the operation expects an object, an origin the preset does not list, and a GraphQL request naming an operation other than the one declared.
- `e2e.json`: end-to-end cases run against a Perimeter binary.

For each operation, `failclosed` builds a conforming request from the operation's definition and checks that the Perimeter matches it to that operation. It then sends the violating requests and checks each verdict: refused, not matched, matched to another operation, or unknown, which leaves the decision to the policy. The checks run in three groups:

- `matcher` runs requests through the Perimeter's matching code, in process.
- `policy-direct` runs them through the Perimeter's policy code, in process.
- `e2e` sends requests through a Perimeter binary built from the checkout. It needs a network with no route outside the test network. One case, the approval timeout, runs only with `--slow`.

The `inventory` subcommand compares the presets with the vendors' published API specifications, which `fetch-vendor-specs` downloads.

### `sdkcheck-tinfoil` and `sdkcheck`

`failclosed` builds its requests from the presets, so it cannot show a preset that disagrees with what a real client library sends. The two SDK commands use the vendors' own SDKs instead. Each SDK's call table is generated from the pinned SDK source (`sdkcore/cmd/sdkcalls`). Each call is made with the request capture in process, so no request leaves the process. The first request of each call is matched against the preset, and the operation it is matched to is compared with the operation the preset declares for that call.

- `sdkcheck-tinfoil` runs the Tinfoil SDK's calls (openai-go pointed at Tinfoil's inference endpoint) against the tinfoil preset.
- `sdkcheck` runs three groups, selected with `--groups`:
  - `sdk`: the calls of nine vendor SDKs (Anthropic, OpenAI, Cloudflare, Cohere, GitLab, Customer.io, Google API, Google GenAI and AWS). Each call is made with an unrecognized credential and with the connection's placeholder, under both the preset's shipped connection settings and test-supplied ones.
  - `attestation`: the Tinfoil attestation refusals that a stub can cause, made by calling the Perimeter's attestation code directly. Refusals that need a document that passes verification are recorded as not run.
  - `mcp`: the Perimeter's MCP session gating, token placement for the presets that declare an MCP token, scope selection for `github_mcp`, and tool pinning.

Both SDK commands compare their Go build list with the Perimeter's, and report modules on the Perimeter's path whose versions differ.

### Records

Every check writes one JSON record: the preset, the operation, the expected and observed outcome, the result, and the Perimeter commit. `failclosed` records also name the finding the check tests. A check that is not run or not judged records the reason. The record schemas are in the `contracts/` folders under `specs/`.

## Requirements

- Go 1.27.3
- A POSIX shell (Git Bash on Windows)
- Git

## Installation

Clone this repository and, next to it, the Perimeter at the commit the harness targets:

```
git clone https://github.com/quanticsoul4772/tinfoil-perimeter-harness
git clone https://github.com/tinfoilsh/confidential-agent-monitor perimeter
git -C perimeter checkout f3cbf08f2959782e496a37b97cda0b94497e4def
cd tinfoil-perimeter-harness
```

## Usage

From the repository root:

```
bash scripts/run-all.sh "$PWD/../perimeter" out
```

`run-all.sh` writes the Go workspace files that join the harness modules with the Perimeter checkout, builds and tests the three commands, then runs them. Each command writes a results file and a summary to `out/`:

- `failclosed`: `results.jsonl`, `summary.md`
- `sdkcheck-tinfoil`: `tinfoil-sdk-results.jsonl`, `tinfoil-sdk-summary.md`
- `sdkcheck`: `sdk-results.jsonl`, `sdk-summary.md`

Exit status: 0 if no check failed, 1 if any check failed, 2 if a run could not start or the arguments are wrong. The script exits with the highest status of the three commands.

The tests of the two SDK commands read the Perimeter checkout from `PERIMETER_CHECKOUT`. Set it when running `go test` directly instead of through the script.

## Project layout

| Path | Contents |
|---|---|
| `harness/oracle/` | Expected outcomes: the stored catalog, violating cases, end-to-end cases |
| `harness/matchcheck/`, `harness/policycheck/`, `harness/e2e/` | The three `failclosed` check groups |
| `harness/inventory/` | Preset comparison with vendor API specifications |
| `harness/report/` | Records, verdicts, commit check, summaries |
| `harness/cmd/failclosed/` | The `failclosed` command |
| `sdkcore/` | Code shared by the SDK commands: call tables and their generator, request capture, connection settings, build-list comparison, records |
| `sdktinfoil/` | The `sdkcheck-tinfoil` command and the Tinfoil SDK call table |
| `sdkharness/sdk/` | One folder per vendor SDK |
| `sdkharness/attest/`, `sdkharness/mcpcheck/` | The attestation and MCP groups |
| `sdkharness/cmd/sdkcheck/` | The `sdkcheck` command |
| `scripts/` | `run-all.sh` and the workspace setup scripts |
| `docs/` | Research, spec inputs and a run record (index in `docs/README.md`) |
| `specs/` | Specifications, plans, record schemas and decisions |

## Documentation

- [docs/README.md](docs/README.md): the research behind the expectations, open questions about the Perimeter, the spec inputs and a run record.
- [specs/README.md](specs/README.md): the specifications, where to start in them, and what the other spec files are.

## Results

Findings from the runs against Perimeter commit `f3cbf08`, with the Perimeter source lines behind each: [specs/003-sdk-coverage/findings.md](specs/003-sdk-coverage/findings.md).

## License

MIT. See [LICENSE](LICENSE).
