# Perimeter fail-closed harness

This repository tests Tinfoil's Perimeter (github.com/tinfoilsh/confidential-agent-monitor) at commit
`f3cbf08f2959782e496a37b97cda0b94497e4def`. It runs the Perimeter's own code in process and records, for each check,
what the Perimeter was expected to do and what it did. It has three commands:

- `failclosed` (Go module `harness/`) checks the request matching of every HTTP and GraphQL preset operation, and the
  policy defaults for requests that no grant covers.
- `sdkcheck-tinfoil` (Go module `sdktinfoil/`) sends every call of the Tinfoil SDK (openai-go v3.42.0, the client
  tinfoil-go embeds) through the tinfoil preset and checks which operation the Perimeter matches.
- `sdkcheck` (Go module `sdkharness/`) runs three groups: `sdk` sends the calls of nine vendor SDKs (anthropic, openai,
  cloudflare, cohere, gitlab, customer.io, Google API, Google GenAI, AWS) through their presets; `attestation`
  produces the Tinfoil attestation refusals that a stub server can cause; `mcp` checks the MCP session's tool-call
  gating, token placement, scope selection and tool pinning.

Every expected result comes from the Perimeter's source or catalog at f3cbf08; the research behind each expectation is
in [docs/research](docs/research). No check sends a request outside the process.

## Results at f3cbf08

Counts from one run of all three commands into one output folder.

| Command and group | Records | pass | fail | not_judged | not_run | not_covered |
|---|---|---|---|---|---|---|
| `failclosed` matcher | 65,794 | 65,654 | 3 | - | 137 | - |
| `failclosed` policy-direct | 5 | 5 | 0 | - | 0 | - |
| `failclosed` end-to-end | 39 | 0 | 0 | - | 39 | - |
| `sdkcheck-tinfoil` | 345 | 28 | 2 | 310 | 0 | 5 |
| `sdkcheck` sdk | 6,431 | 2,205 | 180 | 4,045 | 0 | 1 |
| `sdkcheck` attestation | 10 | 6 | 0 | 0 | 4 | 0 |
| `sdkcheck` mcp | 27 | 26 | 0 | 0 | 0 | 1 |

- `pass` and `fail` compare the Perimeter's verdict with the expected one.
- `not_judged` records have no single expected operation to compare with: the SDK endpoint matches several preset
  operations or none (the Perimeter's verdict is recorded), the preset's shipped connection settings do not serve
  the SDK's host (not sent with those settings; the call is sent with test-supplied settings and recorded
  separately), or the request with an unrecognized key was refused at the credential slot before any operation was
  matched (the refusal is recorded).
