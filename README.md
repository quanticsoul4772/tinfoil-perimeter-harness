# Tinfoil Perimeter Harness

This harness tests whether the Tinfoil Perimeter ([tinfoilsh/confidential-agent-monitor](https://github.com/tinfoilsh/confidential-agent-monitor)) refuses requests that its connector presets do not allow and passes requests they allow.

From the Perimeter's README: "A **Perimeter** lets you control how services and their credentials get used by your workloads, without handing over any secrets."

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

## License

MIT. See [LICENSE](LICENSE).
