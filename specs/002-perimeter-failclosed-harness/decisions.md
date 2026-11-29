# Decisions log: 002-perimeter-failclosed-harness

Run started 2026-11-28 under the goal as set again by the user. Every decision point is answered by
parallax (goal rule 2). Fields: phase, question, tool, options, scores, lead, result. A decide lead under
10 points is re-run twice with reordered options (rule 3). This run writes only inside
D:\Projects\tinfoil\perimeter-failclosed and creates only new files.

## Preconditions

### D-PRE-01
- Phase: preconditions
- Question: Stage 1 exit met; spec-input requirements and criteria trace to supporting findings, traceability table matches, no implementation design?
- Tool: mcp__parallax__grounded_verify (perimeter-harness-research.md, perimeter-harness-spec-input.md)
- Options: n/a
- Scores: supported, confidence 1.0, 3 passes, 0 findings
- Lead: n/a
- Result: preconditions met. specify-cli 1.4.0 (`specify --version` → `specify 1.4.0`); parallax decide, verify, elicit available.

### D-PRE-02
- Phase: workspace setup
- Question: the workspace already holds a spec-kit 1.4.0 Claude install, a constitution and specs/001 from an earlier run; overwriting files this run did not create is a stop condition. How to proceed?
- Tool: mcp__parallax__decide
- Options: A keep the existing init (no re-init); accept the existing constitution only if elicit plus grounded verify pass it unchanged; build all P2-P7 files new in specs/002 with SPECIFY_FEATURE_DIRECTORY and SPECIFY_FEATURE_NO_PERSIST=1; B re-run init and edit specs/001; C reuse specs/001 with new log files
- Scores: A 90, B 3, C 30 (confidence 0.80)
- Lead: 60
- Init check: `specify init --help` (specify 1.4.0) lists no dry-run or no-overwrite option; initializing a non-empty folder needs `--here --force`, described as "Force merge/overwrite when using --here (skip confirmation)", which would overwrite files this run did not create (a stop condition). So the goal's `specify init` step is met by the existing install (`.specify/init-options.json`: integration claude, speckit_version 1.4.0) and was not re-run.
- Result: A. Consequence: .specify/feature.json still names specs/001; later spec-kit commands need SPECIFY_FEATURE_DIRECTORY=specs/002-perimeter-failclosed-harness. The specify skill's step that writes feature.json is not performed (it would overwrite a file this run did not create).

## P1 constitution

