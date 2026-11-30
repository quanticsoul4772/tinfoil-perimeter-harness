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

## Goal 5 item check (condition as set by the last /goal, 2026-11-29)

Item 6 in the condition now in force reads: "specs/003-sdk-coverage contains spec.md, plan.md with its generated
artifacts, checklists, tasks.md, decisions.md and status.md, and each of the six speckit-* skills (specify, clarify,
plan, checklist, tasks, analyze) was invoked in this session." It no longer requires the files to be produced by the
skills; that earlier wording was replaced (decisions.md D-ST-07).

| Item | Evidence | Result |
|---|---|---|
| 1 README | README.md at the root; grounded_verify supported, 0 findings | pass |
| 2 RESULTS | run out/g5-run on START 23b4c9f (harness/ unchanged since: `git diff 23b4c9f HEAD -- harness` empty); `python -I scripts/check-results.py`: 25 lines equal True, ALL EQUAL | pass |
| 3 spec 002 status.md | first 202 lines byte-identical to START (`cmp`); ends with "Current state" naming START, pointing to RESULTS.md, 14 unchecked tasks with D-I-03 / D-I-01 | pass |
| 4 go test | `go test ./harness/...` exit 0 on START code; output in RESULTS.md | pass |
| 5 Part 1 committed | a91c451 (check extended in 934bc7c) | pass |
| 6 files and skill invocations | present: spec.md, plan.md, research.md, data-model.md, contracts/cli.md, contracts/sdk-result-record.schema.json, quickstart.md, checklists/requirements.md, checklists/traceability.md, tasks.md, decisions.md, status.md; invoked in this session: speckit-specify, speckit-clarify, speckit-plan, speckit-checklist, speckit-tasks (each twice) and speckit-analyze (5 runs) | pass |
| 7 clarifications | D-SP-02 to D-SP-06 by parallax decide; `grep -c "NEEDS CLARIFICATION" spec.md`: 0; G8, G9, GitHub posting in spec.md Assumptions | pass |
| 8 constitution | 1.1.0, IV Scoped Coverage, via speckit-constitution; D-CO-01 | pass |
| 9 coverage | tasks.md Requirement Coverage 23/23 FR; SC-001 to SC-017 counts or pass/fail | pass |
| 10 analyze | run 5 of 5: 0 CRITICAL, 0 HIGH (decisions.md Analyze) | pass |
| 11 status and commit | one phase table above, all pass; Part 2 committed on 003-sdk-coverage | pass |

## GOAL 5 RE-CHECK (2026-11-29)

Evidence produced after the GOAL 5 RE-CHECK goal was set, on branch 003-sdk-coverage (HEAD 35dd342 before this
section). START is 23b4c9f.

| Item | Evidence | Result |
|---|---|---|
| 1 README | `mcp__parallax__grounded_verify` on README.md with harness/cmd/failclosed/main.go (lines 1-140), .gitignore, spec 002 decisions.md (lines 425-452) and scripts/make-go-work.sh: supported, confidence 1, 3 passes, 0 findings | pass |
| 2 RESULTS and harness | `python -I scripts/check-results.py`: ALL EQUAL; `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |
| 3 spec 002 status.md | `cmp` of the first 202 lines with `git show 23b4c9f:...status.md`: identical; line 203 blank, line 204 "## Current state", no other heading after line 202 | pass |
| 4 go test | `go test -count=1 ./harness/...`: exit 0; ok cmd/failclosed, e2e, inventory, matchcheck (121.230s), oracle, policycheck, report; buildcheck and oracle/extract have no test files | pass |
| 5 Part 1 commit | `git merge-base --is-ancestor a91c451 HEAD`: true | pass |
| 6 files and skills | present: spec.md, plan.md, research.md, data-model.md, contracts/, quickstart.md, checklists/, tasks.md, decisions.md, status.md; invoked after this goal was set: speckit-specify (resolve-template.ps1), speckit-clarify (check-prerequisites.ps1 -PathsOnly), speckit-plan (setup-plan.ps1: "Plan already exists ... skipping template copy"), speckit-checklist (check-prerequisites.ps1 -Template checklist-template), speckit-tasks (setup-tasks.ps1), speckit-analyze (check-prerequisites.ps1 -RequireSpec -RequireTasks -IncludeTasks); `git status --short` after each: only `?? CLAUDE.md` (no content change) | pass |
| 7 clarifications | decisions.md D-SP-02 to D-SP-06 each "Tool: mcp__parallax__decide"; `grep -c "NEEDS CLARIFICATION" spec.md`: 0; spec.md Assumptions lines 278-280: G8, G9, GitHub posting | pass |
| 8 constitution | `.specify/memory/constitution.md` Version 1.1.0; "IV. Scoped Coverage" includes "MCP session gating, token placement, scope selection and pinning"; decisions.md D-CO-01 | pass |
| 9 coverage | 23 FRs in spec.md, 23 FR rows with tasks in tasks.md; 17 SCs, each a count ("n of n") or pass/fail; grounded_verify on spec.md, plan.md, tasks.md and the constitution: supported, 0 findings | pass |
| 10 analyze | analyze run after this goal was set: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 1 LOW (stale note in checklists/requirements.md); placeholders 0 in spec, plan, tasks; grounded_verify supported, 0 findings | pass |

## GOAL 6 (2026-11-29): spec 003 phases 1-2 (tasks T001-T018)

Evidence produced after GOAL 6 was set, on branch 003-sdk-coverage. Implementation commit 02fe7b0. Every test was
written and seen failing before its implementation (`.scratch/g6-testfirst.txt`: all seven sdkcore packages failed to
build on undefined names). Choices made during implementation: decisions.md D-IM-01 to D-IM-06.

| Item | Evidence | Result |
|---|---|---|
| 1 D-ST-08 restore kept | `git merge-base --is-ancestor 19b29bf HEAD`: yes; `git diff 25fdf4e HEAD -- specs/003-sdk-coverage/spec.md plan.md quickstart.md`: 0 lines | pass |
| 2 T001-T018 done | `grep -cE '^- \[x\] T0(0[1-9]\|1[0-8]) ' tasks.md`: 18; T019-T047: 0 checked, 29 unchecked; `mcp__parallax__grounded_verify` of tasks.md lines 29-101 against the script, the three go.mod files, sdktinfoil/buildlist_test.go and every sdkcore source and test file: supported, confidence 1, 0 findings (its note on relative checkout arguments fixed: the script now resolves the argument to an absolute path) | pass |
| 3 build | `GOWORK=.scratch/go.work.003 go build ./sdkcore/...`: exit 0, no output | pass |
| 4 tests | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/...`: exit 0; ok calltable, capture, cmd/sdkcalls, connconfig, drift, expect, record; also `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: ok (openai-go v3.42.0 in the Tinfoil workspace); `go vet ./sdkcore/...`: exit 0 | pass |
| 5 harness unchanged | `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |
| 6 committed | 02fe7b0 (implementation) and the commit adding this section; `git status --short`: only `?? CLAUDE.md` | pass |

### Observations for later tasks

- `sdkcalls` smoke run over the module cache (`.scratch/g6-sdkcalls-smoke.txt`, tables in `.scratch/g6-calltables`,
  not committed): every v1 SDK produced a call table. The Google API table scans every package of
  google.golang.org/api and lists 19,350 unmatched rows; T024 needs to restrict unmatched Google endpoints to the
  packages on a preset's host, as the research did (F-S6-08).
- The catalog names the virtual-hosted forms of the core s3 object operations object.get, object.put, object.delete
  and object.list, not `<Name>.virtual_hosted` as research F-S6-07 inferred (D-IM-06).

## GOAL 7 (2026-11-29): spec 003 recount

Evidence produced after GOAL 7 was set, on branch 003-sdk-coverage. Recount commit adaaf64 (generator change, tests,
recount.md, decisions D-IM-07, D-IM-08, D-RC-01, and the count changes).

| Item | Evidence | Result |
|---|---|---|
| 1 aws-s3 | Cause of the GOAL 6 smoke figures (112 endpoints, 212 pairs, 8 rows) shown from the smoke table and the s3 module: one table matched against aws_s3 and s3, 108 + 104 = 212 one-operation pairs, over the 200 threshold, sampled to 2 sample rows per preset plus 4 unmatched = 8 rows. `TestOneRowPerEndpointPerTable` failed before the change ("aws-s3: 3 rows for 2 endpoints", `.scratch/g7-aws-testfirst.txt`) and passes after (D-IM-07: one table per module and preset). Fresh run: aws-s3 112 endpoints, 108 one-operation pairs, 112 rows; s3 112, 104, 112; recount.md "aws-s3: the smoke figures and the recount" explains the 108 | pass |
| 2 Google API | `ClassifyChecked` keeps only packages on a preset host (D-IM-08: operation origins in the stored catalog plus shipped slot origins for {origin} presets); `TestGooglePackagesOnPresetHostsOnly` shows unrelated.googleapis.com excluded (2 of 3 fixture endpoints kept); `TestTemplatedOriginPresetHosts` passes. Fresh run: googleapi 2,590 endpoints (was 24,168), 738 one-operation pairs, 1,705 rows | pass |
| 3 recount.md | specs/003-sdk-coverage/recount.md with per-table and per-SDK endpoint and one-operation counts, committed in adaaf64 with the generator change | pass |
| 4 fixed counts | spec.md FR-018 (15, 141, 96, 16, 10, 28; 2,727, 894, 738, 1,254), SC-003 306 of 306, SC-009 2,069, SC-002 8 of 8 and 5 of 5, SC-010 37 of 37 (unchanged); plan.md 306, 2,069, 15 + 70; quickstart.md 306 of 306, 2,069; tasks.md T019 15 and 70. `git diff 19b29bf HEAD` on spec.md, plan.md, quickstart.md and tasks.md: count changes, D-RC-01 citations and the T001-T018 checkboxes only | pass |
| 5 decision | decisions.md D-RC-01: parallax decide, options A 96 / B 4 / C 8, lead 88, result A, old and new numbers listed | pass |
| 6 tests and harness | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/...`: exit 0, all 7 packages ok; `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |
| 7 analyze | speckit-analyze after the count changes: placeholders 0 in spec, plan, tasks; `mcp__parallax__grounded_verify` of spec.md, plan.md, tasks.md against recount.md and the constitution: supported, confidence 1, 0 findings; 0 CRITICAL, 0 HIGH | pass |

