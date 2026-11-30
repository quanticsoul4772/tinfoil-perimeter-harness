# Documentation

## Research

- [research/perimeter-harness-research.md](research/perimeter-harness-research.md): research on the Perimeter at commit `f3cbf08`, done before the harness was specified. It covers the pin, an inventory of the presets and operations, the matching rules, the denial paths, the policy decision table and the build. Each finding has an ID, such as F-G1-07, and cites the Perimeter source by file and line. The `failclosed` expectations cite these IDs.
- [research/sdk-coverage-research.md](research/sdk-coverage-research.md): research for the SDK commands. It covers which SDKs serve which presets, the request capture path, the Tinfoil SDK, Tinfoil attestation verification, the MCP Go SDK and how expected operations are derived. Its findings are F-S1-01 to F-S6-09.

## Questions about the Perimeter

- [Questions for Tinfoil (G1)](research/perimeter-harness-research.md#questions-for-tinfoil-g1): open questions about the Perimeter's matching rules at `f3cbf08`, including places where its preset README and its code differ (Q-G1-1 to Q-G1-6).

## Spec inputs

- [spec-inputs/perimeter-harness-spec-input.md](spec-inputs/perimeter-harness-spec-input.md): the input given to spec-kit for the `failclosed` specification ([specs/002-perimeter-failclosed-harness](../specs/002-perimeter-failclosed-harness/spec.md)).
- [spec-inputs/sdk-coverage-spec-input.md](spec-inputs/sdk-coverage-spec-input.md): the input given to spec-kit for the SDK coverage specification ([specs/003-sdk-coverage](../specs/003-sdk-coverage/spec.md)).

## Run record

- [RESULTS.md](RESULTS.md): one `failclosed` run at harness commit `23b4c9f` against Perimeter commit `f3cbf08`, with its counts and a check of each count against the run's output.