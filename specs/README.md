# Specifications

The harness was specified and built with [spec-kit](https://github.com/github/spec-kit) through Claude Code. Each folder holds one specification.

| Folder | What it specifies |
|---|---|
| `001-perimeter-failclosed-harness/` | The first attempt at the `failclosed` specification, superseded by 002 (see its `SUPERSEDED.md`) |
| `002-perimeter-failclosed-harness/` | The `failclosed` command |
| `003-sdk-coverage/` | The `sdkcheck-tinfoil` and `sdkcheck` commands |

## Where to start

In 002 and 003:

1. `spec.md`, which opens with a summary in plain terms and the terms it uses.
2. `contracts/`: the command-line contract (`cli.md`) and the JSON schema of the result records.
3. In 003, `findings.md` and `findings-2.md`: each group of fail records from the runs, with its cause and the Perimeter source lines behind it.

## Other files

- `plan.md`, `research.md`, `data-model.md`, `tasks.md`, `quickstart.md` and `checklists/`: the spec-kit plan, research notes, data model, task list, validation steps and requirement checklists.
- `recount.md`, `recount-2.md` and `recount-3.md` (003): counts of the SDK call tables.
- `decisions.md`, `status.md` and `evidence-f3cbf08.md`: the build record of the Claude Code sessions that built the harness. Each choice made during the build is recorded in `decisions.md`, and `status.md` records each session run. References such as "GOAL 14" name those session runs.

## Tooling

`.specify/` holds the spec-kit templates and the project constitution (`.specify/memory/constitution.md`). `.claude/skills/speckit-*` holds the spec-kit commands as Claude Code skills.