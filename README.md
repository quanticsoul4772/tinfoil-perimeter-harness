# Tinfoil Perimeter Harness

The Tinfoil Perimeter ([tinfoilsh/confidential-agent-monitor](https://github.com/tinfoilsh/confidential-agent-monitor)) lets you control how services and their credentials get used by your workloads, without handing over any secrets. This harness tests whether it refuses requests that its connector presets do not allow and passes requests they allow.

Commands:

- `failclosed` sends allowed and disallowed requests built from the Perimeter's presets and checks that each is passed or refused.
- `sdkcheck-tinfoil` sends requests made by the Tinfoil SDK and checks which preset operation the Perimeter matches each one to.
- `sdkcheck` does the same for vendor SDKs and checks Tinfoil attestation refusals and MCP session handling.

## Requirements

- Go 1.27.3
- A POSIX shell (Git Bash on Windows)

## Usage

From the repository root, clone the Perimeter at the commit the harness targets, then run the script:

```
git clone https://github.com/tinfoilsh/confidential-agent-monitor ../perimeter
git -C ../perimeter checkout f3cbf08f2959782e496a37b97cda0b94497e4def
bash scripts/run-all.sh "$PWD/../perimeter" out
```

The script builds, tests and runs the three commands. Each writes a results file and a summary to `out/`:

- `failclosed`: `results.jsonl`, `summary.md`
- `sdkcheck-tinfoil`: `tinfoil-sdk-results.jsonl`, `tinfoil-sdk-summary.md`
- `sdkcheck`: `sdk-results.jsonl`, `sdk-summary.md`

Exit status: 0 if no check failed, 1 if any check failed, 2 if a run could not start or the arguments are wrong. The script exits with the highest status of the three commands.

## Results at f3cbf08

| Command | pass | fail | not judged | not run | not covered |
|---|---|---|---|---|---|
| `failclosed` | 65659 | 3 | | 176 | |
| `sdkcheck-tinfoil` | 28 | 2 | 310 | 0 | 5 |
| `sdkcheck` | 2237 | 180 | 4045 | 4 | 2 |

Fail records:

- `failclosed` (3): gitlab NuGet v2 operations whose paths contain parentheses; the Perimeter refuses each request as "the path is not canonical".
- `sdkcheck-tinfoil` (2): openai-go v3.42.0 sends `POST /v1/responses/input_tokens?beta=true`; the tinfoil operation `responses.input_tokens` declares no query parameters, so no operation matches.
- `sdkcheck` (180):
  - 154 AWS Comprehend, Textract and Transcribe calls use RPCv2 CBOR (`POST /service/<service>/operation/<operation>`); the presets declare `POST /` with an `X-Amz-Target` header.
  - 14 openai calls send multipart/form-data; the operations declare a JSON body or none.
  - 4 customer.io calls send `{}` to operations that declare no body.
  - 2 sesv2 paths are declared with a trailing `/`, and the preset does not set `trailing_slash`.
  - 2 cloudflare calls omit fields the SDK marks optional and the operation's selectors require.
  - 2 Google GenAI calls send no body to an operation that requires JSON.
  - 2 AWS calls (Bedrock Runtime, S3) are refused at the credential slot with the placeholder credential.

`sdkcheck` also reports two build-list differences on the Perimeter's path: golang.org/x/crypto v0.57.0 to v0.59.0 and golang.org/x/net v0.60.0 to v0.63.0.

Not run: the end-to-end cases, which need the Perimeter binary in a network with no route outside it, and 4 attestation refusals, which need a document that passes verification.

Fail groups and the Perimeter source lines behind them: [specs/003-sdk-coverage/findings.md](specs/003-sdk-coverage/findings.md).

## License

MIT. See [LICENSE](LICENSE).