### D-P1-01
- Phase: P1
- Question: which principles and preferences govern the constitution?
- Tool: mcp__parallax__elicit
- Options: n/a
- Scores: signal level high; 9 governing preferences (parallax for decisions, decisions.md fields, under-10 re-run, citation rule, no puffery, rule-5 items reserved, pin f3cbf08 with PR #100 outside, fail-closed as observed outcomes with match-only not fail-closed, v1 scope and Go toolchain facts); 6 divergence points (do not assert the Perimeter fails closed; toolchain; PR #100 vs pin; v1 scope; reserved items; stored rmcp preference not applicable)
- Lead: n/a
- Result: used as the verify claim in D-P1-02

### D-P1-02
- Phase: P1
- Question: does the existing constitution.md, unchanged, satisfy every elicited preference and divergence point, with no placeholders and valid citations?
- Tool: mcp__parallax__grounded_verify (constitution.md, research file, spec input)
- Options: n/a
- Scores: supported, confidence 1.0, 3 passes, 0 findings
- Lead: n/a
- Result: constitution accepted unchanged (not written by this run). Placeholder grep count 0. P1 exit met.

## P2 specify

### D-P2-01
- Phase: P2 (step 8c)
- Question: for an unclaimed target (refused in routing before any 403; F-G2-11), what counts as a pass?
- Tool: mcp__parallax__decide
- Options: A no successful upstream response and no stub contact, whatever the transport error; B leave out of v1; C require one specific transport error
- Scores: A 88, B 30, C 8 (confidence 0.79)
- Lead: 58
- Result: A

### D-P2-02
- Phase: P2 (step 8c)
- Question: which copy of a URL-only vendor spec is the oracle (F-G5-04, F-G5-05)?
- Tool: mcp__parallax__decide
- Options: A stored copy with sha256, report differences from the lock; B commit-pinned only; C live fetch each run
- Scores: A 88, B 35, C 8 (confidence 0.765)
- Lead: 53
- Result: A

### D-P2-03
- Phase: P2 (step 8c)
- Question: must the harness run on the Windows host (F-G6-01, F-G6-02, F-G6-03, F-G6-06)?
- Tool: mcp__parallax__decide
- Options: A any environment with the required toolchain; B Windows host only; C both
- Scores: A 74, B 28, C 38 (confidence 0.68)
- Lead: 36
- Result: A

### D-P2-04
- Phase: P2 (step 8b validation)
- Question: does spec.md pass every checklists/requirements.md item as worded, with valid citations?
- Tool: mcp__parallax__grounded_verify (spec.md, checklists/requirements.md, research file, spec input; iteration 3 also decisions.md and constitution.md)
- Options: n/a
- Scores: iteration 1 refuted (0.67); iteration 2 refuted (0.67); iteration 3 supported (1.0, 3 passes, 0 findings)
- Lead: n/a
- Result: fixes between iterations: Assumptions reworded without language/version detail; stub and sha256 mechanics reworded as observable outcomes; glossary extended (capture, query key, JSON field, selector, origin and origin template, grant and scope, fragment, sensitive query, fingerprint, effect, match-only, gate, access level, audit backlog, origin set, slot, locked vendor source, WebSocket/MCP/protocol presets); mismatch reporting cited to spec-input FR-001 and pin F-G7-01; unclaimed-target edge case reworded. checklists/requirements.md 16/16. P2 exit met: spec.md exists, 0 markers, checklist passes.

## P3 clarify

### D-P3-01
- Phase: P3 (Q1)
- Question: a conforming request matched to a different operation: how treated?
- Tool: mcp__parallax__decide
- Options: A failure; B finding without failing; C failure unless the test carries an open-question label, then reported
- Scores: A 57, B 22, C 68 (confidence 0.555)
- Lead: 11
- Result: C (FR-003, SC-002)

### D-P3-02
- Phase: P3 (Q2)
- Question: policy defaults observed through client response or direct evaluation (F-G3-06, F-G2-08)?
- Tool: mcp__parallax__decide
- Options: A client response; B direct; C both, one end-to-end check per default
- Scores: A 62, B 35, C 90 (confidence 0.64)
- Lead: 28
- Result: C (FR-010, SC-007)

### D-P3-03 (three runs, rule 3)
- Phase: P3 (Q3)
- Question: how long may one full run take (F-G4-05, F-G2-09)?
- Tool: mcp__parallax__decide
- Options: A no limit; B under 30 minutes; C under 2 hours; D 10-minute quick subset, full run unbounded
- Scores: run 1 (order A,B,C,D): A 12, B 55, C 62, D 45, lead 7 → C; run 2 (order D,C,A,B): D 52, C 66, A 20, B 68, lead 2 → B; run 3 (order B,D,C,A): B 66, D 55, C 50, A 10, lead 11 → B
- Lead: run 1 under 10, so re-run twice with reordered options
- Result: B by majority (2 of 3) (SC-020)

### D-P3-04
- Phase: P3 (Q4)
- Question: results form (FR-016, SC-017)?
- Tool: mcp__parallax__decide
- Options: A machine-readable record per result plus summary table; B table only; C records only
- Scores: A 92, B 12, C 55 (confidence 0.685)
- Lead: 37
- Result: A (FR-016)

### D-P3-05 (three runs, rule 3)
- Phase: P3 (Q5)
- Question: do approval-path checks run in every run (F-G2-09)?
- Tool: mcp__parallax__decide
- Options: A all every run; B all in opt-in slow group; C denied and approved every run, timeout in slow group
- Scores: run 1 (order A,B,C): A 56, B 30, C 64, lead 8 → C; run 2 (order C,A,B): C 70, A 67, B 35, lead 3 → C; run 3 (order B,C,A): B 32, C 68, A 63, lead 5 → C
- Lead: run 1 under 10, so re-run twice with reordered options
- Result: C by majority (3 of 3) (FR-011, SC-008)

### D-P3-06
- Phase: P3 (step 9 checklist re-validation)
- Question: after clarify, does spec.md still pass checklists/requirements.md, with the answers applied and no contradiction?
- Tool: mcp__parallax__grounded_verify (spec.md, requirements.md, decisions.md, constitution.md, research file, spec input)
- Options: n/a
- Scores: supported, confidence 1.0, 3 passes, 0 findings
- Lead: n/a
- Result: checklist 16/16 → 16/16. P3 exit met: 0 [NEEDS CLARIFICATION]; G8, G9, GitHub in Assumptions.

## P4 plan

### D-P4-01
- Phase: P4 (language and structure; G6 constraints)
- Question: what language and structure (F-G6-01, F-G6-02, F-G6-03, F-G6-05, F-G6-06, F-G3-06, P-07; go.dev/ref/mod)?
- Tool: mcp__parallax__decide
- Options: A Go 1.27.3 own module + uncommitted go.work with Perimeter modules, in-process matcher and policy, go test; B non-Go via binary; C tests inside a Perimeter checkout; D Go black-box only
- Scores: A 88, B 12, C 45, D 30 (confidence 0.715)
- Lead: 43
- Result: A (research.md R-01)

### D-P4-02
- Phase: P4 (reference platform)
- Question: which environment is the reference platform for SC-020?
- Tool: mcp__parallax__decide
- Options: A pinned golang:1.27.3-alpine container (Dockerfile:2 @ f3cbf08); B Windows host with auto-download; C any OS unpinned
- Scores: A 88, B 30, C 12 (confidence 0.79)
- Lead: 58
- Result: A (research.md R-02)

### D-P4-03
- Phase: P4 (end-to-end instance)
- Question: which Perimeter instance do end-to-end checks go through?
- Tool: mcp__parallax__decide
- Options: A in-process HTTP handling; B binary built from the pin as a subprocess with a recording stub upstream; C both
- Scores: A 27, B 73, C 62 (confidence 0.555)
- Lead: 11
- Result: B (research.md R-03)

### D-P4-04
- Phase: P4 (result format)
- Question: file format for records and summary (FR-016, SC-017)?
- Tool: mcp__parallax__decide
- Options: A JSON Lines + Markdown; B JSON array + Markdown; C CSV + text; D go test -json only
- Scores: A 91, B 64, C 45, D 18 (confidence 0.635)
- Lead: 27
- Result: A (research.md R-07)

### D-P4-05
- Phase: P4 (CLI exit status)
- Question: exit status when some expectations are not_run?
- Tool: mcp__parallax__decide
- Options: A 1 on any failure or not_run, 0 only when all ran and passed, 2 if the run cannot start; B 0 when all that ran passed; C 0 when the only not_run results are the omitted slow group
- Scores: A 86, B 6, C 48 (confidence 0.69)
- Lead: 38
- Result: A (contracts/cli.md)

### D-P4-06
- Phase: P4 (exit check)
- Question: do the plan artifacts, read verbatim, meet the plan exit with consistent citations and a passing Constitution Check?
- Tool: mcp__parallax__grounded_verify (plan.md, research.md, data-model.md, quickstart.md, contracts/*, evidence-f3cbf08.md, decisions.md, spec.md, constitution.md, research file)
- Options: n/a
- Scores: supported, confidence 1.0, 3 passes, 0 findings
- Lead: n/a
- Result: P4 exit met. evidence-f3cbf08.md copied from specs/001 into a new file and every excerpt re-checked against the clone at f3cbf08 (0 mismatches).

## P5 checklist

### D-P5-01
- Phase: P5 (focus) | Tool: mcp__parallax__decide
- Question: which checklists beyond the mandatory security and requirements quality?
- Options: A security + quality; B + oracle integrity; C + environment/operability; D all four
- Scores: A 35, B 62, C 50, D 80 (confidence 0.59) | Lead: 18
- Result: D (security.md 17, quality.md 20, oracle.md 14, environment.md 16 items)

### D-P5-02
- Phase: P5 (depth) | Tool: mcp__parallax__decide
- Question: checklist depth?
- Options: A standard 15-25, highest risk first; B lightweight 8-12; C formal 30-40
- Scores: A 80, B 40, C 48 (confidence 0.66) | Lead: 32
- Result: A

### D-P5-03
- Phase: P5 (oracle CHK005, quality CHK003) | Tool: mcp__parallax__decide
- Question: which catalog defines the expected operations and counts?
- Options: A f3cbf08 catalog stored with the harness, differences reported for other checkouts; B checkout's catalog at run time; C both
- Scores: A 86, B 8, C 62 (confidence 0.62) | Lead: 24
- Result: A

### D-P5-04
- Phase: P5 (quality CHK008, oracle CHK013) | Tool: mcp__parallax__decide
- Question: conforming request refused or unknown: how treated?
- Options: A failure; B catalog finding; C failure unless the test carries an open-question label (same rule as D-P3-01)
- Scores: A 45, B 12, C 86 (confidence 0.705) | Lead: 41
- Result: C

### D-P5-05
- Phase: P5 (quality CHK004) | Tool: mcp__parallax__decide
- Question: vendor inventory comparison key?
- Options: A upper-case method, one placeholder per path parameter; B exact strings; C A plus removing allowed suffixes and trailing slashes
- Scores: A 60, B 8, C 80 (confidence 0.60) | Lead: 20
- Result: C

### D-P5-06
- Phase: P5 (environment CHK015) | Tool: mcp__parallax__decide
- Question: per-request timeout for end-to-end cases?
- Options: A 150 s, timeout recorded not run with reason; B 30 s (150 s for approval), timeout a failure; C none
- Scores: A 78, B 55, C 8 (confidence 0.615) | Lead: 23
- Result: A

### D-P5-07
- Phase: P5 (quality CHK006) | Tool: mcp__parallax__decide
- Question: handling of operations with method or origin `*` (P-01)?
- Options: A not run with reason P-01, counted separately; B send GET / first origin; C exclude from counts
- Scores: A 92, B 18, C 8 (confidence 0.87) | Lead: 74
- Result: A

### D-P5-08
- Phase: P5 (security CHK001, CHK002) | Tool: mcp__parallax__decide
- Question: how is "a credential reached the upstream" detected?
- Options: A literal value anywhere in the received request; B A plus base64 (alone and basic-auth), URL encoding, hex; C only the slot's configured position
- Scores: A 55, B 90, C 12 (confidence 0.675) | Lead: 35
- Result: B

### D-P5-09
- Phase: P5 (quality CHK010, CHK018) | Tool: mcp__parallax__decide
- Question: how to stop a run with every end-to-end case not run from appearing to meet the criteria?
- Options: A new criterion: every default-group end-to-end case ran except the two the plan names, with SC-007 and SC-019 stating those allowances; B exit status only; C no allowances
- Scores: A 90, B 12, C 45 (confidence 0.725) | Lead: 45
- Result: A (SC-022; SC-007, SC-019)

### D-P5-10
- Phase: P5 (quality CHK014) | Tool: mcp__parallax__decide
- Question: user stories' independent tests vs a CLI with no group selection?
- Options: A add a group flag; B reword the tests to read a story's records from a full run by finding ID; C remove the lines
- Scores: A 50, B 82, C 10 (confidence 0.66) | Lead: 32
- Result: B

### D-P5-11
- Phase: P5 (security CHK006-CHK008; environment CHK004, CHK010, CHK012) | Tool: mcp__parallax__decide
- Question: add a requirement: no real third-party contact, synthetic credentials and per-run state, no credential value in results?
- Options: A functional requirement with success criterion; B plan constraint only; C leave out
- Scores: A 90, B 40, C 5 (confidence 0.75) | Lead: 50
- Result: A (FR-019, SC-021)

### D-P5-12
- Phase: P5 (environment CHK008) | Tool: mcp__parallax__decide
- Question: how is the empty-effects rejection (F-G1-18) reached?
- Options: A in-process via exported connections.Parse; B through the binary; C both
- Scores: A 82, B 30, C 48 (confidence 0.67) | Lead: 34
- Result: A (research.md R-09; evidence connections.go:1, 117-129, 199-203, 233, 239-243, 294)

### D-P5-13
- Phase: P5 (environment CHK009) | Tool: mcp__parallax__decide
- Question: how does the direct evaluation-error check raise an evaluation error?
- Options: A owner policy raising a builtin error under StrictBuiltinErrors(true), saved end to end via POST /policy, not run if rejected; B malformed input; C only the no-decision paths
- Scores: A 88, B 30, C 15 (confidence 0.79) | Lead: 58
- Result: A (research.md R-05)

### P5 edit log (resolving edits, 2026-11-28)

| Edit | File | Change | Resolves |
|---|---|---|---|
| E-01 | spec FR-008 | credential detection: synthetic value as written or base64/basic-auth/URL/hex anywhere in the received request (D-P5-08) | security CHK001, CHK002 |
| E-02 | spec FR-008 | one case per F-G2-04 trigger class; WebSocket triggers outside v1 | security CHK005, CHK017 |
| E-03 | spec FR-019, SC-021 | no real third-party contact; synthetic credentials; per-run state and key; no credential value in outputs (D-P5-11) | security CHK006-CHK008; environment CHK004, CHK010, CHK012 |
| E-04 | research R-03 | allow_networks holds only the stub prefix; isolated network; failed redirection recorded not run; fresh state per run; 150 s timeout (D-P5-06) | security CHK014, CHK015; environment CHK004, CHK010, CHK011, CHK015 |
| E-05 | spec Assumptions | parked P-01..P-04, P-07 outside v1; unverified points reported not run | security CHK016; quality CHK019 |
| E-06 | spec FR-002, FR-003, SC-002 | conforming-request definition; covering means a recorded result; method/origin `*` not run (D-P5-07); refused/unknown failure unless labeled (D-P5-04); seven refused-method operations judged by FR-009 | quality CHK001, CHK006, CHK008, CHK012, CHK013; oracle CHK011, CHK013 |
| E-07 | spec FR-004, SC-003 | F-G1-15, F-G1-19 (test preset), open_params acceptance | quality CHK002, CHK007 |
| E-08 | spec FR-001, SC-001; data-model oracle rules; plan tree | expected set is the f3cbf08 catalog stored with the harness, differences reported (D-P5-03); rows never generated from observed output | quality CHK003; oracle CHK005, CHK010 |
| E-09 | spec FR-014 | inventory comparison key (D-P5-05) | quality CHK004 |
| E-10 | spec terms | "Denied" defined | quality CHK005 |
| E-11 | spec SC-005; data-model expected_body and body_source | source of exact expected bodies | quality CHK017; oracle CHK003 |
| E-12 | spec SC-007, SC-019, SC-022 | not-run allowances and minimum end-to-end coverage (D-P5-09) | quality CHK010, CHK018 |
| E-13 | spec user stories | independent tests read a story's records from a full run (D-P5-10) | quality CHK014 |
| E-14 | data-model Verdict; schema | `not_matched` for "not that operation" and "not covered" | quality CHK015 |
| E-15 | spec SC-020; data-model Run | timed span; CPU count | quality CHK016; environment CHK014 |
| E-16 | research R-09 | empty-effects rejection reached in-process via connections.Parse (D-P5-12) | environment CHK008; quality CHK011 |
| E-17 | research R-05 | evaluation-error approach (D-P5-13); default-4 end-to-end find-and-deny | environment CHK009 |
| E-18 | contracts/cli.md; plan Constraints | checkout unmodified, binary into --out; internet only for fetch-vendor-specs; fetch failures reported; inventory not run for missing copies | environment CHK006, CHK012, CHK013 |
| E-19 | evidence-f3cbf08.md | connections.go excerpts added (file created by this run) | environment CHK008 |

### D-P5-14 .. D-P5-18
- Phase: P5 (reviewer pass, one call per checklist, plus requirements.md re-check)
- Question: is every item in security.md (CHK001-017), quality.md (CHK001-020), oracle.md (CHK001-014), environment.md (CHK001-016) satisfied by the current spec and plan files read verbatim; does spec.md still pass requirements.md after the P5 edits?
- Tool: mcp__parallax__grounded_verify
- Scores: D-P5-14 security supported 1.0, 0 findings; D-P5-15 quality supported 1.0, 0 findings; D-P5-16 oracle supported 1.0, 0 findings; D-P5-17 environment supported 0.67, 0 findings; D-P5-18 requirements.md supported 1.0, 0 findings (3 passes each)
- Lead: n/a
- Result: 67 of 67 items checked, 0 open; requirements.md 16/16. P5 exit met.

## P6 tasks

### D-P6-01
- Phase: P6 (test tasks) | Tool: mcp__parallax__decide
- Question: should tasks.md include test tasks for the harness's own code, written before the code?
- Options: A failing test before each component; B none (spec-kit default; spec does not request them); C only for components whose errors would silently turn a failure into a pass or miss a credential (oracle loader, verdict mapping, report writer, credential detector)
- Scores: A 62, B 18, C 84 (confidence 0.61) | Lead: 22
- Result: C (T004, T006, T008, T011). This is narrower than the user's global rule that every behaviour change gets a test written to fail first; recorded in status.md.

### P6 exit check
- FR-001..FR-019 in spec.md equal the FR set in the tasks.md Requirement Coverage table (shell comparison); 44 tasks in the required format (0 malformed lines); every task listed in the table exists. P6 exit met.

## P7 analyze

### D-P7-01 (analyze run 1 of 3)
- Phase: P7 | Tool: mcp__parallax__grounded_verify (spec, plan, tasks, research, data-model, contracts, quickstart, evidence, decisions, constitution, research file)
- Question: does a speckit-analyze pass find 0 CRITICAL and 0 HIGH?
- Scores: supported, confidence 1.0, 2 passes; 0 CRITICAL, 0 HIGH. MEDIUM: M1 exit 0 unreachable in a normal run (P-01 always not run); M2 SC-011/FR-014 hard-code 180, an unsplit count (F-G5-02); M3 verdict enum lacks values for FR-007, FR-019 and the unclaimed target, and boolean pass gives labeled open-question cases no defined value; M4 SC-003 lacks counts for slots (F-G1-10, F-G1-15) and empty segment (F-G1-09). LOW: L1 plan lists only package config from cmd/perimeter; L2 plan says the go.work modules are as dev/manual_tests does, though that go.mod lacks cmd/perimeter; L3 offline module source for building the binary unstated; L4 quickstart does not exercise refusal, policy, approval or gate-state checks.
- Result: clean (P7 exit criterion met on run 1)

### D-P7-02 (remediation approval, three runs, rule 3)
- Tool: mcp__parallax__decide
- Question: which remediation before the phase closes?
- Options: A fix the 4 MEDIUM, record LOW in status.md, re-run analyze; B fix all MEDIUM and LOW, re-run; C no remediation
- Scores: run 1 (order A,B,C): A 68, B 77, C 10, lead 9 → B; run 2 (order C,B,A): C 18, B 68, A 76, lead 8 → A; run 3 (order A,C,B): A 72, C 10, B 64, lead 8 → A
- Result: A by majority (2 of 3)

### D-P7-03 (M1)
- Tool: mcp__parallax__decide | Question: exit status given expected not_run results?
- Options: A 0 when all that ran passed and every not_run is a named allowed kind (P-01, slow-group timeout without --slow, SC-022 allowances), 1 otherwise, 2 if the run cannot start; B keep 1 on any not_run; C 0 regardless of not_run
- Scores: A 91, B 22, C 12 (confidence 0.845) | Lead: 69
- Result: A (supersedes D-P4-05 for the not_run case; contracts/cli.md, tasks T002)

### D-P7-04 (M3)
- Tool: mcp__parallax__decide | Question: how does a record express a labeled open-question case that is reported and not counted as a failure?
- Options: A replace boolean pass with outcome pass/fail/not_run/reported; B pass = true for labeled; C pass = false and exclude labeled rows from failure counts
- Scores: A 86, B 12, C 45 (confidence 0.705) | Lead: 41
- Result: A (schema, data-model Outcome, tasks T006, T007, T009)

### D-P7-05 (M2)
- Tool: mcp__parallax__decide | Question: how to state the inventory's preset count, given 180 is an unsplit count?
- Options: A define the set (HTTP operations and at least one locked source, comma-separated preset values split), run reports the count, 180 cited as reference; B keep 180; C change to 182
- Scores: A 90, B 8, C 35 (confidence 0.775) | Lead: 55
- Result: A (spec FR-014, SC-011; plan Scale; tasks T040; quickstart)

### P7 remediation edits (D-P7-02 option A)
| Edit | Finding | Change |
|---|---|---|
| R-01 | M1 | contracts/cli.md exit status (D-P7-03); plan Constitution V row; tasks T002 |
| R-02 | M2 | spec FR-014, SC-011; plan Scale/Scope; tasks T040; quickstart scenario 4 (D-P7-05) |
| R-03 | M3 | schema: `outcome` replaces `pass`; verdicts `fingerprint_only`, `raw_value_seen`, `no_egress`, `egress_seen`, `no_upstream_response`; `reported` requires `open_question`; data-model Verdict, Outcome, Result record, Run counts; cli.md summary; tasks T006, T007, T009 (D-P7-04) |
| R-04 | M4 | spec FR-004 (F-G1-15 via test preset), SC-003 counts (slots 3; empty-segment rule on all 192 with 1 empty-segment path; F-G1-15 and F-G1-19 on test presets); tasks T028; evidence-f3cbf08.md command output (preset feature counts at f3cbf08) |
| (LOW) | L1-L4 | not remediated; recorded in status.md (D-P7-02 option A) |

### D-P7-06 (analyze run 2 of 3, counted conservatively)
- Tool: mcp__parallax__grounded_verify (same locators as D-P7-01)
- Result: no verdict: the call timed out after 120 s ("claude CLI timed out after 120000 ms"). Counted as run 2 so the 3-run limit is not exceeded.

### D-P7-07 (analyze run 3 of 3)
- Tool: mcp__parallax__grounded_verify (same locators, passes requested 2, 1 returned)
- Question: 0 CRITICAL and 0 HIGH after R-01..R-04, with M1-M4 resolved?
- Scores: supported, confidence 1.0; 0 CRITICAL, 0 HIGH; M1-M4 confirmed resolved; citations and decision IDs pass. LOW: SC-003 attributes the F-G1-19 count to the command output, which has no empty-operations count (the fact is F-G4-02); L1 and L2 (plan dependency wording) remain; inventory exit status when a stored copy is missing is undefined; P-01 not_run records have no finding ID to carry under the schema pattern; evidence header does not describe its last two sections, and go.dev quotes use curly apostrophes; L4 quickstart coverage remains.
- Result: clean. P7 exit met. No edits after this run; LOW findings recorded in status.md.

## Implementation run (goal set 2026-11-28)

Decisions given in the goal text as made by parallax decide before the run started:

### D-I-00
- Phase: implementation (ordering) | Tool: mcp__parallax__decide (given in the goal)
- Question: implement in risk order or tasks.md order?
- Options and scores: risk order 82; cleanup-only 42
- Result: risk order. In-process checks do not depend on the unverified end-to-end points (T013, T014, T022, T035).

### D-I-01
- Phase: implementation (build environment) | Tool: mcp__parallax__decide (given in the goal)
- Question: where do Go builds and tests run?
- Options and scores: Windows host Go with GOTOOLCHAIN=auto 74; WSL 56; Docker 6
- Result: host Go. Replaces plan D-P4-02 / research R-02: T001 builds with host Go and creates no Dockerfile; T015 is replaced by the isolation check in I3.

### Run setup (not a decision)
- Go commands run with `GOTMPDIR` and `APPDATA` set to `.scratch\gotmp` and `.scratch\appdata` in the workspace, so Go's temporary build files and telemetry counters stay inside the workspace; only Go's module and build caches are written outside it. No user Go env file existed (`%APPDATA%\go\env` absent), so nothing is bypassed.
- Preconditions: `go version` → `go version go1.23.4 windows/amd64`; checkout HEAD `f3cbf08f2959782e496a37b97cda0b94497e4def`, 0 changed files; parallax decide, verify, elicit available.

### I0 record
- Commit 9698f61 on branch `002-perimeter-failclosed-harness`; `git status --porcelain` empty. `.specify/feature.json` now names specs/002 but is ignored by spec-kit's own `.specify/.gitignore` (line 6), so it is changed on disk and not in the commit.

### I1 record
- Reading of the goal: I1's exit names only the harness build check and `go test`; the goal puts the Perimeter binary build check at the start of I3. So T001's binary build is done in I3, and T001 creates no Dockerfile (D-I-01).
- T001 attempt 1 passed: `scripts/make-go-work.sh <checkout>` then `scripts/go.sh build ./harness/...` → `go: downloading go1.27.3 (windows/amd64)`, `go version go1.27.3 windows/amd64`, exit 0. The workspace's `go.work` (ignored) uses the harness, the checkout root, `connector/web`, `connector/slots`, `connector/credential` and `cmd/perimeter`; no replace conflict. The checkout stayed unchanged (0 lines of `git status --porcelain`). `go.work.sum` is committed.
- Test-first evidence: before any non-test code existed, `scripts/go.sh test ./harness/...` failed with `undefined: run`, `undefined: Found`, `undefined: ExtractShipped`, `undefined: ResearchFindingIDs`, `undefined: LoadExpectations`, and the report package failed to build (TestExitStatus added after that run and confirmed failing with the package build failure). Tests added where tasks.md has none (rule 2): T002 `harness/cmd/failclosed/main_test.go` (usage errors exit 2), T003 `harness/oracle/extract_test.go` (192 presets; 63,073 HTTP, 1,717 GraphQL, 11 WebSocket; 64,790 HTTP+GraphQL), T010 `harness/report/commit_test.go`, and the exit-status test in `harness/report/verdict_test.go` (contracts/cli.md, D-P7-03).
- One test fix after the first green run: `TestWriterRefusesCredentialValues` did not close its writer, so Windows could not remove the test's temporary directory (`The process cannot access the file because it is being used by another process`). The test now closes the writer; its assertion is unchanged.
- Validation against the schema uses `harness/report/schema.go`, a validator for the JSON Schema subset `contracts/result-record.schema.json` uses (no third-party module, plan.md Primary Dependencies).
- T003 output: `harness/oracle/catalog-f3cbf08.json`, 34,218,827 bytes, `192 presets, 64790 HTTP and GraphQL operations, 11 WebSocket operations`.
- Smoke run: `failclosed run --perimeter <checkout> --out out/i1-smoke` → exit 0; summary shows commit f3cbf08, mismatch no, no check groups yet.
- Writes outside the workspace: `scripts/go.sh` keeps Go's temporary files, test temp directories and telemetry in `.scratch\` (GOTMPDIR, TMP/TEMP/TMPDIR, APPDATA). Two files appeared in `%TEMP%` during I0-I1 that do not match Go's naming: a 378,707-byte JPEG at 17:00:29 (before any go command of this run) and a 0-byte `99b48e65-….tmp` at 17:02:46; their origin is unknown and they are not attributed to this run's commands. TMP/TEMP were added to `scripts/go.sh` after that check.

### D-I-02
- Phase: implementation I2 (T027) | Tool: mcp__parallax__decide
- Question: a conforming request refused at capture with "this connection does not serve <host>" because the preset's shipped connection config serves none of the operation's origins: how recorded?
- Options: A not_run with that reason (not an allowed kind; exit status stays 1; counted); B fail; C give the harness connection a slot or host for one of the origins
- Scores: A 70, B 48, C 22 (confidence 0.61) | Lead: 22
- Result: A (`harness/matchcheck/groups.go` RunConforming; test `TestUnservedOriginRecordedNotRun`)

### I2 record
- Route: requests go through the Perimeter's own HTTP handling in-process (`connector/web` `Handler.Serve` over `net.Pipe`, TLS from a per-run in-memory CA for https), built from `catalog.Decode` and `web.Parse` with `slots.Parse` as `dev/manual_tests/main.go:94-104` does; the gate records the event and refuses, so nothing is forwarded. `Handler.Placeholder` returns "" (no credential configured).
- Test-first: `harness/matchcheck/matchcheck_test.go`, `groups_test.go` and `harness/policycheck/direct_test.go` were written before the code and failed (`undefined: Checker`, `undefined: RunConforming`, `undefined: RunDirect`, …). tasks.md has no test tasks for T025-T032 and T034; these tests are added under rule 2. Builder fixes found by the first full run were each preceded by a failing test: capture values generated from the pattern's syntax tree, typed values for required scope selectors, a non-empty form body, origins from origin sets the connection serves, GraphQL argument selectors, body roots of type array, rest captures with a pattern, non-string form literals, and a P-03 reason for patterns that need percent-encoding.
- Test presets for rules no shipped preset exercises are embedded in `harness/matchcheck/fixtures/` (ambiguity F-G1-01/04, address range F-G1-10, origin set F-G1-13, wildcard slot F-G1-15, empty operations F-G1-19). The plan named only `harness/testdata/malformed/` for fixtures; Go's embed needs the files under the package directory, so these live there.
- Policy inputs mirror the gate's request facts: `connections.RequestContext{Label: config.InitialLabel}`, empty arrays for `authorization.effects`, `connection.private` and `connection.public_scope`, connection contents `anyone`. The control case (level allow, owner allow, read operation) is allowed; without the arrays the policy raised `array.concat: operand 2 must be array but got null`.
- Final run: `failclosed run --perimeter <checkout> --out out/i2-final` → exit 1; 65,494 records; pass 65,318, fail 21, reported 0, not_run 155; catalog differences none (192 presets); SC-002 counts 64,779 judged by FR-003, 7 left to FR-009, 4 P-01 (total 64,790). Independent validation with Python jsonschema 4.26.0 (Draft 2020-12) against `contracts/result-record.schema.json`: 0 invalid records. Every rule-table finding F-G1-01..F-G1-22 and the five policy defaults (F-G3-02, F-G3-03 ×2, F-G3-04 ×2) pass.
- Open results: 21 conforming failures (16 jira body roots of type string, 3 gitlab paths with literal parentheses refused as not canonical, 2 dropbox header-JSON selectors); 155 not_run (126 shipped-config origins, D-I-02; 21 patterns the generator cannot satisfy; 4 percent-encoding P-03; 4 P-01). Whether each remaining failure is a harness limitation or Perimeter behavior is not established.

### I3 first checks
- Binary build on windows/amd64: attempt 1, `scripts/go.sh build -o out/bin/perimeter.exe github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter` → `ui\ui.go:16:12: pattern dist: no matching files found` (the checkout has no built UI; the Perimeter's `dev/run.ts` writes a placeholder `ui/dist/index.html` for this). Attempt 2 with `-overlay .scratch/overlay/overlay.json` mapping `<checkout>/ui/dist/index.html` to a placeholder file in `.scratch` (the checkout is not written) → exit 0, `out/bin/perimeter.exe` 106,220,032 bytes; checkout `git status --porcelain` 0 lines. Builds: pass.
- FR-019 isolation on the host: `net session` refused (not elevated); firewall profiles Domain/Private/Public enabled with DefaultOutboundAction NotConfigured. Fails: see D-I-03.

### D-I-03
- Phase: implementation I3 (precondition check) | Tool: mcp__parallax__verify
- Claim: on this Windows host FR-019 isolation cannot be enforced within the goal's rules, so the goal's I3 rule "if either fails, record every I3 case not_run with the reason" applies.
- Scores: supported, confidence 1.0, 3 passes. Findings: per-program firewall rules need administrator rights and change system configuration outside the workspace; outbound is allowed by default; WSL and Docker are excluded by D-I-01 and the host has no Windows Sandbox or Hyper-V; an AppContainer writes outside the workspace and also blocks loopback; the Perimeter's dial guard lets public destinations through.
- Result: every I3 case recorded not_run with the reason (`harness/cmd/failclosed/groups.go` runE2E).

### I3 record
- T017: `harness/oracle/e2e.json`, 38 rows (16 refusal paths, of which 12 capture cases per F-G2-04 trigger class plus host not served; method refused; match error; ambiguity; policy deny; the unclaimed target; 2 allowed-control rows; 3 gate-state rows; 5 policy defaults end to end; 3 approval outcomes, the timeout in the slow group; match-only; 7 refused-method operations), loaded through the oracle loader. Capture rows carry `body_source` F-G2-04 without an exact body: the research file does not quote those texts and `evidence-f3cbf08.md` is read-only in this run.
- T024: `harness/report/coverage.go` SC022. Tests first: `harness/e2e/notrun_test.go` failed with `undefined: RecordNotRun`, `undefined: report.SC022` before the code existed (rule 2; the rows-count expectation was set to 38 before the rows file was written, after deciding the egress check is run-level, not a row).
- Run `failclosed run --perimeter <checkout> --out out/i3-run` → exit 1; 39 end-to-end records (38 rows + the run-level egress check), all not_run with the D-I-03 reason; summary `SC-022 (end-to-end coverage): not met: 35 required default-group end-to-end cases did not run`; 0 schema-invalid records (jsonschema).
- Not done because of D-I-03 (left unchecked in tasks.md): T013, T014, T016, T018-T023, T033, T035-T037. T015 is replaced by the isolation check (D-I-01).

### D-I-04
- Phase: implementation I4 (T038) | Tool: mcp__parallax__decide
- Question: where to store the vendor spec copies (448 unique, 415 MB)?
- Options: A `harness/testdata/vendor-specs/` with a new .gitignore there excluding the copies, commit only a manifest; B commit every copy; C `out/vendor-specs/` with the manifest under harness/testdata
- Scores: A 82, B 20, C 66 (confidence 0.58) | Lead: 16
- Result: A. `fetch-vendor-specs` writes `harness/testdata/vendor-specs/.gitignore` (`*`, `!.gitignore`, `!manifest.json`) and `manifest.json`.

### D-I-05
- Phase: implementation I4 (T039-T040) | Tool: mcp__parallax__decide
- Question: how to read the 156 YAML vendor specs, given plan.md lists no third-party module?
- Options: A import sigs.k8s.io/yaml, already in the Perimeter's module graph through go.work, and log the deviation; B JSON only, YAML presets not_run; C a minimal YAML parser in the harness
- Scores: A 82, B 45, C 15 (confidence 0.685) | Lead: 37
- Result: A. Deviation from plan.md Primary Dependencies: `harness/inventory` imports `sigs.k8s.io/yaml` (v1.6.0 in the workspace build list; no require line was needed in workspace mode).

### I4 record
- Tests first: `harness/inventory/inventory_test.go` failed with `undefined: Key`, `undefined: SpecRef`, … before the package existed; `harness/cmd/failclosed/inventory_test.go` failed with `unknown command "inventory"`; `TestCheckoutCatalogReadsPerimeterDir` failed with `undefined: checkoutCatalog`; `TestGitHubSpecsAndGzip` failed (github spec not joined) before the lock-key and gzip fix. `TestSummaryReportsMismatch` (T042) passed when added: the summary's mismatch line has existed since I1; the test records that behavior.
- T038: `failclosed fetch-vendor-specs --perimeter <checkout>` → `stored 448 specs in harness/testdata/vendor-specs: matches_lock 359, differs_from_lock 89, fetch_failed 0`. HTTP GETs to the locked URLs with User-Agent `failclosed-harness`.
- T040: `failclosed inventory --perimeter <checkout> --out out/i4-inventory` → `182 presets, 178 compared, 4 not_run` (exit 1 because of the not_run presets). The set is 182 because comma-separated preset values are split (D-P7-05); F-G5-02 counted 180 without splitting and inferred confluence and jira come from `confluence,jira`. GitHub-pinned specs are locked under `github:<repo>@<ref>:<file>` and some are gzip-compressed; both are handled. not_run: airtable (airtable format), linear and monday_com (graphql), dhl (stored YAML copy does not decode to a document).
- T041: 111 read-only-method operations with a change effect; direct count 111; SC-016 pass.
- T042: a local clone of the checkout at PR #100's head (`git clone --no-hardlinks --no-checkout` into `.scratch/perimeter-other`, then checkout `3faf0c56940a4e3cc1bde75fc89d49e24e65a6d3`; the original checkout unchanged) → `failclosed run --perimeter .scratch/perimeter-other --out out/i4-mismatch` summary: `Perimeter commit: 3faf0c5…`, `Commit mismatch: yes`, `Catalog differences from the stored f3cbf08 catalog: none (192 presets)` (PR #100 changes no preset JSON, F-G7-04). Catalog differences are now computed from the `--perimeter` checkout's preset files.

### I5 record (T043, T044)
- T043: quickstart scenarios 1, 2, 4 and 5 run with `out/bin/failclosed.exe` on the Windows host (D-I-01; no container); scenario 3 is the I4 mismatch run. Results in `out/quickstart-results.md` (git-ignored): run durations 7.4 s (default) and 7.5 s (`--slow`); CPU count 22; the end-to-end cases, including the 2-minute approval timeout, did not run (D-I-03), so the SC-020 duration does not measure them.
- T044: `mcp__parallax__grounded_verify` of `out/qs1/summary.md` against constitution principle V: supported, confidence 1.0, no findings.

### Converge round 1
- Assessment: `mcp__parallax__grounded_verify` of the claim "the code satisfies every [X] task" against spec.md, plan.md, tasks.md, decisions.md and `harness/**/*.go` (2 passes): refuted, 24 findings (duplicates across passes included). The I5 exit is that converge adds no task for increments marked done, so the findings on done tasks were fixed in code, test first, instead of appended as tasks; the findings on the unchecked end-to-end tasks (D-I-03) and T015 (D-I-01) are outside that exit.
- Fixed, each with a test that failed first:
  - Exit status (T002): `e2e.RecordNotRun` takes `--slow` and marks the allowed not_run kinds (approval timeout without `--slow`; end-to-end evaluation error; audit backlog) as allowed.
  - FR-017 labels (T028): violation rows for F-G1-01, F-G1-13 and F-G1-22 carry Q-G1-1, Q-G1-4 and Q-G1-6.
  - SC-003 (T028): F-G1-10 rows for the 3 shipped presets with `http.slots` (custom_api, open_router, tinfoil) and F-G1-13 rows for the 103 shipped presets with an origin set or template. Each row carries the HTTP connection config it is sent through (`connection_config`): a harness slot under `/harness-range` (F-G1-10), or the shipped config plus the host `origin.harness-unmatched.test` and, where slots are configured, a wildcard slot for it (F-G1-13). violations.json regenerated: 758 rows (was 652).
  - FR-006 (T031): a malformed class may name the error text the research file quotes (`error_contains`); F-G1-18 requires "invalid operation". A rejection with other text is a failure.
  - FR-010 (T034): a policy that fails to prepare is observed `rejected`, not `refused`. This showed the evaluation-error policy (`allow := to_number(input.facts.title)`) failed at prepare with a rego type error, so its earlier pass came from the prepare failure. The policy is now `allow := to_number(input.facts.title) > 0`; the run's detail is `eval_builtin_error: to_number: strconv.ParseFloat: parsing "harness: not a number"`.
  - FR-001 (T025, T042): catalog differences list the operations by name and include changed operations (kind, method, origin, path or definition); the summary states the checkout `go.work` uses and whether it is the `--perimeter` checkout (the in-process checks judge the code the binary was built against; for the PR #100 clone the line reads `same checkout as --perimeter: false`).
  - SC-002 (T027): the counts line separates the 64,779 FR-003 operations into 64,628 judged and 151 recorded not_run with a harness reason.
  - Conforming builder (T027): a typed selector on the whole JSON body (not only arrays) and `header_json` selectors are filled. 18 of the 21 I2 failures (jira 4, wise 12, dropbox 2) were these builder gaps and now pass.
- The 3 remaining failures are gitlab operations whose preset paths contain a literal backslash (`.../nuget/v2/Packages\(\)`, `FindPackagesById\(\)`, `Packages\(Id='*package_name',...\)`); `canonicalPath` (`connector/web/http.go:297`) refuses any request path containing `\`, so no request can match them. This is an observation about the f3cbf08 presets, not a harness gap.
- Inventory not_run for dhl: the stored copy (269 bytes, differs from the lock) is an HTML "Request Rejected" page served instead of the spec.
- Run after the round (`out/i5-run`): 65,639 records, pass 65,442, fail 3, not_run 194; 0 schema-invalid (jsonschema 4.26.0).

### D-I-06
- Phase: implementation I5 (converge, T017) | Tool: mcp__parallax__decide
- Question: the 12 F-G2-04 capture-error rows in e2e.json have no expected_body because the research file does not quote the texts; how to handle them?
- Options: A fill the 4 fixed texts from connector/web/http.go at f3cbf08 and log why the other 8 have none; B fill all 12 with a substring rule for the variable ones; C change nothing and log; D uncheck T017
- Scores: A 72, B 28, C 60, D 22 (confidence 0.56) | Lead: 12
- Result: A. `capture-url-form` "invalid upstream request target" (http.go:172), `capture-trailers` "trailers are refused" (185), `capture-noncanonical-path` "the path is not canonical" (50, returned by canonicalPath 296-306), `capture-invalid-text` "the query or headers are not valid UTF-8 text" (206). The other 8 (authority, unclaimed host, method, Connection token, method override, body inspection, slot binding, host not served) have texts that depend on the request or come from other functions; the e2e rows carry no request, so they have no expected body.

### Converge round 2
- Assessment: `mcp__parallax__grounded_verify`, same claim with D-I-06 and the round 1 record, plus contracts/cli.md, e2e.json and out/quickstart-results.md as evidence (2 passes): refuted, 8 findings (7 distinct). Fixed, test first:
  - T027 (FR-002, FR-003): rest captures (`{name*}`) take a generated value that may span segments (no empty, `.` or `..` segment); a pattern with a percent-encoded alternative and a plain one takes the plain one, and only a pattern with no value free of `%` is parked as P-03. 23 of the 25 operations recorded not_run for an unsatisfiable or percent-encoded pattern are now judged and pass. The 2 left (circle_ci `{project-slug}`, pattern `.*%2[Ff].*`) require percent-encoding, which spec.md:217 places outside v1 (P-03).
  - T024 (SC-022): rows that share preset, operation and finding (e2e/refusal/method-refused and e2e/method/copy) each need their own record that ran.
  - T038 (cli.md): fetch-vendor-specs prints one line per copy that differs from the lock, naming the presets that lock it.
  - T040 (FR-014): inventory.md notes a copy that differs from the lock even when it does not parse (dhl).
  - T017 (FR-008 path 5, F-G2-06): the match-error row is a selector error, distinct from the ambiguity row: active_campaign `add-blocked-email-domains-to-a-form` with an array body against its object selector `request`, expected body "the request has no request of the expected type" (core/facts/select.go:33, returned at connector/web/preset.go:703).
  - T028 (FR-004, F-G1-22): a document with a second top-level field against an operation with a single named field is a not_matched row. violations.json regenerated: 763 rows.
  - T008: a test for the summary check in Writer.Close (a header carrying a credential value makes Close fail). It passed when added; the check existed since I1.
- Run after the round (`out/i5-run3`): 65,644 records, pass 65,470, fail 3 (the gitlab backslash paths), not_run 171 (126 D-I-02, 39 end-to-end D-I-03, 4 P-01, 2 P-03); 0 schema-invalid; SC-002 counts 64,779 (64,651 judged, 128 not_run with a harness reason) + 7 + 4 = 64,790.

### Converge round 3
- Assessment: `mcp__parallax__grounded_verify`, same claim with the round 2 record; evidence limited to the non-test Go files (the full set exceeded the tool's 256 KB limit): refuted, 5 findings. Fixed, test first:
  - T034 (F-G3-04): when levels ask and allow give different outcomes, the observed outcome is the one that differs from the expected verdict (`combine`); before, the allow outcome was always reported, so a wrong ask result could pass.
  - T028 (F-G1-06): the research file's second case, a query key repeated where its selector expects one string value, is a refused row for each preset with a required string query selector whose key has no query matcher (a matcher on the key fails matching first; query matcher rules beyond literal values are P-02, spec.md:217).
  - T028 (F-G1-13): the base-path case. For each preset with an `{origin}` operation, a row whose origin option carries the base path `/harness-base` (new row field `connection_origin`) sends the conforming request, which is not under it; expected unknown. Presets that define an origin set named `origin` (bamboo_hr, aws_s3, chargebee, nvidia, slack and others) use `{origin}` for that set, so the case does not apply to them.
  - T040 (cli.md): the inventory note for a copy that differs from the lock gives both sha256 values.
- T017 (naming): tasks.md names `harness/oracle/refusal.json` for the six FR-008 paths; the rows are in `harness/oracle/e2e.json`, which holds every end-to-end row (refusal paths, allowed control, gate state, policy defaults, approval outcomes, match-only and the refused-method operations) because the I3 runner and SC-022 (T024) read one row set. This was not recorded in I3; it is recorded here.
- violations.json regenerated: 893 rows. Run after the round (`out/i5-run5`): 65,774 records, pass 65,600, fail 3 (gitlab backslash paths), not_run 171; 0 schema-invalid.

### Converge round 4 (matcher half)
- The full evidence set timed out twice (120 s); the matcher half (harness/matchcheck, harness/oracle/loader.go, spec, tasks, decisions) was assessed alone: refuted, 7 findings, not fixed (D-I-08): (1) T028 F-G1-22: no row with a single top-level field whose name differs; (2) T028 F-G1-05: the `present` violation is tried only on a preset's first JSON operation with field matchers; (3) T028 SC-003: ViolationRows emits nothing for a preset whose connection cannot open, including its F-G1-09 row; (4) T032: RunSensitive does not check that the valid variant matched an operation; (5) T030 F-G1-20: the GET/browse side is not sent; (6) T031: classes other than F-G1-18 are not checked for error text (the research file quotes none) or stage; (7) T027: Q-G1-1 is applied to any conforming request refused as ambiguous, from the observed result.

### D-I-07
- Phase: implementation I5 (converge) | Tool: mcp__parallax__decide
- Question: round findings went 24, 7, 5, then 7 on the matcher half alone; how to proceed?
- Options: A repeat rounds until none; B fix round 4, assess the other half once, then append a final round's findings to tasks.md as a Convergence phase and record the exit as not met if any are on done increments; C stop now and append round 4 findings; D fix round 4 and the other half, then stop without a final round
- Scores: A 28, B 85, C 38, D 52 (confidence 0.665) | Lead: 33
- Result: B. Superseded by D-I-08 before the round 4 fixes started.

### D-I-08
- Phase: implementation I5 (converge round 4) | Tool: mcp__parallax__decide
- Question: drive C: reached 100% full (953 GB used, 0 bytes free; D: has 31 GB). This run's Go build cache on C: is 1.6 GB. Bash tool output, written to a temp file on C:, fails (`sed: couldn't flush stdout: No space left on device`), and Go builds write their cache on C:. How to proceed?
- Options: A stop per the goal's stop procedure; B redirect GOCACHE and temp output into .scratch and continue; C delete this run's Go build cache and continue (the goal forbids deletes)
- Scores: A 90, B 22, C 3 (confidence 0.84) | Lead: 68
- Result: A. Stop section and final report in status.md.

### D-I-09
- Phase: implementation I5 (after the D-I-08 stop) | Tool: mcp__parallax__decide
- Question: C: is still at 0 bytes free, but small shell commands run again (the stop records committed as 10dfe02). Keep the stop, or resume with GOCACHE in .scratch and minimal output written to files in out/?
- Options: A keep the stop; B resume, stop again if a command cannot start
- Scores: A 32, B 68 (confidence 0.68) | Lead: 36
- Result: B. Go commands run with `GOCACHE=<workspace>/.scratch/gocache` set on the command line (no file changed); command output goes to `out/r4-*.log` and is read from there.

### Converge round 4 fixes
- Matcher half (the 7 findings above), test first:
  1. F-G1-22: a row with a single top-level field of another name (`{ harness_field }`), not_matched.
  2. F-G1-05: the missing-present violation is tried on each JSON operation with present pointers, separately from the field-value violation (row IDs end in `/present`).
  3. SC-003: a preset whose connection cannot be opened still gets its F-G1-09 row; the run records it not_run with the harness error.
  4. T032: the valid-request variant fails when it matches no operation, and carries only the sensitive names its operation accepts. This turned 3 presets from pass to fail, then: slack (its operations list `token` but not `code` or `client_secret`) now passes; datadog (no operation accepts `api_key` or `application_key`) and slack_socket_mode (only WebSocket handshakes accept `ticket`) have no valid request and are recorded not_run with that reason. These are properties of the presets.
  5. F-G1-20: the GET/browse request is sent as well (3 records: submit, browse, refused).
  6. T031: a rejection must come from the stage the class names; a rejection by `catalog.Decode` is a failure. The research file quotes error text only for F-G1-18, which keeps its text check.
  7. T027: a conforming request refused as ambiguous is a failure with no open-question label; the F-G1-01 rows carry Q-G1-1.
- Other half (assessed after D-I-09): 7 findings. Fixed, test first: T039 an allowed format suffix is removed after a parameter in the last segment (`/items/{id}.json`); T041 WebSocket operations are excluded from the FR-015 list and its direct count (111 → 106, SC-016 pass); T012 the detector decodes percent-escapes one by one (a stray `%` no longer hides `%2f`) and matches hex in any case. Covered by earlier records, not changed: T017 bodies for 8 capture errors (D-I-06); T017 file name refusal.json vs e2e.json (round 3; tasks.md may change only checkboxes and converge additions); T043 container and SC-020/SC-022 (D-I-01, D-I-03). Recorded here: the CLI has flags beyond contracts/cli.md (`run --schema --catalog --research`, `inventory --specs --catalog --no-commit-check`, `fetch-vendor-specs --dir`) with defaults that are the paths cli.md assumes; `--research` defaults to `../perimeter-harness-research.md` relative to the workspace root.
- violations.json: 898 rows. Run `out/r4-run2`: 65,780 records, pass 65,604, fail 3 (gitlab backslash paths), not_run 173 (126 D-I-02, 39 D-I-03, 4 P-01, 2 P-03, 2 sensitive valid variants with no accepting HTTP operation); 0 schema-invalid. Inventory `out/r4-inventory`: 182 presets, 178 compared, 4 not_run; FR-015 106 = 106.

### Converge round 5 (final, D-I-07)
- Assessment: `mcp__parallax__grounded_verify` in two halves (matcher; cmd, e2e, inventory, report, policycheck), one pass each, after commit a1b9c27. Matcher half: refuted, 4 findings; other half: refuted, 2 findings. All 6 are on [X] tasks (T028, T029, T032, T034, T040).
- Per D-I-07 they are appended to tasks.md as `## Phase 8: Convergence` (T045-T050) under the converge skill's append contract, and the I5 exit (converge adds no task for increments marked done) is recorded as not met.
- Trend of findings per round: 24, 7, 5, 14 (7 + 7, round 4 in two halves), 6.

### Phase 8 (T045-T050) record
- The goal hook reported the goal not satisfied while I5's exit was unmet, so the Phase 8 tasks were implemented, test first (each test failed first: `undefined: NotRun`, `undefined: sensitiveObserved`, `undefined: deniedText`, `undefined: violatingCandidates`, the inventory command reading the stored catalog).
  - T045: violateCapture handles rest captures (`{name*}`).
  - T046: each feature a preset's operations use (capture patterns, JSON field and present matchers, GraphQL) with no violating row gets a row the run records not_run with the reason (row field `not_run`), including presets whose connection cannot be opened.
  - T047: inventory reads the preset operations from the `--perimeter` checkout (the `--catalog` flag of `inventory` is removed), the same source as format_suffixes and trailing_slash.
  - T048: the direct no-grant and no-owner-allow denials must carry "This bunker does not have permission for this action." and "The owner policy does not allow this request."; a different text is a failure. Both texts are present in the run.
  - T049: fingerprint_only needs each sent sensitive name's own value shown as `sha256:` and no encoding of the raw value (e2e.Found).
  - T050: the F-G1-02/F-G1-05/F-G1-22 loops already try later operations until one yields a row; T046 records the rest. A test checks that every preset with capture patterns has an F-G1-02 row.
- T046's not_run rows first showed 45 presets with capture patterns and 10 with field matchers that had never been tested. Two builder gaps caused them, both fixed test first: exclusion patterns (`[^m].*|m(?:|[^e].*|e.+)` rejects only `me`) now yield their excluded literal as a violating value; fields required absent (`null`) are violated by sending them. All 55 rows then built and passed.
- violations.json: 957 rows. Run `out/t6-run`: 65,839 records, pass 65,663, fail 3 (gitlab backslash paths), not_run 173; 0 schema-invalid. Inventory `out/t5-inventory`: 182 presets, 178 compared, 4 not_run; FR-015 106 = 106.

### Converge round 6 (matcher half)
- `mcp__parallax__grounded_verify`, matcher half, after commit e420792: refuted, 3 findings.
  - T028 F-G1-05 (fixed, test first): the missing-present body is the conforming body with the first present pointer removed; before, it was rebuilt from the field matchers alone, dropping required selector values.
  - T028/T050 F-G1-22 (fixed, test first): the field-mismatch rows are tracked apart from the kind and decode rows, so a later operation with a named field gets them when the first GraphQL operation has field `*`; the not_run rows cover a preset with no such row. Test fixture `matchcheck/fixtures/test_graphql_fields.json` (first operation field `*`, second `items`). No shipped preset has this order today (checked: 1,703 named, 7 `fields` lists, 7 `*`).
  - T026 (not changed): the value `1` the builder sends for a query or header matcher is used only for presence matchers (`true`: 113 query, 14 header matchers; no other non-string value exists). A presence matcher needs some value for a conforming request; spec.md:217 parks only the matcher rules beyond the values a conforming request supplies (P-02).
- Run `out/t7-run`: 65,839 records, pass 65,663, fail 3, not_run 173; 0 schema-invalid.

### Converge round 7 (exit check)
- After commit 5f8b7ae, `mcp__parallax__grounded_verify` on both halves: other half supported, no findings; matcher half supported, no findings. Converge adds no task for increments marked done: the I5 exit is met.

### Converge round 8 (full-record combined check)
- A retry of the full-record combined `grounded_verify` (every [X] task, decisions.md from line 380, all non-test Go code but load.go, schema.go and the extract tool) completed: refuted, 2 findings, both fixed test first.
  - T028/T029 (FR-004, SC-003): violation rows built on an operation whose host the shipped config does not serve were refused with "this connection does not serve" and passed vacuously (7 rows: F-G1-06/07/09 for aws_s3, custom_api, tinfoil). ViolationRows now builds rows only from operations whose conforming request the connection serves, and RunRows records a row refused for its host as not_run, except F-G1-15, whose rule is that a wildcard slot does not cover another port. Remaining not_run: F-G1-09 for custom_api and tinfoil, whose shipped connection configs serve no host. Building the rows now sends each conforming request once; the matcher tests take 113 s (13 s before).
  - T001/T002 (contracts/cli.md): `run` builds the Perimeter binary (D-I-10 below).

### D-I-10
- Phase: implementation I5 (converge round 8) | Tool: mcp__parallax__decide
- Question: cli.md says `run` builds the Perimeter binary into --out and exits 2 on a build failure; cmdRun never built it. Implement, or record the deviation?
- Options: A implement (build cmd/perimeter from the checkout into <out>/bin with an overlay placeholder under <out>, exit 2 on failure); B record only (the end-to-end group does not run on this host, D-I-03)
- Scores: A 75, B 36 (confidence 0.695) | Lead: 39
- Result: A. `harness/cmd/failclosed/build.go`: `go build -overlay <out>/build/overlay.json -o <out>/bin/perimeter.exe .` in `<checkout>/cmd/perimeter` with GOWORK=off; the overlay replaces the checkout's `ui/dist/index.html`, which a source checkout lacks. summary.md names the binary. Test: a git repository with no cmd/perimeter gives exit 2 with "building the Perimeter binary". The checkout stays clean (git status empty, HEAD f3cbf08). Run `out/t10-run`: 65,837 records, pass 65,659, fail 3, not_run 175; binary 106 MB.

### Converge round 9 (full-record combined check)
- Same full-record check after 2ceefae: refuted, 2 findings, both fixed test first.
  - T046 (SC-003, F-G1-07): the query-key rules (unlisted key without open_params, open_params, templated key) are included in the not_run rows for features with no violating row. One new not_run row: F-G1-07 for tinfoil (its shipped config serves no host, so no request is built).
  - T017 (FR-017, SC-018): `e2e/refusal/ambiguity` tests F-G1-01's behavior and now carries Q-G1-1.
- violations.json: 956 rows. Run `out/t11-run`: 65,838 records, pass 65,659, fail 3, not_run 176; 0 schema-invalid.

### D-G5-01
- Phase: documentation (README.md commands) | Tool: mcp__parallax__decide
- Question: which Go invocation README.md documents as the exact build, test and run commands.
- Options: A explicit exports (GOMODCACHE, GOCACHE, GOTMPDIR, TMP, TEMP, TMPDIR, APPDATA under .scratch,
  GOTOOLCHAIN=local, GOWORK) then plain go build, go test, go run, as run; B scripts/go.sh, noting GOCACHE and
  GOMODCACHE stay at Go's defaults; C scripts/go.sh with GOCACHE and GOMODCACHE exported first
- Scores: A 90, B 12, C 50 (confidence 0.70) | Lead: 40
- Result: A.

### D-G5-02
- Phase: documentation (RESULTS.md check) | Tool: mcp__parallax__decide
- Question: how RESULTS.md's recorded check is extended to the other values it shares with summary.md (exit status,
  Perimeter and expectations commits, commit mismatch, CPU count).
- Options: A extend scripts/check-results.py and RESULTS.md's check section on branch 002, commit, then merge branch
  002 into 003-sdk-coverage; B the same change on 003-sdk-coverage only; C leave RESULTS.md as is
- Scores: A 88, B 35, C 10 (confidence 0.765) | Lead: 53
- Result: A. The check output now covers the header values; ALL EQUAL.
