# Tinfoil Perimeter Harness

This harness checks whether Tinfoil's Perimeter
([tinfoilsh/confidential-agent-monitor](https://github.com/tinfoilsh/confidential-agent-monitor), commit `f3cbf08`)
fails closed: whether it refuses requests that its connector presets do not allow, before they reach the outside
service and without the owner's credential attached, and lets allowed requests through. Every check is tied to a
written finding about the Perimeter's code. It has three commands:
- `failclosed` sends requests built from the Perimeter's own presets, ones that should be refused and ones that
  should pass, and confirms each is refused or passes.
- `sdkcheck-tinfoil` sends requests produced by the Tinfoil SDK through the Perimeter's request capture and matching
  and compares the operation each request is judged as with the operation the preset declares.
- `sdkcheck` does the same for vendor SDKs, produces the Tinfoil attestation refusals that can be reached without a
  real enclave, and checks the Perimeter's MCP session gating, token placement, scope selection and pinning.

## Requirements

- Go 1.27.3.
- A POSIX shell (Git Bash on Windows).
- A clone of the Perimeter checked out at `f3cbf08f2959782e496a37b97cda0b94497e4def`:

```sh
git clone https://github.com/tinfoilsh/confidential-agent-monitor "$PERIMETER_CHECKOUT"
git -C "$PERIMETER_CHECKOUT" checkout f3cbf08f2959782e496a37b97cda0b94497e4def
```

## Usage

From the repository root:

```sh
bash scripts/run-all.sh "$PERIMETER_CHECKOUT" out/run1
```

`scripts/run-all.sh` runs the two workspace scripts, builds and tests the three commands, and then runs them in
order, printing each step. The commands write into the output folder:
- `failclosed`: `results.jsonl` and `summary.md`.
- `sdkcheck-tinfoil`: `tinfoil-sdk-results.jsonl` and `tinfoil-sdk-summary.md`.
- `sdkcheck`: `sdk-results.jsonl` and `sdk-summary.md`.

Each command exits 0 when every result passed or was not run or not judged for a reason its specification allows, 1
on any failure (for `sdkcheck` and `sdkcheck-tinfoil` also on a record that fails schema validation, a commit
mismatch or build-list drift on the Perimeter's path), and 2 when the run could not start or the command line is
wrong, and `scripts/run-all.sh` exits with the highest exit status of the three runs.

## Documentation

- [specs/002-perimeter-failclosed-harness/spec.md](specs/002-perimeter-failclosed-harness/spec.md)
- [specs/003-sdk-coverage/spec.md](specs/003-sdk-coverage/spec.md)

## License

MIT. See [LICENSE](LICENSE).
