# Status: 003 SDK coverage

## Specification run (2026-11-29)

Branch `003-sdk-coverage` from a91c451 (D-SP-01). Source: `D:\Projects\tinfoil\sdk-coverage-spec-input.md`. Every
choice was made through parallax and is recorded in decisions.md; no decide lead was under 10 points. This file holds
one phase table, written after the last analyze run (decisions.md D-ST-02; earlier versions in git history, b38a03c
and d644dfb). In this project the spec-kit commands are the skills `.claude/skills/speckit-*/SKILL.md` installed by
spec-kit 1.4.0's claude integration (`.specify/integrations/claude.manifest.json`); the "Produced by" column names the
command run for each phase (decisions.md, Evidence for goal item 6).

| Phase | Exit criterion | Produced by (spec-kit command and its script output) | Evidence | Result |
|---|---|---|---|---|
| Specify | spec.md written from the spec input; quality checklist passes | `/speckit-specify`: `resolve-template.ps1 spec-template -Json` returned the spec template; the command writes spec.md (SKILL.md step 7) and checklists/requirements.md (step 8a) | spec.md; checklists/requirements.md 16/16 | pass |
| Spec input clarifications | the spec input's 5 open items answered by parallax decide, recorded in decisions.md and shown in spec.md | `/speckit-specify` clarification handling (SKILL.md step 8c), answers from parallax decide (CLAUDE.md: do not ask the user) | decisions.md D-SP-02 to D-SP-06 (leads 23, 40, 24, 43, 26); spec.md Clarifications, spec input items 1 to 5 | pass |
| Clarify | answers written into spec.md; no [NEEDS CLARIFICATION] marker | `/speckit-clarify`: `check-prerequisites.ps1 -Json -PathsOnly` returned FEATURE_SPEC; the command writes the Clarifications section (SKILL.md step 6) | spec.md Clarifications (clarify session, D-CL-01 to D-CL-04); `grep -c "NEEDS CLARIFICATION" spec.md`: 0 | pass |
| Assumptions | G8, G9 and GitHub posting recorded as Assumptions, not decided | `/speckit-specify` (Assumptions section of the spec template) | spec.md Assumptions | pass |
| Constitution | principle IV covers spec 003's scope; amended through the constitution command with a version bump | `/speckit-constitution`: `resolve-template.ps1 constitution-template -Json` returned the template; the command writes the constitution (SKILL.md step 6) | `.specify/memory/constitution.md` 1.0.0 → 1.1.0 (IV Scoped v1 → Scoped Coverage); decisions.md D-CO-01 | pass |
| Plan | plan.md with research.md, data-model.md, contracts/, quickstart.md; constitution check passes before and after design | `/speckit-plan`: `setup-plan.ps1 -Json` output "Copied plan template to ...\specs\003-sdk-coverage\plan.md"; the command generates research.md (Phase 0) and data-model.md, contracts/, quickstart.md (Phase 1; SKILL.md lines 68-69) | plan.md Constitution Check (all pass); decisions.md D-PL-01 to D-PL-08, D-AN-01 | pass |
| Checklist | requirements-quality checklist generated | `/speckit-checklist`: `check-prerequisites.ps1 -Json -Template checklist-template` returned the checklist template; the command creates the file under checklists/ (SKILL.md step 6) | checklists/traceability.md (33 items, reviewer-owned); follow-ups D-CK-01, spec FR-021 to FR-023, SC-016, SC-017 | pass |
| Tasks | every functional requirement maps to at least one task; every success criterion is a count or pass/fail | `/speckit-tasks`: `setup-tasks.ps1 -Json` returned TASKS_TEMPLATE_CONTENT; the command generates tasks.md (SKILL.md step 4) | tasks.md Requirement Coverage 23/23 FR; analyze run 5 grounded_verify supported, 0 findings | pass |
| Analyze | last run 0 CRITICAL and 0 HIGH, within 5 runs | `/speckit-analyze`, 5 runs, each with `check-prerequisites.ps1 -Json -RequireSpec -RequireTasks -IncludeTasks` | run 1: 4 HIGH (fixed, D-AN-01); run 2: 1 MEDIUM (fixed); run 3: 0 HIGH; run 4: 1 MEDIUM (fixed); run 5 of 5: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 1 LOW (decisions.md Analyze) | pass |
| Part 1 record | RESULTS.md check covers every value shared with summary.md | `scripts/check-results.py` | RESULTS.md check section, 25 lines "equal True", ALL EQUAL (spec 002 decisions.md D-G5-02, merged at bedb6e9) | pass |

### Deviations from the workspace rules (CLAUDE.md)

- During Part 1 (spec 002), the go test and failclosed run logs were written to `out/g5-test.log` and `out/g5-run.log`
  instead of `.scratch\` ("Scratch output goes to `.scratch\`"). Both are under `out/`, which is not committed;
  RESULTS.md cites `out/g5-test.log`.
- The constitution's Sync Impact Report comment is kept in the committed file, as in version 1.0.0.

### Not in this run

- Implementation of spec 003 (tasks T001-T047 unchecked).