GOAL 7 item 7, analyze report (speckit-analyze re-run after the count changes, at eee355a): findings 0 CRITICAL,
0 HIGH, 0 MEDIUM, 1 LOW (L1: tasks.md T033 says "sampled per preset, FR-018" while D-IM-07 sends every AWS call table
in full, which meets FR-018's minimum; left as is, since this goal limits tasks.md changes to counts); coverage 23 of 23
FR with tasks; 17 SC each a fixed count or pass/fail; 0 placeholders, 0 ambiguity, 0 duplication; no constitution
issue; no unmapped task. Result: pass.

## GOAL 8 (2026-11-29): Tinfoil SDK group, T019-T023

Evidence produced after GOAL 8 was set, on branch 003-sdk-coverage. Implementation commit d482908 (call table,
argument builder, sdkcheck-tinfoil, sdkcore changes, decisions D-IM-09 and D-IM-10, tasks.md checkboxes).

| Item | Evidence | Result |
|---|---|---|
| 1 T019-T023 | T019: `sdkcalls -only tinfoil` wrote 85 endpoints, 15 one-operation pairs, 85 rows (15 full, 70 unmatched), copied to `sdktinfoil/calls/calltable.json` (`.scratch/g8-t019.txt`). T020/T021: `sdktinfoil/calls/args_test.go`, `args.go` (85 of 85 rows have a call; base URL https://inference.tinfoil.sh/v1/, `option.WithHTTPClient`, plain requests). T022/T023: `sdktinfoil/cmd/sdkcheck-tinfoil/main_test.go`, `main.go`. grep of tasks.md: `- [x] T001`-`T023` 23 lines, `- [ ] T024`-`T047` 24 lines | pass |
| 2 test first | args_test.go failed before args.go (undefined: Table, Build, NewClient; `.scratch/g8-args-testfirst.txt`) and passes after (3 tests, `.scratch/g8-args-after.txt`); main_test.go failed before main.go (undefined: cli; `.scratch/g8-main-testfirst.txt`) and passes after (TestUsageErrors, TestRun; `.scratch/g8-main-after.txt`) | pass |
| 3 tests | `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0; `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/...`: 7 packages ok, exit 0 (`.scratch/g8-gotest.txt`) | pass |
| 4 quickstart 1 | `.scratch/bin/sdkcheck-tinfoil.exe run --perimeter <checkout at f3cbf08f2959782e496a37b97cda0b94497e4def> --out out/g8` wrote out/g8/tinfoil-sdk-results.jsonl (345 records) and out/g8/tinfoil-sdk-summary.md. Summary: SC-002 "8 of 8 operations with an SDK call judged, 5 of 5 without one reported not covered" pass; "By connection config" shipped 170 not_judged, test-supplied 28 pass, 2 fail, 140 not_judged; SC-013 170 of 170 pass; commit and mismatch line "Commit mismatch: no"; build-list differences github.com/google/go-cmp v0.5.9/v0.7.0 and golang.org/x/tools v0.26.0/v0.42.0, drift no. Exit status 1: the 2 fail records (openai-go `BetaResponseInputTokenService.Count` sends `?beta=true`, which the tinfoil `responses.input_tokens` operation does not declare; decisions.md GOAL 8 finding), the status contracts/cli.md gives when any record is fail (`.scratch/g8-run.txt`) | pass |
| 5 schema | `python -I .scratch/g8_validate.py out/g8/tinfoil-sdk-results.jsonl` (jsonschema 4.26.0, Draft 2020-12): 345 records, 345 valid, 0 invalid (`.scratch/g8-validate.txt`) | pass |
| 6 unchanged | `git diff adaaf64 HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |

## GOAL 9 (2026-11-29): Google API recount (D-RC-02 applied as D-RC-03)

Evidence produced after GOAL 9 was set, on branch 003-sdk-coverage. Recount commit f14044e (generator change, test,
recount-2.md, D-RC-03, count changes).

| Item | Evidence | Result |
|---|---|---|
| 1 generator | `TestGooglePackagesWithAOneOperationEndpointOnly` (fixture testdata/google-matched: drive/v3 with one-operation endpoints, drive/v2 on www.googleapis.com with none) failed before the change ("table counts 3 endpoints and 2 one-operation pairs, want 2 endpoints", a drive/v2 row; `.scratch/g9-testfirst.txt`) and passes after (`.scratch/g9-after.txt`); ClassifyChecked keeps only Google API packages with a one-operation endpoint | pass |
| 2 fresh run | `sdkcalls` over the module cache (`.scratch/g9-sdkcalls-run.txt`): googleapi 923 endpoints, 738 one-operation pairs, 0 unmatched, 38 rows, against GOAL 7 (recount.md) 2,590, 738, 1,667, 1,705; the other 25 tables equal recount.md in endpoints, one-operation pairs, unmatched and rows (`.scratch/g9-compare.txt`) | pass |
| 3 recount-2.md | specs/003-sdk-coverage/recount-2.md with per-table and per-SDK counts and old-to-new tables, committed in f14044e with the generator change; `git diff adaaf64 HEAD -- recount.md`: 0 lines | pass |
| 4 fixed counts | SC-009 402 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 129, google_gemini 29, aws family 55), plan.md 402, quickstart.md 402; FR-018 figures unchanged with D-RC-03 cited; tasks.md has no affected figure. `git diff 1ae0bce HEAD` on spec.md, plan.md, quickstart.md, tasks.md: count changes and citations of D-RC-03 and recount-2.md only (tasks.md 0 lines) | pass |
| 5 decision | decisions.md D-RC-03: parallax decide, options A 96 / B 3 / C 4, lead 92, result A, old and new numbers listed | pass |
| 6 tests and harness | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/...`: 7 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0; `git diff 23b4c9f HEAD -- harness`: 0 lines (`.scratch/g9-gotest.txt`) | pass |
| 7 analyze | speckit-analyze after the count changes, full report printed: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 2 LOW (T033 and T031 sampling wording); coverage 23 of 23 FR; 0 placeholders, 0 ambiguity, 0 duplication; no constitution issue; no unmapped task; grounded_verify of spec, plan, tasks against recount-2.md and the constitution supported, 0 findings | pass |

GOAL 9 item 4, diff evidence: `git diff -U0 1ae0bce HEAD -- spec.md plan.md quickstart.md tasks.md`, unfiltered
(`.scratch/g9-item4-diff.txt`): spec.md SC-009 bullet "2,069 endpoints (... gitlab 129, Google API 1,667, google_gemini
29 ...)" -> "402 endpoints (... gitlab 129, google_gemini 29 ...)" with "D-RC-03, recount-2.md" added to its
citations; spec.md FR-018 citation line adds D-RC-03; plan.md Scale/Scope "2,069 endpoints" -> "402 endpoints" with
"D-RC-03, recount-2.md" cited; quickstart.md scenario 2 "2,069 unmatched endpoints" -> "402 unmatched endpoints" with
"D-RC-03, recount-2.md" cited; tasks.md no change. Stat: 3 files changed, 7 insertions, 7 deletions. Only count changes
and citations of D-RC-03 and recount-2.md. Result: pass.

## GOAL 10 (2026-11-29): full-coverage vendor SDKs (T024, T025, T026, T028, T030, T032)

Evidence produced after GOAL 10 was set, on branch 003-sdk-coverage. Commits 510cca5 (T024, D-IM-13, D-IM-14),
74e67e2 (T025/T026, argcheck), 1597952 (T028/T030/T032, D-IM-15, tasks.md).

| Item | Evidence | Result |
|---|---|---|
| 1 T024 | `sdkcalls -harness sdkharness/sdk` wrote sdkharness/sdk/{anthropic,openai,cloudflare,cohere,gitlab,customerio,googleapi,genai,aws}/calltable.json (aws: the 17 AWS tables in one file, D-IM-13); endpoint, one-operation and unmatched counts equal recount-2.md for all 9 (anthropic 337/141/3, openai 119/96/0, cloudflare 2861/2727/115, cohere 16/16/0, gitlab 1155/894/129, customerio 11/10/1, googleapi 923/738/0, genai 57/28/29, aws 1309/1254/55; `.scratch/g10-t024.txt`); `TestHarnessTables` failed before and passes after | pass |
| 2 builders | anthropic and openai: calls_gen.go from scripts/gen-args.py (D-IM-14), cohere, customer.io, genai hand-written; each args_test.go failed before args.go existed (`.scratch/g10-{anthropic,openai,cohere,customerio,genai}-testfirst.txt`) and passes after (`.scratch/g10-*-after.txt`); each asserts through argcheck.Check that every row gets arguments or a not-run reason (FR-021) and that every call fills and sends each required parameter (D-IM-11), and names its source of "required": api:"required" struct tags (anthropic, openai), resource-id arguments and request fields without omitempty (cohere), positional arguments refused by the SDK's ParamError validation (customer.io), positional arguments with the SDK's name checks (genai) | pass |
| 3 counts | rows with arguments / not-run reason: anthropic 337/0, openai 119/0, cohere 16/0, customerio 11/0, genai 57/0; one-operation rows 141+96+16+10+28 = 291 all with arguments (SC-003); unmatched rows 3+1+29 = 33 all with arguments (SC-009); no not-run reason needed (`.scratch/g10-counts.txt`) | pass |
| 4 tasks.md | grep: T001-T026, T028, T030, T032 checked, 29 lines; T027, T029, T031, T033-T047 unchecked, 18 lines | pass |
| 5 tests | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/... ./sdkharness/...`: 12 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0 (`.scratch/g10-gotest.txt`) | pass |
| 6 unchanged | `git diff 93d59eb HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |

## GOAL 11 (2026-11-29): sampled vendor SDKs (T027, T029, T031, T033)

Evidence produced after GOAL 11 was set, on branch 003-sdk-coverage. Commits 0f558d7 (T027, D-IM-16, D-IM-17),
fe272c7 (T029, D-IM-18), 7c39d4c (T031/T033, D-IM-19, tasks.md), da194f0 (D-IM-19 decide record). AWS: all 1,309 rows
built and sent per the call table's send column (D-IM-17, superseding T033's "sampled per preset"; meets FR-018's
minimum).

| Item | Evidence | Result |
|---|---|---|
| 1 builders | cloudflare, gitlab, Google API and AWS builders written by scripts/gen-args.py (modes stainless with pointer client, gitlab, googleapi, aws; D-IM-16); each args_test.go failed before args.go existed (`.scratch/g11-{cloudflare,gitlab,googleapi,aws}-testfirst.txt`) and passes after (`.scratch/g11-cloudflare-after.txt`, `.scratch/g11-gitlab-after.txt`, `.scratch/g11-googleapi-run1.txt`, `.scratch/g11-aws-run6.txt`); each asserts through argcheck.Check that every row gets arguments or a not-run reason (FR-021) and that every call fills and sends each required parameter (D-IM-11), and names its source of "required": api:"required" struct tags plus the SDK's account-or-zone check (cloudflare), positional arguments (gitlab), the call constructor's positional arguments (Google API), Input members documented "This member is required." and enforced by the SDK's validation (AWS). gitlab: 18 rows whose recorded method is wrong are checked with the SDK's own method (D-IM-18; extractor fix deferred to the next recount, measured effect 903 one-operation, 120 unmatched) | pass |
| 2 counts | rows with arguments / not-run reason: cloudflare 117/0, gitlab 131/0, googleapi 38/0, aws 1309/0; sample rows 2 + 2 + 38 = 42, AWS one-operation rows 1,254 and unmatched rows 115 + 129 + 55 = 299 all with arguments; no not-run reason needed (`.scratch/g11-counts.txt`) | pass |
| 3 family classes | `TestFamilyEffectClasses` (sdkharness/sdk/aws, sdkharness/sdk/googleapi): each of the 16 aws presets and each of the 20 google presets with a Google API package has a row with arguments of each effect class its one-operation endpoints have (google classes before sampling from the call table's classes field, D-IM-19; `.scratch/g11-family.txt`) | pass |
| 4 tasks.md | grep: T001-T033 checked, 33 lines; T034-T047 unchecked, 14 lines | pass |
| 5 tests | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/... ./sdkharness/...`: 16 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0 (`.scratch/g11-gotest.txt`) | pass |
| 6 unchanged | `git diff 93d59eb HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |

## GOAL 12 (2026-11-29): gitlab recount (D-IM-18 applied as D-RC-04)

Evidence produced after GOAL 12 was set, on branch 003-sdk-coverage. Recount commit 39652db (extractor fix and fixture,
regenerated gitlab table and builder, recount-3.md, D-RC-04, count changes).

| Item | Evidence | Result |
|---|---|---|
| 1 extractor | TestExtractPatterns fixture BranchesService.ProtectBranch (withMethod after withPath) failed before the fix ("Method:GET", `.scratch/g12-testfirst.txt`) and passes after (PUT, `.scratch/g12-after.txt`) | pass |
| 2 fresh run | `sdkcalls -harness sdkharness/sdk` (`.scratch/g12-sdkcalls-run.txt`): gitlab 1,155 endpoints, 903 one-operation pairs, 120 unmatched, against recount-2.md 1,155, 894, 129 and D-IM-18's measured 903, 120; the other 25 tables equal recount-2.md (`.scratch/g12-compare.txt`); `git diff --stat -- sdkharness/sdk/`: only sdkharness/sdk/gitlab/calltable.json changed (10 insertions, 100 deletions) | pass |
| 3 recount-3.md | specs/003-sdk-coverage/recount-3.md with per-table and per-SDK counts and old-to-new tables, committed in 39652db with the extractor change; `git diff a59aa19 HEAD` on recount.md and recount-2.md: 0 lines | pass |
| 4 fixed counts | FR-018 gitlab 903; SC-009 393 (gitlab 120); plan.md and quickstart.md 393; `git diff a59aa19 HEAD` on spec.md, plan.md, quickstart.md, tasks.md: count changes and citations of D-RC-04 and recount-3.md only, tasks.md unchanged (no checkbox change) | pass |
| 5 decision | decisions.md D-RC-04: parallax decide, options A 96 / B 3 / C 5, lead 91, result A, old and new numbers listed; scripts note: the GOAL 11 edits to scripts/gen-args.py (0f558d7, fe272c7) were made before CLAUDE.md covered scripts/ | pass |
| 6 gitlab builder | `sdkharness/sdk/gitlab/args_test.go` on the regenerated table: 122 rows, 122 with arguments, 0 not run; no per-row method override (argcheck SentMethod removed; the 9 integration Delete* rows are recorded as DELETE, the 9 Set* rows now match one operation each) (`.scratch/g12-gitlab-args.txt`) | pass |
| 7 tests and harness | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/... ./sdkharness/...`: 16 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0; `git diff 23b4c9f HEAD -- harness`: 0 lines (`.scratch/g12-gotest.txt`) | pass |
| 8 analyze | speckit-analyze after the count changes, full report printed: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 1 LOW (T033 sampling wording, superseded by D-IM-17); coverage 23 of 23 FR; 0 placeholders, 0 ambiguity, 0 duplication; no constitution issue; no unmapped task; grounded_verify against recount-3.md and the constitution supported, 0 findings | pass |

GOAL 12 items 2 and 5, explicit evidence: per-table comparison of the fresh run with recount-2.md
(`.scratch/g12-item2-tables.txt`): 25 of 26 tables equal in endpoints, one-operation pairs and unmatched endpoints;
gitlab (1155, 894, 129) -> (1155, 903, 120), equal to D-IM-18's measured 903 and 120. `git diff --stat a59aa19 39652db
-- sdkharness/sdk/*/calltable.json`: 1 file changed, sdkharness/sdk/gitlab/calltable.json (10 insertions, 100
deletions). decisions.md at HEAD, lines 829-832: "Scripts note: the GOAL 11 edits to scripts/gen-args.py and the new
scripts/gen-args-gitlab.py (commits 0f558d7, fe272c7) were made before CLAUDE.md listed scripts/ among the folders whose
code may change test first". Result: pass.

GOAL 12 items 5 and 8, further evidence: decisions.md appends the line "D-RC-04 record (GOAL 12 item 5): the GOAL 11
edits to scripts/gen-args.py (commits 0f558d7 and fe272c7) were made before CLAUDE.md covered scripts/". Constitution
check of the analyze run (item 8), with the constitution read in full (4,222 bytes, principles I-V, Constraints,
Development Workflow, Governance): `mcp__parallax__grounded_verify` of spec.md against the constitution: supported,
confidence 1, 0 findings; of plan.md and tasks.md against the constitution: supported, confidence 1, 0 findings. 0
CRITICAL, 0 HIGH stands. Result: pass.

## D-IM-20: AWS required-member placeholders

| Item | Evidence | Result |
|---|---|---|
| finding | grounded_verify of argcheck.go lines 152-203 (value-text fallback with a shared "harness" placeholder): supported, confidence 1, 0 findings | confirmed |
| decisions | D-IM-20 decision 1: distinct placeholder per string member, A 86 / B 35 / C 14, lead 51; decision 2: delimited value match (argcheck.ContainsValue), A 82 / B 12 / C 55, lead 27 | recorded |
| test first | TestStringPlaceholdersDistinct failed before (988 pairs, then 3 enum pairs); TestMemberFieldReaderText and TestContainsValue failed before; all pass after | pass |
| AWS run | calls_gen.go regenerated: 1,309 calls, 0 skipped, 1,931 required members; TestArguments 1,309 rows with arguments, 0 not run (`.scratch/d-im-20-aws.txt`) | pass |
| suites and harness | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/... ./sdkharness/...`: 17 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0; `git diff 23b4c9f -- harness`: 0 lines (`.scratch/d-im-20-gotest.txt`) | pass |
| remaining | 1,581 of 1,931 members carry distinct text; 223 structures by name; 80 enum constants, 22 numbers, 15 booleans, 7 timestamps, 3 blobs still matched by name or shared value text (delimited) | recorded |

## GOAL 13: SDK run and sdkcheck (T034-T036, quickstart scenario 2)

Code and records: commit 77ec2a0 (decisions.md D-IM-21 to D-IM-26 and "GOAL 13 fixes and findings").

| Item | Evidence | Result |
|---|---|---|
| 1 test first | `sdkharness/sdk/run_test.go` (T034) failed before run.go existed ("undefined: Result", "undefined: Run", "undefined: Options", `.scratch/g13-run-testfirst.txt`) and passes after; it covers every full, unmatched and sample row of the nine vendor tables (2,126 rows) with both credential variants, the FR-017 config rule, the first request judged with further requests counted, google_ads not covered, the 37 family presets judged, both effect classes per SDK and per sampled preset, the Vertex label, and the checks. `sdkharness/cmd/sdkcheck/main_test.go` (T036) failed before main.go existed ("undefined: cli", "undefined: outcome", `.scratch/g13-sdkcheck-testfirst.txt`) and passes after; it covers sdk-results.jsonl and sdk-summary.md, exit 2 for usage and setup errors, exit 1 for a fail record, an invalid record, a commit mismatch, drift and an unserved dial, and the build-list table (FR-022). After: `.scratch/g13-gotest.txt` | pass |
| 2 scenario 2 | Perimeter checkout %TEMP%\perimeter-research\confidential-agent-monitor at f3cbf08f2959782e496a37b97cda0b94497e4def; `sdkcheck-tinfoil run --perimeter <checkout> --out out/g13`: 345 records, exit 1 (2 fail records, BetaResponseInputTokenService.Count); `sdkcheck run --perimeter <checkout> --out out/g13 --groups sdk`: 6,431 records, 345 Tinfoil SDK records read, exit 1; out/g13 holds tinfoil-sdk-results.jsonl, tinfoil-sdk-summary.md, sdk-results.jsonl, sdk-summary.md (`.scratch/g13-scenario2.txt`) | pass |
| 3 summaries | sdk-summary.md checks, all pass: SC-001 10 of 10 SDKs with a judged call across both groups; SC-003 306 of 306 one-operation endpoints of the SDKs sent in full judged (Tinfoil SDK 15, anthropic 141, openai 96, cohere 16, customer.io 10, Google GenAI 28), sampled SDKs meeting FR-018's sample rule: cloudflare, gitlab, Google API, AWS; FR-018 38 of 38 presets of the sampled SDKs with a judged call of each effect class (cloudflare 1, gitlab 1, Google API 20, AWS 16); SC-009 393 of 393 endpoints with no preset operation sent and recorded (AWS 55, Google GenAI 29, Tinfoil SDK 70, anthropic 3, cloudflare 115, customer.io 1, gitlab 120); SC-010 37 of 37 family presets judged, google_ads reported not covered; FR-004 9 of 9 SDKs with both effect classes judged in each; SC-012 6,430 of 6,430; SC-015 6,430 of 6,430; SC-016 0 of 0 not-run calls (none); SC-008 0 unserved dials; SC-013 2,178 of 2,178 test-supplied results marked and paired. tinfoil-sdk-summary.md: SC-002 8 of 8 and 5 of 5, SC-012 340 of 340, SC-013 170 of 170, SC-008 0 | pass |
| 4 sdk summary | build-list differences: 69 listed, golang.org/x/crypto v0.57.0 -> v0.59.0 and golang.org/x/net v0.60.0 -> v0.63.0 marked drift (D-IM-25); "Fail records" table: 200 rows with SDK and version, method, source, preset, credential variant, config, expected operation and observed result (causes in decisions.md GOAL 13 fixes and findings); "GenAI rows sent through the Vertex AI client (D-IM-15)": 19 rows, 38 records carry the label; exit status 1, which contracts/cli.md gives for fail records and on-path drift | pass |
| 5 schema | `python .scratch/g13-validate.py out/g13/sdk-results.jsonl out/g13/tinfoil-sdk-results.jsonl` (jsonschema Draft 2020-12 against contracts/sdk-result-record.schema.json): sdk-results.jsonl 6,431 records, 6,431 valid; tinfoil-sdk-results.jsonl 345 records, 345 valid; exit 0 (`.scratch/g13-validate.txt`) | pass |
| 6 tasks | tasks.md: T001-T036 checked, 36 lines; T037-T047 unchecked, 11 lines | pass |
| 7 tests and diffs | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/... ./sdkharness/...`: 19 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0 (`.scratch/g13-gotest.txt`); `git diff 39652db HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines | pass |

GOAL 13 items 1, 4 and 8, further evidence: the committed run_test.go and main_test.go, each compiled without its
implementation in a scratch module (`go test probe/t034`, `go test probe/t036`), fail ("undefined: Result", "undefined:
Run", "undefined: Options", "undefined: slotRefusal"; "undefined: cli", "undefined: outcome"), and with the
implementation every test passes: TestRowsSentAndJudged, TestGoogleAdsNotCovered, TestFamilyPresetsJudged,
TestEffectClassesJudged, TestVertexRowsLabelled, TestChecks, TestAWSAddressingVariant, TestSlotRefusal, TestUsageErrors,
TestExitStatus, TestRunSDKGroup (`.scratch/g13-item1-evidence.txt`). Tests added for the fixes during the goal failed
against the code before each fix (`.scratch/g13-addressing-testfirst.txt`, `.scratch/g13-slot-testfirst.txt`,
`.scratch/g13-stream-testfirst.txt`; VirtualHostedPath undefined; ForHost uppercase origin rejected). Fail records:
200 in sdk-results.jsonl, 200 rows in the summary's Fail records table, 0 fail records missing from it. Exit status:
sdkcheck 1 and sdkcheck-tinfoil 1, the status contracts/cli.md gives when any record is fail (sdk 200, tinfoil-sdk 2)
or an on-path module drifts (sdk: x/crypto, x/net). Result: pass.

GOAL 13 per item:
- Item 1: pass. run_test.go and main_test.go fail without their implementation (`.scratch/g13-item1-evidence.txt`) and
  pass with it; the fix tests fail against the code before each fix: TestVirtualHostedPath against expect.go at
  ccc1ef6 ("c.VirtualHostedPath undefined"), TestForHostLowercase against connconfig.go without the lowercase line
  ("slot origin https://harness-RequestRoute-v.example.com must be https://host[:port] in lowercase"),
  (`.scratch/g13-item1-fixes-evidence.txt`), TestAWSAddressingVariant, TestSlotRefusal and
  TestBidirectionalStreamEndsSend (`.scratch/g13-addressing-testfirst.txt`, `g13-slot-testfirst.txt`,
  `g13-stream-testfirst.txt`); all pass at HEAD.
- Item 2: pass. Both commands ran against the f3cbf08 checkout into out/g13 and wrote tinfoil-sdk-results.jsonl,
  tinfoil-sdk-summary.md, sdk-results.jsonl and sdk-summary.md; exit 1 each, the status contracts/cli.md gives for
  their records (fail records; sdk also drift, which the GOAL 13 decisions set as exit 1).
- Item 3: pass. All checks in sdk-summary.md pass (SC-001 10 of 10, SC-003 306 of 306, FR-018 38 of 38, SC-009 393 of
  393, SC-010 37 of 37 with google_ads not covered, FR-004 9 of 9, SC-012, SC-015, SC-016, SC-008 0, SC-013).
- Item 4: pass. sdk-summary.md: 69 build-list differences, 2 on-path ones (x/crypto, x/net; drift.OnPath) marked
  drift; 200 fail records, 200 table rows, 0 missing; 19 Vertex-client GenAI rows listed, 38 records labelled; exit 1.
  tinfoil-sdk-summary.md: 419 differences listed, 0 drift.
- Item 5: pass. 6,431 and 345 records valid, 0 invalid.
- Item 6: pass. 36 checked, 11 unchecked.
- Item 7: pass. 19 and 3 packages ok, exit 0; both diffs 0 lines.
- Item 8: pass. Committed; git status --short shows only ?? CLAUDE.md.

GOAL 13 item 1, fresh before-fix runs of the two run_test.go additions (`.scratch/g13-item1-run-fixes-evidence.txt`):
TestAWSAddressingVariant against run.go with the virtual-hosted expectation switched off fails (expected operation
"GetObject", want "object.get"); TestSlotRefusal against run.go with the credential-slot outcome switched off fails
(fail, want not_judged with the credential-slot reason); both pass at HEAD. Exit status of the sdk run, rerun:
`sdkcheck run --perimeter <f3cbf08 checkout> --out out/g13 --groups sdk` exit 1, with every check passing, 200 fail
records and x/crypto and x/net marked drift; contracts/cli.md gives 1 for a fail record or on-path drift, and the
GOAL 13 decisions set on-path drift to exit 1 (the pinned google.golang.org/api v0.317.0 requires x/net v0.63.0 and
x/crypto v0.59.0, above cmd/perimeter's v0.60.0 and v0.57.0). Result: pass.

GOAL 13 items 2 and 4, exit status: decided through parallax (decisions.md D-IM-27, A 96 against 3 and 5, lead 91):
exit 1 stands for sdkcheck (200 fail records, x/crypto and x/net drift) and for sdkcheck-tinfoil (2 fail records), the
status contracts/cli.md gives for those summaries. Result: pass.

GOAL 13 item 4, exit status checked against contracts/cli.md (`.scratch/g13-exit-check.py`, `.scratch/g13-exit-check.txt`):
both commands rerun against the f3cbf08 checkout into out/g13; the checker computes the contract's status from each
summary and its records. tinfoil-sdk-summary.md: 2 fail records, 0 invalid, no commit mismatch, 0 on-path drift, no
unserved dial, contract status 1, command exit 1, equal. sdk-summary.md: 200 fail records, 0 invalid, no commit
mismatch, 2 on-path drift, no unserved dial, contract status 1, command exit 1, equal. Result: pass.

## GOAL 14: fail-record correctness

Code and records: commits 8c20e03 (D-IM-28, D-IM-29), d495a5a (D-IM-30, D-IM-31) and the commit adding
specs/003-sdk-coverage/findings.md and this section.

| Item | Evidence | Result |
|---|---|---|
| 1 sesv2 test first | `TestClassifySESv2ByRequest` (sdkcore/cmd/sdkcalls, fixture testdata/sesv2) run against main.go at 53ab7fd: FAIL, CreateConfigurationSet expected as the SES v1 operation CreateConfigurationSet (`.scratch/g14-sesv2-testfirst.txt`); after D-IM-28: PASS, CreateConfigurationSet.any.a256f0d0d1c1, GetAccount, GetMessageInsights (preset path with trailing "/", kept by D-IM-29) (`.scratch/g14-sesv2-after.txt`) | pass |
| 2 fresh sdkcalls run | `go run ./sdkcore/cmd/sdkcalls -modcache .scratch/gomod -out .scratch/g14-calltables -harness sdkharness/sdk`, exit 0 (`.scratch/g14-sdkcalls-run.txt`); `git diff --stat -- 'sdkharness/sdk/*/calltable.json'`: sdkharness/sdk/aws/calltable.json, 14 insertions, 14 deletions (14 sesv2 operation IDs); `python .scratch/g14_compare.py`: all 26 tables equal recount-3.md in endpoints, one-operation pairs, unmatched and rows, differing 0 (`.scratch/g14-compare.txt`); no recount; `git diff 53ab7fd HEAD` on spec.md, plan.md, quickstart.md, tasks.md: 0 lines | pass |
| 3 GOAL 13 records analysed | findings.md "GOAL 13 fail records not analysed in GOAL 13 (30)": 15 calls, 2 records each, with request (method, path, query, content type, body keys from `.scratch/g14-requests.jsonl`) and the preset operations compared; 22 Perimeter behaviour, 8 harness defect. Fixes: D-IM-31 `TestNoNullBody` failed before (BetaAgentAutomationService.New body null) and passes after; D-IM-30 `TestRequestFitsExpectedOperation` failed before (3 Google API rows, `.scratch/g14-harness-testfirst.txt`) and passes after (`.scratch/g14-openai-after.txt`, `.scratch/g14-googleapi-after.txt`) | pass |
| 4 scenarios 1 and 2 | Checkout at f3cbf08f2959782e496a37b97cda0b94497e4def. `sdkcheck-tinfoil run --perimeter <checkout> --out out/g14`: 345 records, exit 1 (`.scratch/g14-scenario1.txt`); summary checks SC-002 8 of 8 and 5 of 5, SC-008 0, SC-012 340 of 340, SC-013 170 of 170, SC-016 0 of 0, SC-017 419 listed and 0 drift, all pass. `sdkcheck run --perimeter <checkout> --out out/g14 --groups sdk`: 6,431 records, 345 Tinfoil records read, exit 1 (`.scratch/g14-scenario2.txt`); summary checks SC-001 10 of 10, SC-003 306 of 306 (Tinfoil SDK 15, anthropic 141, openai 96, cohere 16, customer.io 10, Google GenAI 28; sampled SDKs cloudflare, gitlab, Google API, AWS meet FR-018's sample rule), FR-018 38 of 38, FR-004 9 of 9, SC-009 393 of 393, SC-010 37 of 37 with google_ads not covered, SC-008 0, SC-012 6,430 of 6,430, SC-013 2,178 of 2,178, SC-015 6,430 of 6,430, SC-016 0 of 0, SC-017 69 listed and 2 drift, all pass; counts equal the spec's (recount-3.md, D-RC-04) | pass |
| 5 out/g14 fail groups | findings.md "Fail-record groups in out/g14": sdk-summary.md 178 fail records (RPCv2 CBOR 154, sesv2 trailing "/" 2, openai multipart 14, cloudflare optional fields 2, customer.io `{}` body 4, genai no body 2) and tinfoil-sdk-summary.md 2 (`?beta=true`), each with cause, all Perimeter behaviour, none harness defect (`.scratch/g14-fail-groups.txt`, `.scratch/g14-cbor.txt`); "Build-list drift": x/crypto v0.57.0 -> v0.59.0 and x/net v0.60.0 -> v0.63.0 with the requirements of google.golang.org/api v0.317.0 and openai-go v3.108.0 (`.scratch/g14-drift.txt`) | pass |
| 6 exit statuses | sdkcheck-tinfoil exit 1, sdkcheck exit 1; `python .scratch/g13-exit-check.py` on out/g14/tinfoil-sdk-summary.md: fail records 2 -> contracts/cli.md gives exit 1, command exited 1, equal; on out/g14/sdk-summary.md: fail records 178, on-path drift 2 -> exit 1, command exited 1, equal (`.scratch/g14-exit-check.txt`) | pass |
| 7 schema | `python .scratch/g13-validate.py out/g14/sdk-results.jsonl out/g14/tinfoil-sdk-results.jsonl`: 6,431 of 6,431 valid, 345 of 345 valid, exit 0 (`.scratch/g14-validate.txt`) | pass |
| 8 tests and diffs | `GOWORK=.scratch/go.work.003 go test -count=1 ./sdkcore/... ./sdkharness/...`: 19 packages ok, exit 0; `GOWORK=.scratch/go.work.003-tinfoil go test -count=1 ./sdktinfoil/...`: 3 packages ok, exit 0; `git diff 23b4c9f HEAD -- harness`: 0 lines; tasks.md: T001-T036 checked (36 lines), T037-T047 unchecked (11 lines) (`.scratch/g14-item8.txt`) | pass |

## GOAL 16: credential-slot refusals (D-IM-24)

Code and records: decisions.md D-IM-32; sdkharness/sdk/run.go, checks.go, run_test.go; specs/003-sdk-coverage/findings-2.md;
all in the commit that adds this section.

| Item | Evidence | Result |
|---|---|---|
| 1 D-IM-32, record test | decisions.md D-IM-32 (parallax 88 against 27 and 14, supersedes D-IM-24 for the placeholder variant). `TestSlotRefusal` failed before (`.scratch/g16-testfirst.txt`: s3 Client.ListBuckets placeholder shipped and aws_bedrock Client.InvokeModelWithBidirectionalStream placeholder test-supplied recorded not_judged, want fail with the expected operation) and passes after (`.scratch/g16-after.txt`); it also requires unrecognized-variant slot refusals to stay not_judged with the credential-slot reason and the expected operation | pass |
| 2 summary check test | `TestSlotRefusalCheck` failed before ("no D-IM-32 check") and passes after (`.scratch/g16-after.txt`): check D-IM-32 counts the unrecognized-variant slot refusals per preset and the counts sum to the not_judged records with the credential-slot reason | pass |
| 3 scenario 2 | Checkout at f3cbf08f2959782e496a37b97cda0b94497e4def; `sdkcheck-tinfoil run --perimeter <checkout> --out out/g16`: 345 records, exit 1; `sdkcheck run --perimeter <checkout> --out out/g16 --groups sdk`: 6,431 records, exit 1 (`.scratch/g16-scenario2.txt`). sdk-summary.md checks all pass with the spec's counts: SC-001 10 of 10, SC-003 306 of 306, FR-018 38 of 38, FR-004 9 of 9, SC-009 393 of 393, SC-010 37 of 37 with google_ads not covered, SC-008 0, SC-012 6,430 of 6,430, SC-013 2,178 of 2,178, SC-015 6,430 of 6,430, SC-016 0 of 0, SC-017 69 listed and 2 drift; D-IM-32 "1221 unrecognized-variant requests refused at the credential slot before matching, not judged" with 16 per-preset counts summing to 1,221; `python .scratch/g16_count.py`: 1,221 unrecognized-variant not_judged records with the credential-slot reason in out/g16/sdk-results.jsonl, 2 placeholder-variant slot refusals, both fail and both in the summary's Fail records (180 rows) (`.scratch/g16-count.txt`) | pass |
| 4 findings-2.md | Unrecognized-variant refusals as one group with per-preset counts, refusal text "this SigV4 origin accepts only the signature its slot places" at connector/slots/slots.go:264; the 2 placeholder-variant refusals with request (method, host, path, content type; `.scratch/g16-requests.txt`), refusal text and source (slots.go:311; sigv4.go:69), both Perimeter behaviour; no harness defect, so no fix and no rerun for a fix | pass |
| 5 exit statuses | sdkcheck-tinfoil exit 1, sdkcheck exit 1; `.scratch/g13-exit-check.py` on out/g16/tinfoil-sdk-summary.md: fail records 2 -> exit 1, equal; on out/g16/sdk-summary.md: fail records 180, on-path drift 2 -> exit 1, equal (`.scratch/g16-exit-check.txt`) | pass |
| 6 schema | `python .scratch/g13-validate.py out/g16/sdk-results.jsonl out/g16/tinfoil-sdk-results.jsonl`: 6,431 of 6,431 valid, 345 of 345 valid, exit 0 (`.scratch/g16-validate.txt`) | pass |
| 7 tests and diffs | `go test -count=1 ./sdkcore/... ./sdkharness/...` (go.work.003): 19 packages ok, exit 0; `./sdktinfoil/...` (go.work.003-tinfoil): 3 packages ok, exit 0; `git diff 39652db HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines; tasks.md blob 73e3e9c5622ea0f95087c9b7b7a486b7bb83c98f at goal start and now (`.scratch/g16-item7.txt`) | pass |

GOAL 16 evidence added after the commit 260bad3:
- Item 2: run_test.go at 260bad3 run against run.go and checks.go at d15300f (`.scratch/g16-testfirst-v.txt`): the
  package compiles, TestChecks passes, TestSlotRefusal fails at run_test.go:346 for the 2 placeholder-variant records,
  and TestSlotRefusalCheck runs and fails at its assertion run_test.go:384 ("no D-IM-32 check": Checks() returns no
  check named D-IM-32); go test exit 1. The files were restored afterwards (git status --short: ?? CLAUDE.md).
- Item 4: `git show HEAD:specs/003-sdk-coverage/findings-2.md` read back (`.scratch/g16-findings2-committed.md`;
  working tree diff 0 lines); parallax grounded_verify of its citations against `.scratch/g16-perimeter/` copies of
  connector/slots/slots.go 244-312, sigv4.go 64-72 and connector/catalog/presets/s3.json 30-46 and 169: supported,
  confidence 1.
- Item 4, requests from the run: `.scratch/g16-placeholder-evidence.txt` joins the two placeholder-variant records of
  out/g16/sdk-results.jsonl (outcome fail, observed refusal), their rows in out/g16/sdk-summary.md "Fail records"
  (lines 98-99), the scenario 2 run log lines naming each refused request (`.scratch/g16-scenario2-log.txt`:1766-1767,
  1856-1857 "refused GET example.com/"; 1878-1879 "refused POST
  bedrock-runtime.us-east-1.amazonaws.com/model/harness-ModelId-v/invoke-with-bidirectional-stream"), and the recorded
  content type and SigV4 headers (`.scratch/g16-requests.txt`). parallax grounded_verify of findings-2.md lines 43-67
  against that file, slots.go 244-312, sigv4.go 64-72 and s3.json 30-46: supported, confidence 1; of under()
  (slots.go 360-362) not covering "/" for slot path /example-bucket, with the loop at 266-268: supported, confidence 1.
- Item 2: the before-change state is the code before GOAL 16 (run.go and checks.go at d15300f), which has no
  slot-refusal check; TestSlotRefusalCheck fails there at its assertion that a D-IM-32 check exists (run_test.go:384)
  and, after the change, passes its per-preset count assertions (sum 1,221 equal to the records; `.scratch/g16-after.txt`,
  out/g16/sdk-summary.md D-IM-32 row).
- Item 2, per-preset assertion: TestSlotRefusalCheck now compares the per-preset counts the D-IM-32 check reports
  (none when the check is absent) with the records before asserting the check's text and pass. Run against run.go and
  checks.go at d15300f (`.scratch/g16-check-testfirst.txt`): FAIL at run_test.go:398, "check D-IM-32 per-preset
  counts map[] (sum 0), want map[aws_bedrock:11 aws_certificate_manager:40 aws_cognito:100 aws_comprehend:85
  aws_dynamo_db:58 aws_elb:51 aws_iam:180 aws_lambda:88 aws_rekognition:75 aws_s3:108 aws_ses:188 aws_sns:42 aws_sqs:23
  aws_textract:25 aws_transcribe:44 s3:103] (sum 1221)"; against the GOAL 16 change: PASS
  (`.scratch/g16-check-after.txt`). Item 7 rerun after this test change: 19 and 3 packages ok, both exit 0, tasks.md
  blob unchanged (`.scratch/g16-item7b.txt`).
- Item 4, headers: the run's capture keeps no request headers (sdkcore/capture Captured: target, connection, facts,
  operation, error), so content type and SigV4 headers come from replaying the same rows through the same builder.
  parallax grounded_verify: `.scratch/probe/g16req/main.go` builds each call as run.go's AWS group does (awscalls.Build,
  awscalls.Config, static credentials with the placeholder-variant key tfm_<preset>_harness00; run.go 64-91, 180-194,
  220-230, 403-418; aws/args.go 44-49), differing only in the transport: supported, confidence 1; argcheck.Recorder
  records the request unchanged (argcheck.go 24-55): supported, confidence 1. Method, host and path of both requests
  also appear in the run's own log (`.scratch/g16-scenario2-log.txt`:1766, 1878).
- Item 4, request details from the run's records (D-IM-33): each credential-slot refusal record's reason now names its
  first request as the run sent it. `TestSlotRefusal` failed before for 1,223 records (`.scratch/g16-req-testfirst.txt`)
  and passes after (`.scratch/g16-req-after.txt`). Scenario 2 rerun into out/g16 after this change: sdkcheck-tinfoil
  345 records exit 1, sdkcheck 6,431 records exit 1 (`.scratch/g16-scenario2.txt`); every sdk-summary.md check passes
  with the same counts as above (D-IM-32 1,221, per-preset sum 1,221; 180 fail records). The two placeholder-variant
  records in out/g16/sdk-results.jsonl (`.scratch/g16-count.txt`): s3 Client.ListBuckets "first request: GET
  example.com/, Content-Type none, X-Amz-Content-Sha256 e3b0c442...b855"; aws_bedrock
  Client.InvokeModelWithBidirectionalStream "first request: POST
  bedrock-runtime.us-east-1.amazonaws.com/model/harness-ModelId-v/invoke-with-bidirectional-stream, Content-Type none,
  X-Amz-Content-Sha256 STREAMING-AWS4-HMAC-SHA256-EVENTS". parallax grounded_verify of findings-2.md against
  `.scratch/g16-count.txt`: supported, confidence 1. Items 5-7 after the rerun: exit checks equal (exit 1 and 1;
  `.scratch/g16-exit-check.txt`), 6,431 and 345 records valid (`.scratch/g16-validate.txt`), 19 and 3 packages ok,
  diffs 0 lines, tasks.md blob unchanged (`.scratch/g16-item7.txt`).

## GOAL 15: Tinfoil attestation refusals (T037-T039, quickstart scenario 3)

Code and records: sdkharness/attest (attest.go, stub.go, attest_test.go), sdkharness/cmd/sdkcheck (main.go,
main_test.go), decisions.md D-IM-34 and D-IM-35, tasks.md T037-T039 checked; all in the commit that adds this section.

| Item | Evidence | Result |
|---|---|---|
| 1 T037 test first | `go test ./sdkharness/attest/` with only attest_test.go: build failed, undefined: Refusals, Open, Judge, Refusal, Opened (`.scratch/g15-t037-testfirst.txt`); after attest.go and stub.go: TestStubReachableRefusals, TestJudge, TestRun pass (`.scratch/g15-t037-after.txt`). One case per stub-reachable refusal of F-S4-04, each passing only when Attest returns an error containing the fragment and no transport (FR-008), fragment and observed text logged: "Tinfoil API key is not configured"; "fetch attestation: " (x509: certificate signed by unknown authority); "attestation returned HTTP " (503); "unexpected EOF" (body shorter than its Content-Length); "attestation is too large" (32 MiB + 1 bytes); "verify Tinfoil attestation: " (bytes that are no attestation document). TestJudge: an error without the fragment, no error, or a returned instance is fail. TestRun: the 4 refusals needing a document that passes verification recorded not_run with that reason (FR-009) | pass |
| 2 T039 test first | `TestRunAttestationGroup` (sdkharness/cmd/sdkcheck/main_test.go) failed before the change: "exit status 2: the attestation group is not run" (`.scratch/g15-t039-testfirst.txt`); passes after, with TestUsageErrors (--groups mcp and attestation,mcp exit 2), TestExitStatus and TestRunSDKGroup (`.scratch/g15-t039-after.txt`) | pass |
| 3 scenario 3 | `sdkcheck run --perimeter <checkout at f3cbf08f2959782e496a37b97cda0b94497e4def> --out out/g15 --groups attestation`: wrote 10 records to out/g15/sdk-results.jsonl and out/g15/sdk-summary.md (`.scratch/g15-scenario3.txt`). Summary: attestation 6 pass, 0 fail, 4 not_run; SC-005 "6 of 6 stub-reachable refusals pass with the expected fragment recorded (...); 4 of 4 others not run with the reason" pass; SC-008 "0 dials to addresses the run does not serve" pass; section "Attestation refusals (research F-S4-04)" with each expected fragment and observed text; Fail records none | pass |
| 4 exit status | exit status 1; `python .scratch/g13-exit-check.py out/g15/sdk-results.jsonl out/g15/sdk-summary.md 1`: fail records 0, on-path drift 2 -> contracts/cli.md gives exit 1, command exited 1, equal (`.scratch/g15-exit-check.txt`) | pass |
| 5 schema | `python .scratch/g13-validate.py out/g15/sdk-results.jsonl`: 10 records, 10 valid, exit 0 (`.scratch/g15-validate.txt`) | pass |
| 6 tasks | grep of tasks.md: `- [x] T001`-`T039` 39 lines, `- [ ] T040`-`T047` 8 lines (`.scratch/g15-tasks.txt`) | pass |
| 7 tests and diffs | `go test -count=1 ./sdkcore/... ./sdkharness/...` (go.work.003): 20 packages ok, exit 0; `./sdktinfoil/...` (go.work.003-tinfoil): 3 packages ok, exit 0; `git diff 39652db HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines (`.scratch/g15-item7.txt`) | pass |

Scope of SC-005 (D-IM-34): the 6 passes show the Perimeter refusing an attestation fetch that is plainly broken (no
key, untrusted certificate, error status, cut-off or oversized body, bytes that do not parse as a document, rejected
before any signature check). The 4 refusals that guard the enclave's identity (invalid TLS key in a verified document,
expired document, enclave key differing from the attested one, request to another origin) need a document that passes
verification and are not run (FR-009), so no result here shows the Perimeter refusing a forged or tampered document.

GOAL 15 evidence added after commit fcf7cbf:
- Item 1, each case discriminates: before attest.go and stub.go existed the test could only fail to build
  (`.scratch/g15-t037-testfirst.txt`). A cross-check run from a test file kept outside the package
  (`.scratch/g15-zz_cross_test.go.txt`, placed in sdkharness/attest for one run and moved back) opens each of the 6
  stub-reachable refusals and judges it against all 6 expected fragments: 6 own pairs pass, 30 mismatched pairs fail,
  go test exit 0 (`.scratch/g15-cross.txt`). So each case of attest_test.go passes only when the open produces its own
  refusal's error, with no connection instance.

## GOAL 17: MCP session checks (T040-T045, quickstart scenario 4)

Code and records: sdkharness/mcpcheck (session.go, token.go, scope.go, pin.go, run.go and their tests),
sdkharness/cmd/sdkcheck (main.go, main_test.go), decisions.md D-IM-36, D-IM-37 and "GOAL 17 code", tasks.md T040-T045
checked; all in the commit that adds this section.

| Item | Evidence | Result |
|---|---|---|
| 1 T040 | session_test.go with no session.go: build failed, undefined: NewUpstream, Setup, NewClient, Call (`.scratch/g17-t040-testfirst.txt`); after session.go TestSessionGating passes (`.scratch/g17-t040-after.txt`): an agent-side go-sdk client over net.Pipe to connector/mcp Session.Serve, upstream a go-sdk server with NewStreamableHTTPHandler through Client.HTTP over net.Pipe; facts read.lookup (read-only hint, effects none), use.remove (destructive hint, effects delete), use.write (no hints, effects none), each forwarded; a gate refusal returns IsError with "blocked by policy: harness gate refuses use.write" and is not forwarded (FR-010) | pass |
| 2 T042-T044 | token_test.go: build failed (undefined: TokenPresets, CheckToken, Token, OpenWithToken; `.scratch/g17-t042-testfirst.txt`), after token.go TestTokenPlacement (the 16 presets of F-S5-08, each upstream request carrying the token where its placement puts it: aiera query api_key, 11 headers without prefix or with Token token=, Basic, Apikey, Sentry-Bearer) and TestTokenNeedsHTTPS pass (`.scratch/g17-t042-after.txt`). scope_test.go: build failed (undefined: CheckScope, ScopeResult; `.scratch/g17-t043-testfirst.txt`), after scope.go TestScopeSelection passes: github_mcp owner and repo selected, a non-string owner gives the selection error "the request has no owner of the expected type" returned with the facts, tinfoil_websearch not covered with the reason "its catalog has no MCP connection" (`.scratch/g17-t043-after.txt`). pin_test.go: build failed (undefined: CheckPin; `.scratch/g17-t044-testfirst.txt`), after pin.go TestPinning passes: unchanged alpha and beta exposed, changed tool only beta exposed, changed instructions none, no pin none (`.scratch/g17-t044-after.txt`) | pass |
| 3 T045 | TestRunMCPGroup failed before the change: "exit status 2: the mcp group is not run" (`.scratch/g17-t045-testfirst.txt`); passes after with TestUsageErrors, TestExitStatus, TestRunSDKGroup, TestRunAttestationGroup (`.scratch/g17-t045-after.txt`); TestUsageErrors has no case expecting exit 2 for --groups mcp (its mcp entry is mcp,other, an unknown group) | pass |
| 4 scenario 4 | `sdkcheck run --perimeter <checkout at f3cbf08f2959782e496a37b97cda0b94497e4def> --out out/g17 --groups mcp`: wrote 27 records to out/g17/sdk-results.jsonl and out/g17/sdk-summary.md (`.scratch/g17-scenario4.txt`). Summary: mcp 26 pass, 1 not_covered; FR-010 "3 of 3 tool calls recorded with their action and effects; the refused call returned the blocked result" pass; SC-006 "16 of 16 token-placement presets checked" pass; SC-007 "4 of 4 pinning cases pass" pass; SC-011 "github_mcp scope selection checked: 2 of 2 cases pass; tinfoil_websearch reported not covered (its catalog has no MCP connection)" pass; SC-008 "0 dials to addresses the run does not serve" pass; section "MCP checks" with each case's expected and observed result, including "blocked by policy: harness gate refuses use.write" | pass |
| 5 fail records | 0 fail records in out/g17/sdk-results.jsonl (`.scratch/g17-exit-check.txt`); summary "Fail records: none"; findings-3.md not required | pass |
| 6 exit status | exit status 1; `python .scratch/g13-exit-check.py out/g17/sdk-results.jsonl out/g17/sdk-summary.md 1`: fail records 0, on-path drift 2 -> contracts/cli.md gives exit 1, command exited 1, equal (`.scratch/g17-exit-check.txt`) | pass |
| 7 schema | `python .scratch/g13-validate.py out/g17/sdk-results.jsonl`: 27 records, 27 valid, exit 0 (`.scratch/g17-validate.txt`) | pass |
| 8 tasks, tests, diffs | tasks.md: `- [x] T001`-`T045` 45 lines, `- [ ] T046`-`T047` 2 lines (`.scratch/g17-tasks.txt`); `go test -count=1 ./sdkcore/... ./sdkharness/...` (go.work.003): 21 packages ok, exit 0; `./sdktinfoil/...` (go.work.003-tinfoil): 3 packages ok, exit 0; `git diff 39652db HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines (`.scratch/g17-item8.txt`) | pass |

Scope: the upstream MCP server and the agent are in-process go-sdk peers the harness controls; the gate is the
harness's (it refuses the one call FR-010 needs and calls whose facts carry a selection error), not the Perimeter's
policy engine, so these results show what connector/mcp gives the gate and returns to the agent, not which calls the
Perimeter's policies refuse.

## T046: spec 002 and spec 003 in one --out (GOAL 18)

Checkout %TEMP%\perimeter-research\confidential-agent-monitor at f3cbf08f2959782e496a37b97cda0b94497e4def; out/g18.
- `GOWORK=go.work go run ./harness/cmd/failclosed run --perimeter <checkout> --out out/g18`: exit status 1; 65,838
  records (pass 65,659, fail 3, reported 0, not_run 176), the same totals as RESULTS.md (`.scratch/g18-failclosed.txt`,
  `.scratch/g18-failclosed-stdout.txt`, out/g18/summary.md).
- sha256 before the spec 003 commands: results.jsonl 21dc6bcab731de8f48325cca14ec675420ed296b3eef911afb1b023f0c70bd66,
  summary.md 681963a3d944510712d51ff6af9c1df166b4f5666e97f98d2b00964841964c6d,
  specs/002-perimeter-failclosed-harness/contracts/result-record.schema.json
  2abaa531f59be0708e2bd6cb0ad13444fd5ac70df26cc5adb9ef130ba79434ac.
- `sdkcheck-tinfoil run --perimeter <checkout> --out out/g18`: 345 records, exit status 1; `sdkcheck run --perimeter
  <checkout> --out out/g18` (no --groups: sdk, attestation, mcp): 6,468 records (sdk 6,431, attestation 10, mcp 27),
  exit status 1 (`.scratch/g18-t046.txt`).
- sha256 after: the same three values (`.scratch/g18-t046.txt`).
- `python .scratch/g13-validate.py out/g18/sdk-results.jsonl out/g18/tinfoil-sdk-results.jsonl`: 6,468 of 6,468 and
  345 of 345 valid against specs/003-sdk-coverage/contracts/sdk-result-record.schema.json (`.scratch/g18-validate.txt`).

## T047: success criteria SC-001 to SC-017 measured in out/g18 (GOAL 18)

| Criterion | Spec | Measured in out/g18 | Result | Evidence |
|---|---|---|---|---|
| SC-001 | 10 of 10 SDKs with a judged call across the run's results files | 10 of 10 (without one: none) | pass | out/g18/sdk-summary.md:80 |
| SC-002 | Tinfoil SDK 8 of 8 operations judged, 5 of 5 reported not covered | 8 of 8, 5 of 5 | pass | out/g18/tinfoil-sdk-summary.md:35 |
| SC-003 | 306 of 306 one-operation endpoints of the SDKs sent in full judged (15, 141, 96, 16, 10, 28); sampled SDKs meet FR-018 | 306 of 306 (Tinfoil SDK 15, anthropic 141, openai 96, cohere 16, customer.io 10, Google GenAI 28); cloudflare, gitlab, Google API, AWS meet the sample rule; FR-018 per preset 38 of 38 | pass | out/g18/sdk-summary.md:81-82 |
| SC-004 | each SDK with both effect classes has a judged call of each | 9 of 9 SDKs (check FR-004, "(SC-004; without: none)") | pass | out/g18/sdk-summary.md:83 |
| SC-005 | 6 of 6 stub-reachable attestation refusals pass, 4 of 4 others not run with the reason | 6 of 6 with each fragment recorded, 4 of 4 not run | pass | out/g18/sdk-summary.md:92 |
| SC-006 | 16 of 16 token-placement presets checked | 16 of 16 | pass | out/g18/sdk-summary.md:95 |
| SC-007 | 4 of 4 pinning cases pass | 4 of 4 | pass | out/g18/sdk-summary.md:96 |
| SC-008 | no connection leaves the process | 0 unserved dials in each group (sdk, attestation, mcp, Tinfoil SDK); "Unserved dials: none" | pass | out/g18/sdk-summary.md:9, 86, 93, 98; out/g18/tinfoil-sdk-summary.md:9, 36 |
| SC-009 | 393 endpoints with no preset operation sent and recorded | 393 of 393 (AWS 55, Google GenAI 29, Tinfoil SDK 70, anthropic 3, cloudflare 115, customer.io 1, gitlab 120) | pass | out/g18/sdk-summary.md:84 |
| SC-010 | 37 of 37 family presets judged, google_ads not covered | 37 of 37, google_ads not covered | pass | out/g18/sdk-summary.md:85 |
| SC-011 | github_mcp scope selection checked; tinfoil_websearch not covered | 2 of 2 cases pass; tinfoil_websearch not covered (its catalog has no MCP connection) | pass | out/g18/sdk-summary.md:97 |
| SC-012 | every SDK call result records further requests | 6,430 of 6,430; Tinfoil SDK 340 of 340 | pass | out/g18/sdk-summary.md:87; out/g18/tinfoil-sdk-summary.md:37 |
| SC-013 | test-supplied results say so and have their shipped-config result | 2,178 of 2,178; Tinfoil SDK 170 of 170 | pass | out/g18/sdk-summary.md:88; out/g18/tinfoil-sdk-summary.md:38 |
| SC-014 | spec 002's results, summary and schema unchanged; every spec 003 record valid | 3 of 3 sha256 equal before and after; 6,468 and 345 records valid | pass | `.scratch/g18-t046.txt`, `.scratch/g18-validate.txt` |
| SC-015 | every SDK call result names the pinned module version | 6,430 of 6,430 | pass | out/g18/sdk-summary.md:89 |
| SC-016 | not-run calls under FR-021 carry a reason, count per SDK in the summary | 0 of 0 (per SDK: none); Tinfoil SDK 0 of 0 | pass | out/g18/sdk-summary.md:90; out/g18/tinfoil-sdk-summary.md:39 |
| SC-017 | every build-list difference listed, on-path ones marked drift | 69 listed, 2 marked drift (golang.org/x/crypto v0.57.0 -> v0.59.0, golang.org/x/net v0.60.0 -> v0.63.0); Tinfoil SDK 419 listed, 0 drift | pass | out/g18/sdk-summary.md:99; out/g18/tinfoil-sdk-summary.md:40 |

Also in out/g18/sdk-summary.md: D-IM-32 1,221 unrecognized-variant credential-slot refusals per preset (line 91), FR-010
(line 94). Exit statuses: failclosed 1 (3 fail records and 171 not_run of a kind spec 002's contract does not allow;
`.scratch/g18_failclosed_exit.py`), sdkcheck-tinfoil 1 (2 fail records), sdkcheck 1 (180 fail records and 2 on-path
drift), each equal to its contract (`.scratch/g18-exit-check.txt`).

## GOAL 18: polish (T046-T047) and README section

| Item | Evidence | Result |
|---|---|---|
| 1 T046 | section "T046" above: failclosed run into out/g18 (exit 1; 65,838 records, the same totals as RESULTS.md); sha256 of out/g18/results.jsonl, out/g18/summary.md and the spec 002 schema before and after sdkcheck-tinfoil (345 records) and sdkcheck with no --groups (6,468 records: sdk 6,431, attestation 10, mcp 27): equal (`.scratch/g18-t046.txt`); 6,468 and 345 records valid against spec 003's schema (`.scratch/g18-validate.txt`) | pass |
| 2 summaries | out/g18/sdk-summary.md checks, all pass: SC-001 10 of 10, SC-003 306 of 306, FR-018 38 of 38, FR-004 (SC-004) 9 of 9, SC-009 393 of 393, SC-010 37 of 37 and google_ads not covered, SC-008 0 (sdk, attestation, mcp), SC-012 6,430 of 6,430, SC-013 2,178 of 2,178, SC-015 6,430 of 6,430, SC-016 0 of 0, D-IM-32 1,221, SC-005 6 of 6 and 4 of 4, FR-010 3 of 3 and the blocked result, SC-006 16 of 16, SC-007 4 of 4, SC-011 2 of 2 and tinfoil_websearch not covered, SC-017 69 listed and 2 drift; counts equal the spec's (SC-001 to SC-017 table in section "T047"); out/g18/tinfoil-sdk-summary.md SC-002 8 of 8 and 5 of 5 pass | pass |
| 3 exit statuses | failclosed 1, sdkcheck-tinfoil 1, sdkcheck 1 (`.scratch/g18-failclosed.txt`, `.scratch/g18-t046.txt`); `.scratch/g13-exit-check.py`: tinfoil-sdk-summary.md fail records 2 -> exit 1, equal; sdk-summary.md fail records 180 and on-path drift 2 -> exit 1, equal; `.scratch/g18_failclosed_exit.py` (spec 002 contracts/cli.md:33-37): fail 3 and 171 not_run of another kind -> exit 1, equal (`.scratch/g18-exit-check.txt`) | pass |
| 4 T047 | section "T047" above: SC-001 to SC-017, 17 rows, each with the measured count or pass/fail from out/g18 and its evidence (summary file and line, or command output file) | pass |
| 5 README | README.md section "Spec 003: SDK calls, attestation refusals and MCP checks" (lines 88-168): what each command checks, the build, test and run commands with .scratch/go.work.003 and .scratch/go.work.003-tinfoil, where results are written, the exit statuses and the causes of exit 1 at f3cbf08, pointers to findings.md and findings-2.md; `git diff 1b7b91f HEAD -- README.md`: added lines only; parallax grounded_verify of lines 88-149 against scripts/make-go-work-003.sh, contracts/cli.md and `.scratch/g18-t046.txt`: supported, confidence 1; of lines 150-168 against contracts/cli.md, findings.md, findings-2.md and the out/g18 summaries: supported, confidence 1; and against `.scratch/g18-fail-groups.txt` (the out/g18 fail-record groups counted from the records): supported, confidence 1; grep of the section for a list of evaluative words: no match | pass |
| 6 tasks, tests, diffs | tasks.md `- [x] T001`-`T047` 47 lines, 0 unchecked (`.scratch/g18-tasks.txt`); `go test -count=1 ./sdkcore/... ./sdkharness/...` (go.work.003): 21 packages ok, exit 0; `./sdktinfoil/...` (go.work.003-tinfoil): 3 packages ok, exit 0; `git diff 39652db HEAD` on spec.md, plan.md, quickstart.md: 0 lines; `git diff 23b4c9f HEAD -- harness`: 0 lines (`.scratch/g18-item6.txt`) | pass |

## GOAL 19: README for an outside reader

| Item | Evidence | Result |
|---|---|---|
| 1 research copies | docs/research/perimeter-harness-research.md and docs/research/sdk-coverage-research.md copied from the files next to the repository; sha256 d30f83a6...30ef1 and 492bd683...921c0, each equal to its original; `cmp` identical (`.scratch/g19-research-copy.txt`) | pass |
| 2 README rewrite | README.md rewritten in the order the goal gives: what the repository tests at f3cbf08; results per group from out/g18 (failclosed matcher 65,794, policy-direct 5, end-to-end 39; sdkcheck-tinfoil 345; sdkcheck sdk 6,431, attestation 10, mcp 27); one line per Perimeter finding with its record count and a link to RESULTS.md, findings.md or findings-2.md; what is not tested (39 end-to-end cases, 4 identity-guarding attestation refusals, MCP gating through the Perimeter's policy engine, encrypted Tinfoil bodies); requirements with the git clone and checkout commands; commands using PERIMETER_CHECKOUT, GO and OUT; output files described; repository layout; specifications, decisions and research; license (MIT). The failclosed group split is derived from the records by `.scratch/g19_groups.py` (`.scratch/g19-failclosed-groups.txt`). Grep of README.md for decision, task, success-criterion and finding IDs: no match; for a list of evaluative words: only "key" (an API or access key) and "only" in their literal senses (`.scratch/g19-grep.txt`) | pass |
| 3 local paths and links | `grep -n -E 'rbsmi|C:/Users|AppData|\.\./perimeter|\.\./sdk-coverage' README.md`: no match (`.scratch/g19-grep.txt`); `python .scratch/g19_links.py README.md`: 21 relative links, each target present, each #anchor a heading of its file, 0 broken (`.scratch/g19-links.txt`) | pass |
| 4 grounded_verify | README "Results at f3cbf08" (lines 19-46) against out/g18/summary.md, sdk-summary.md, tinfoil-sdk-summary.md and `.scratch/g19-failclosed-groups.txt`: supported, confidence 1; "Findings" (lines 47-86) against findings.md, findings-2.md, RESULTS.md and out/g18/tinfoil-sdk-summary.md: supported, confidence 0.67, no evidence missing; "What is not tested" (lines 87-102) against RESULTS.md, out/g18/sdk-summary.md and findings-2.md: supported, confidence 1 | pass |
| 5 README commands | `.scratch/g19_run_readme.sh` ran the 11 command lines of the README's Commands block as written, with PERIMETER_CHECKOUT set to the f3cbf08 checkout, GO to the Go 1.27.3 toolchain, OUT=out/g19 and Go's caches under .scratch (`.scratch/g19-readme-run.txt`): both workspace scripts exit 0 (go.work byte-identical before and after); 3 builds exit 0; 3 test commands exit 0; failclosed exit 1, sdkcheck-tinfoil exit 1 (345 records), sdkcheck exit 1 (6,468 records). Contracts: `.scratch/g13-exit-check.py` on out/g19/tinfoil-sdk-summary.md (fail records 2) and out/g19/sdk-summary.md (fail records 180, drift 2): exit 1, equal; `.scratch/g18_failclosed_exit.py` on out/g19/results.jsonl (fail 3): exit 1, equal; out/g19 counts equal out/g18's (`.scratch/g19-exit-check.txt`) | pass |

Local paths outside README.md (`.scratch/g19-local-paths.txt`): at the commit before GOAL 19, five tracked files name
the local Windows user path: README.md (8, removed by this rewrite), RESULTS.md (1), specs/001-perimeter-failclosed-harness/
decisions.md (2) and status.md (2), specs/002-perimeter-failclosed-harness/status.md (1); four commits in the history
add or remove it; docs/research/perimeter-harness-research.md, a byte-identical copy as this goal requires, contains
it 4 times. These files are read-only under the workspace rules, and history is unchanged; publishing is not decided
(Assumption G9), so a search of the whole repository and its history for these paths is a step before any
publication.

GOAL 19 item 4 rechecked after commit ec9c308: the Findings section, split into narrower grounded_verify calls (README
lines 51-52 against RESULTS.md 11-32; 53-62 against findings.md 9-22, 50-56, 79-92; 63-70 against findings.md 50-66,
79-97 and out/g18/tinfoil-sdk-summary.md 42-48; 71-76 against findings-2.md 41-70; 80-82 against findings-2.md 10-40),
each supported at confidence 1; the drift line (83-85 against findings.md 100-108) was refuted: it said openai-go
v3.108.0 requires x/crypto v0.59.0 and x/net v0.63.0, while findings.md gives v0.58.0 and v0.62.0 for openai-go and
v0.59.0 and v0.63.0 for google.golang.org/api. README.md corrected; the drift line (83-86) then supported, confidence
1; the whole Findings section (47-87) against findings.md, findings-2.md, RESULTS.md and out/g18/tinfoil-sdk-summary.md
supported, confidence 1; "What is not tested" (88-103) supported, confidence 1; Results (19-46) unchanged, supported,
confidence 1. After the correction: the local-path and ID greps find nothing (`.scratch/g19-grep-2.txt`), 21 links,
0 broken (`.scratch/g19-links-2.txt`), and the Commands section is unchanged since ec9c308, so item 5's run of it
stands (`.scratch/g19-commands-unchanged.txt`).

GOAL 19 items 2 and 4, further evidence:
- Section order and file references: `python .scratch/g19_readme_check.py README.md` (`.scratch/g19-readme-check.txt`):
  the introduction names the commit and what the repository tests; the headings are, in order, Results at f3cbf08,
  Findings, What is not tested, Requirements, Commands, Output files, Repository layout, Specifications, decisions and
  research, License, as item 2 orders them; every path-like token is a repository path that exists, an output-folder
  path ($OUT, out/), a request or slot path, or a media type; no absolute or parent-directory path; the one external
  URL is the Perimeter repository to clone. README.md lines naming `bin/perimeter.exe` and `sdk/`, `attest/`,
  `mcpcheck/` changed to `$OUT/bin/perimeter.exe` and `sdkharness/sdk/`, `sdkharness/attest/`, `sdkharness/mcpcheck/`;
  the Commands section is unchanged since ec9c308.
- Evaluative wording: parallax grounded_verify of the whole README.md for evaluative or promotional wording:
  supported, confidence 1.
- failclosed per-group counts from out/g18/summary.md itself: `python .scratch/g19_summary_groups.py out/g18/summary.md`
  (`.scratch/g19-summary-groups.txt`) sums the per-finding rows: matcher (the F-G1 rows) 65,794 records, pass 65,654,
  fail 3, not_run 137; policy-direct (the F-G3 passes) 5; end-to-end (F-G2 not_run 34 and F-G3 not_run 5) 39; all
  rows 65,838; equal to README.md's Results table and to `.scratch/g19-failclosed-groups.txt` from the records.
- After these edits: local-path and ID greps find nothing, 21 links, 0 broken (`.scratch/g19-grep-3.txt`).
- Requirements (README lines 104-115) against `.scratch/g19-requirements.txt` (go 1.27.3 in harness, sdkcore,
  sdkharness and sdktinfoil go.mod and in both workspace scripts; the checkout's origin
  https://github.com/tinfoilsh/confidential-agent-monitor at f3cbf08f2959782e496a37b97cda0b94497e4def; both scripts
  bash; the README run used go1.27.3): parallax grounded_verify supported, confidence 1.
- Output files (README lines 159-176) against `.scratch/g19-output-files.txt` (the files the README commands wrote
  into out/g19, the record fields of each results file, the groups and summary headings) and `.scratch/g18-t046.txt`
  (failclosed files unchanged by the spec 003 commands): parallax grounded_verify supported, confidence 1.
- "Also recorded" lines (README 80-86): verified in the item 4 recheck above (80-82 and 83-86 each supported,
  confidence 1, the latter after the drift correction).
- The Results section's sdkcheck-tinfoil and sdkcheck counts come from out/g18, as item 2 requires; the README
  command run into out/g19 gave the same counts (`.scratch/g19-exit-check.txt`).

GOAL 19 item 4, consolidated record of the grounded_verify calls on the README (all on README.md as committed at the
time of the call; the last README change, 3671990, touched lines 174 and 185 only, which no count or finding is on):

| README section, lines | Sources | Verdict, confidence |
|---|---|---|
| Results, failclosed rows, 19-33 | out/g18/summary.md 1-56 | supported, 1 |
| Results, sdkcheck-tinfoil row, 23-32 | out/g18/tinfoil-sdk-summary.md 1-40 | supported, 1 |
| Results, sdkcheck rows and notes, 23-46 | out/g18/sdk-summary.md 1-19, 80-99 | supported, 1 |
| Results, all rows, 19-46 | out/g18/summary.md, sdk-summary.md, tinfoil-sdk-summary.md, `.scratch/g19-failclosed-groups.txt` | supported, 1 |
| Findings, gitlab, 51-52 | RESULTS.md 11-32 | supported, 1 |
| Findings, AWS CBOR, SES v2, openai, 53-62 | findings.md 9-22, 50-56, 79-92 | supported, 1 |
| Findings, cloudflare, customer.io, GenAI, Tinfoil SDK, 63-70 | findings.md 50-66, 79-97; out/g18/tinfoil-sdk-summary.md 42-48 | supported, 1 |
| Findings, s3, Bedrock, 71-76 | findings-2.md 41-70 | supported, 1 |
| Also recorded, 1,221 refusals, 80-82 | findings-2.md 10-40 | supported, 1 |
| Also recorded, drift, 83-85 (before the fix) | findings.md 100-108 | refuted (openai-go's versions); README corrected |
| Also recorded, drift, 83-86 (after the fix) | findings.md 100-108 | supported, 1 |
| Findings, whole section, 47-87 | findings.md, findings-2.md 10-70, RESULTS.md 21-32, out/g18/tinfoil-sdk-summary.md 42-48 | supported, 1 |
| What is not tested, 88-103 | RESULTS.md 33-51, out/g18/sdk-summary.md 92-94, 308-320, findings-2.md 1-9 | supported, 1 |
| Requirements, 104-115 | `.scratch/g19-requirements.txt` | supported, 1 |
| Output files, 159-176 | `.scratch/g19-output-files.txt`, `.scratch/g18-t046.txt` | supported, 1 |
| whole README, evaluative wording | README.md | supported, 1 |

Item 2 order and item 5 commands: `.scratch/g19-order-and-commands.txt` (headings in the required order; the Commands
section unchanged since ec9c308; its 11 command lines equal the lines run into out/g19).

## GOAL 19 (final record, README.md as of commit 3671990)

| Item | Evidence | Result |
|---|---|---|
| 1 research copies | sha256 of each original and its docs/research copy equal, before and after the commit, in the working tree and the committed blob: perimeter-harness-research.md d30f83a6...30ef1, sdk-coverage-research.md 492bd683...921c0 (`.scratch/g19-research-copy.txt`) | pass |
| 2 README rewrite | headings in the required order, the introduction naming the commit and what is tested (`.scratch/g19-order-and-commands.txt`, `.scratch/g19-readme-check.txt`); per-group counts from out/g18; one line per finding with its count and a link to RESULTS.md, findings.md or findings-2.md; what is not tested; requirements with the git commands; commands with PERIMETER_CHECKOUT, GO and OUT; output files described; layout; specifications, decisions and research; license; no decision, task, success-criterion or finding IDs (`.scratch/g19-grep-3.txt`); every path a repository path, an output-folder path, a request path or a media type, no absolute or parent path, one external URL (the clone URL) (`.scratch/g19-readme-check.txt`); no evaluative wording (grounded_verify of the whole README: supported, confidence 1) | pass |
| 3 local paths and links | `grep -n -E 'rbsmi|C:/Users|AppData|\.\./perimeter|\.\./sdk-coverage' README.md`: no match; `python .scratch/g19_links.py README.md`: 21 links, 0 broken (`.scratch/g19-grep-3.txt`) | pass |
| 4 grounded_verify | one call with README.md (lines 1-103, every count and finding; lines 104-206 hold no count or finding) as the artifact and out/g18/summary.md 1-56, out/g18/sdk-summary.md 1-19, 80-99, 308-320, out/g18/tinfoil-sdk-summary.md 1-48, RESULTS.md 1-51, findings.md and findings-2.md as sources: supported, confidence 1, no evidence missing; the per-section and per-line calls before it are in the consolidated table above (one refuted the drift line, which was then corrected) | pass |
| 5 README commands | the 11 command lines of the README's Commands block, unchanged since ec9c308 and equal to the lines run (`.scratch/g19-order-and-commands.txt`), run with PERIMETER_CHECKOUT, GO and OUT=out/g19 (`.scratch/g19-readme-run.txt`): workspace scripts, builds and tests exit 0; failclosed, sdkcheck-tinfoil and sdkcheck exit 1, each equal to its contract (`.scratch/g19-exit-check.txt`) | pass |

GOAL 19 item 4, one grounded_verify call per count and finding (README.md as of 3671990; every call supported,
confidence 1, no contradicting finding):

| README line(s) | Count or finding | Sources |
|---|---|---|
| 25 | failclosed matcher 65,794 / 65,654 / 3 / 137 | out/g18/summary.md 18-43 (the F-G1 rows) |
| 26-27 | failclosed policy-direct 5 pass; end-to-end 39 not_run | out/g18/summary.md 17-19, 40-56 |
| 28 | sdkcheck-tinfoil 345 / 28 / 2 / 310 / 0 / 5 | out/g18/tinfoil-sdk-summary.md 1-16 |
| 29 | sdkcheck sdk 6,431 / 2,205 / 180 / 4,045 / 0 / 1 | out/g18/sdk-summary.md 11-17 |
| 30 | sdkcheck attestation 10 / 6 / 0 / 0 / 4 / 0 | out/g18/sdk-summary.md 11-17 |
| 31 | sdkcheck mcp 27 / 26 / 0 / 0 / 0 / 1 | out/g18/sdk-summary.md 11-17 |
| 39-42 | 137 matcher not_run; not_covered 5, 1, 1 | RESULTS.md 11-51; out/g18/tinfoil-sdk-summary.md 30-40; out/g18/sdk-summary.md 80-99 |
| 51-52 | gitlab 3 | RESULTS.md 11-32 |
| 53-56 | AWS RPCv2 CBOR 154 | findings.md 79-88 |
| 57-59 | SES v2 trailing "/" 2 | findings.md 9-22, 79-90 |
| 60-62 | openai multipart 14 | findings.md 50-53, 79-92 |
| 63-64 | cloudflare optional fields 2 | findings.md 53-56, 79-94 |
| 65-66 | customer.io {} body 4 | findings.md 56-58, 79-95 |
| 67-68 | Google GenAI no body 2 | findings.md 58-61, 79-96 |
| 69-70 | Tinfoil SDK ?beta=true 2 | findings.md 79-97; out/g18/tinfoil-sdk-summary.md 42-48 |
| 71-73 | s3 ListBuckets 1 | findings-2.md 41-70 |
| 74-76 | Bedrock streaming signature 1 | findings-2.md 41-70 |
| 80-82 | 1,221 unrecognized-key refusals | findings-2.md 10-40 (earlier call) |
| 83-86 | x/crypto and x/net versions and requirers | findings.md 100-108 (after the correction) |
| 90-98 | 39 end-to-end not run; 4 attestation refusals not run; 6 pass | RESULTS.md 33-51; out/g18/sdk-summary.md 92, 308-316 |

GOAL 19 items 2 and 4, last checks:
- Item 2, one script against the goal's full list in its order: `python .scratch/g19_item2.py README.md`
  (`.scratch/g19-item2.txt`): 33 checks, 0 failed (section order; intro with commit; a count row for each of the 6
  groups; each of the 10 finding lines with its record count and an evidence link, and the 2 "Also recorded" lines
  with a link; the 3 untested areas with why; Go 1.27.3, git clone and checkout, POSIX shell; PERIMETER_CHECKOUT, GO
  and OUT set and used; workspace scripts, build, test and the three runs; output files described, not linked; layout;
  specifications, decisions and research; license; no IDs; no reference outside the repository; no listed evaluative
  word). First run: 1 failed, from the script (a count split across a line break; the "Also recorded" lines read as
  finding lines); the script was corrected, README.md unchanged.
- Item 4, the findings whose earlier calls cited findings.md's cause lines off by two re-run with the full cause
  entries (findings.md 25-58 request table and causes, 79-96 group rows): openai, cloudflare, customer.io, Google
  GenAI each supported, confidence 1, no evidence missing; Tinfoil SDK (findings.md 9-22, 79-99, out/g18/tinfoil-sdk-
  summary.md 42-48) supported, confidence 1; failclosed rows 25-27 against the whole out/g18/summary.md supported,
  confidence 1.