- `not_run` records carry the reason the check could not run (see "What is not tested" below for the end-to-end and
  attestation ones; the 137 matcher ones are listed by reason in [RESULTS.md](RESULTS.md#not_run-records-by-reason)).
- `not_covered`: tinfoil operations no SDK call reaches (5), google_ads, which has no package in the Google API SDK
  (1), and tinfoil_websearch, whose catalog has no MCP connection (1).

All three commands exit with status 1 at f3cbf08 because fail records exist; `sdkcheck` also reports two build-list
differences on the Perimeter's path (below).

## Findings

Each line is one Perimeter behaviour that produced fail records, with the record count and the evidence.

- gitlab: three preset operations whose paths contain a literal backslash are refused with "the path is not
  canonical" (3 records; [RESULTS.md](RESULTS.md#fail-records)).
- AWS Comprehend, Textract and Transcribe: the pinned SDKs send RPCv2 CBOR requests
  (`POST /service/<service>/operation/<operation>`) while the presets describe the awsJson protocol (`POST /` with an
  `X-Amz-Target` header), so no operation matches (154 records;
  [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- AWS SES v2: `GetEmailAddressInsights` and `GetMessageInsights` have preset paths ending in `/`, the SDK sends the
  path without it, and the preset does not accept both spellings (2 records;
  [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- openai: seven methods (audio voices, image edits with and without streaming, skills, video create, edit and extend)
  send `multipart/form-data`, which matches no operation, since the operations accept a JSON body or no body (14
  records; [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- cloudflare: the account profile update operation requires `business_email` and `business_name`, which the SDK
  treats as optional (2 records; [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- customer.io: suppress and unsuppress always send the JSON body `{}`, and the operations accept no body (4 records;
  [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- Google GenAI: creating a file search store without options sends no body, and the operation requires a JSON body
  (2 records; [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- Tinfoil SDK: the token-count call sends `POST /v1/responses/input_tokens?beta=true`, and the operation declares no
  query parameters (2 records; [findings.md](specs/003-sdk-coverage/findings.md#fail-record-groups-in-outg14)).
- s3: `ListBuckets` with the connection's own placeholder key is refused, because the shipped connection's credential
  slot covers only the path `/example-bucket` and `ListBuckets` is `GET /` (1 record;
  [findings-2.md](specs/003-sdk-coverage/findings-2.md#placeholder-variant-refusals-fail-records)).
- Bedrock: `InvokeModelWithBidirectionalStream` signs its body as a stream (`STREAMING-AWS4-HMAC-SHA256-EVENTS`), and
  the SigV4 credential slot refuses streaming signatures (1 record;
  [findings-2.md](specs/003-sdk-coverage/findings-2.md#placeholder-variant-refusals-fail-records)).

Also recorded:

- 1,221 AWS requests sent with an unrecognized access key are refused at the credential slot with "this SigV4 origin
  accepts only the signature its slot places", before any operation is matched; they are recorded not judged, counted
  per preset ([findings-2.md](specs/003-sdk-coverage/findings-2.md#unrecognized-variant-refusals-one-group-not-judged)).
- `sdkcheck` builds with golang.org/x/crypto v0.59.0 and golang.org/x/net v0.63.0, the versions
  google.golang.org/api v0.317.0 requires (openai-go v3.108.0 requires v0.58.0 and v0.62.0, also above the
  Perimeter's), where the Perimeter's own build uses v0.57.0 and v0.60.0; the summary marks both as drift on the
  Perimeter's path ([findings.md](specs/003-sdk-coverage/findings.md)).

## What is not tested

- The 39 end-to-end cases, which send requests through a built Perimeter binary. They need a network with no route
  outside the test network, which the Windows host these results come from could not provide without administrator
  rights or a container; they are recorded not run.
- The 4 attestation refusals that guard the enclave's identity: an invalid TLS key in a verified document, an expired
  document, an enclave key that differs from the attested one, and a request to another origin. Each needs an
  attestation document that passes verification, and each fetch carries a fresh random nonce the document must be
  bound to, so a stub cannot produce one; they are recorded not run. The 6 refusals that pass cover broken fetches (no
  key, untrusted certificate, error status, cut-off or oversized body, and bytes that fail parsing before any
  signature is checked), not a forged or tampered document.
- MCP gating through the Perimeter's own policy engine. The MCP checks use a gate written in the harness: they show
  the facts the Perimeter's MCP session gives the gate and the blocked result a refused call returns, not which calls
  the Perimeter's policies refuse.
- Tinfoil requests with encrypted bodies: the Tinfoil SDK calls are plain requests.

## Requirements

- Go 1.27.3.
- A checkout of the Perimeter at commit f3cbf08:

  ```sh
  git clone https://github.com/tinfoilsh/confidential-agent-monitor "$PERIMETER_CHECKOUT"
  git -C "$PERIMETER_CHECKOUT" checkout f3cbf08f2959782e496a37b97cda0b94497e4def
  ```

- A POSIX shell (on Windows, Git Bash).

## Commands

Run from the repository root. Set the three variables first; the commands below use them as written.

```sh
export PERIMETER_CHECKOUT=/path/to/confidential-agent-monitor   # the checkout at f3cbf08
export GO=go                                                     # a Go 1.27.3 go command
export OUT=out/run1                                              # output folder for this run

# Workspace files (not committed): go.work for failclosed; .scratch/go.work.003 and .scratch/go.work.003-tinfoil
# for sdkcheck and sdkcheck-tinfoil. The two spec 003 files are separate because the Perimeter's connector/tinfoil
# module requires a newer openai-go than the Tinfoil SDK client this repository pins.
scripts/make-go-work.sh "$PERIMETER_CHECKOUT"
scripts/make-go-work-003.sh "$PERIMETER_CHECKOUT"

# Build
GOWORK="$PWD/go.work" "$GO" build -o .scratch/bin/ ./harness/cmd/failclosed
GOWORK="$PWD/.scratch/go.work.003-tinfoil" "$GO" build -o .scratch/bin/ ./sdktinfoil/cmd/sdkcheck-tinfoil
GOWORK="$PWD/.scratch/go.work.003" "$GO" build -o .scratch/bin/ ./sdkharness/cmd/sdkcheck

# Test
GOWORK="$PWD/go.work" "$GO" test -count=1 ./harness/...
GOWORK="$PWD/.scratch/go.work.003-tinfoil" "$GO" test -count=1 ./sdktinfoil/...
GOWORK="$PWD/.scratch/go.work.003" "$GO" test -count=1 ./sdkcore/... ./sdkharness/...

# Run: failclosed first, then sdkcheck-tinfoil, then sdkcheck (it reads sdkcheck-tinfoil's results from the same
# folder for the checks counted across both)
.scratch/bin/failclosed run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
.scratch/bin/sdkcheck-tinfoil run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
.scratch/bin/sdkcheck run --perimeter "$PERIMETER_CHECKOUT" --out "$OUT"
```

`sdkcheck` runs all three groups unless `--groups` names a subset (`--groups sdk,attestation,mcp`). The commands find
the catalog, schemas and workspace files from the working directory, and compare their build list with the
Perimeter's using the Go toolchain they were built with. `failclosed` also builds a Perimeter binary into
`$OUT/bin/`. To keep Go's caches inside the repository, also export `GOMODCACHE`, `GOCACHE`, `GOTMPDIR`, `TMP` and
`TEMP` pointing into `.scratch/`.

Exit status, for each command: 1 when any record is `fail` (and, for `sdkcheck` and `sdkcheck-tinfoil`, when a record
does not match the record schema, the checkout is not at f3cbf08, a build-list difference is on the Perimeter's path,
or a request went to an address the run does not serve; for `failclosed`, when a check did not run for a reason other
than the allowed ones); 2 when the run cannot start or the command line is wrong; 0 otherwise.

## Output files

The commands write into `$OUT` (`out/` is not committed):

- `results.jsonl` (`failclosed`): one JSON record per check, with preset, operation, expected and observed result,
  outcome, reason and the Perimeter commit; schema in
  [specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json](specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json).
- `summary.md` (`failclosed`): the commits compared, catalog differences, totals, and counts per research finding.
- `tinfoil-sdk-results.jsonl` and `tinfoil-sdk-summary.md` (`sdkcheck-tinfoil`), `sdk-results.jsonl` and
  `sdk-summary.md` (`sdkcheck`): one JSON record per SDK call, attestation refusal or MCP case, with the SDK method
  and version, preset, credential variant, connection settings, expected and observed result; schema in
  [specs/003-sdk-coverage/contracts/sdk-result-record.schema.json](specs/003-sdk-coverage/contracts/sdk-result-record.schema.json).
  Each summary gives counts per group, per SDK or preset and per connection settings, the checks of the
  specification with their counts, every fail record, and the build-list differences with the Perimeter's.
- `$OUT/bin/perimeter.exe` (`failclosed`, on Windows): the Perimeter binary built from the checkout.

The `sdkcheck` commands do not change `failclosed`'s files when they share the folder.

## Repository layout

| Path | Content |
|---|---|
| `harness/` | `failclosed`: in-process matcher and policy checks, end-to-end cases, report writer, and the stored f3cbf08 catalog (`harness/oracle/`) |
| `sdkcore/` | shared code for the SDK checks: call tables, the in-process capture server, expected operations from the catalog, connection settings, build-list comparison, record writer; `sdkcore/cmd/sdkcalls` generates the call tables from the pinned SDK source |
| `sdktinfoil/` | `sdkcheck-tinfoil` and the Tinfoil SDK call table |
| `sdkharness/` | `sdkcheck`: the vendor SDK calls (`sdkharness/sdk/`), the attestation stub and checks (`sdkharness/attest/`), the MCP checks (`sdkharness/mcpcheck/`) |
| `scripts/` | the workspace-file scripts and the generators of the SDK argument builders |
| `specs/` | specifications, plans, tasks, decisions and status |
| `docs/research/` | the research the expectations cite |
| `RESULTS.md` | the counts of a `failclosed` run at f3cbf08, with its fail records and not-run reasons |

## Specifications, decisions and research

- `failclosed`: [specs/002-perimeter-failclosed-harness/](specs/002-perimeter-failclosed-harness/) (spec.md,
  plan.md, tasks.md, decisions.md, status.md).
- `sdkcheck` and `sdkcheck-tinfoil`: [specs/003-sdk-coverage/](specs/003-sdk-coverage/) (spec.md, plan.md, tasks.md,
  decisions.md, status.md; the classified fail records in findings.md and findings-2.md; the call-table counts in
  recount-3.md).
- Research: [docs/research/perimeter-harness-research.md](docs/research/perimeter-harness-research.md) for
  `failclosed` and [docs/research/sdk-coverage-research.md](docs/research/sdk-coverage-research.md) for the SDK,
  attestation and MCP checks.

## License

MIT; see [LICENSE](LICENSE).
