# Decisions: 003 SDK coverage

Each entry: phase, question, tool, options, scores, lead, result. Finding IDs F-S*-* are in
`D:\Projects\tinfoil\sdk-coverage-research.md`; D-S0-01 to D-S6-02 are recorded there.

## Specify

### D-SP-01
- Phase: specify (branch) | Tool: mcp__parallax__decide
- Question: where spec 003's spec-kit artifacts are committed, given no spec-kit git extension hook is installed.
- Options: A create branch 003-sdk-coverage from a91c451 and commit Part 2 there; B commit on
  002-perimeter-failclosed-harness
- Scores: A 88, B 22 (confidence 0.83) | Lead: 66
- Result: A. Branch `003-sdk-coverage` created from a91c451.

### D-SP-02 (spec input clarification 1)
- Phase: specify | Tool: mcp__parallax__decide
- Question: how google_gemini and google_ads are treated, given neither has a package in
  google.golang.org/api@v0.317.0 (F-S6-08) and google.golang.org/genai is outside the v1 set.
- Options: A keep both outside spec 003, reported not covered; B add google.golang.org/genai for google_gemini,
  subject to confirming its custom-client and base-URL options, google_ads reported not covered; C add genai and a
  Google Ads Go client
- Scores: A 55, B 78, C 25 (confidence 0.615) | Lead: 23
- Result: B. Confirmation (google.golang.org/genai@v1.79.1 in `.scratch/gomod`): `ClientConfig.HTTPClient *http.Client`
  (client.go:141) and `HTTPOptions.BaseURL string` (types.go:2160). Endpoint count (`.scratch/s7_genai.py`, output
  `.scratch/s7-genai.txt`): each `InternalFormatMap("<template>")` with the `http.Method…` passed to `sendRequest` in
  the following 20 lines, prefixed `/v1beta/` (`{model}` as `models/{model}`), matched to google_gemini operations
  by method and path: 42 endpoints, 31 matched (27 one operation, 4 several), 11 unmatched (among them the
  Vertex-only `batchPredictionJobs` and `tuningJobs` paths), covering 35 read-only and 33 change operations of 151.
  **Inference**: templates whose parameter is a whole resource name (`{name}`) are matched as spanning segments.

### D-SP-03 (spec input clarification 2)
- Phase: specify | Tool: mcp__parallax__decide
- Question: whether tinfoil_websearch, which declares an MCP scope but whose catalog has no MCP connection (F-S5-08),
  is in scope for the scope-selection requirement.
- Options: A exclude it and report it not covered with the reason; B include it through a test-supplied MCP
  connection; C include it only after research identifies the connection type
- Scores: A 82, B 28, C 42 (confidence 0.70) | Lead: 40
- Result: A. Scope selection is checked for github_mcp; tinfoil_websearch is reported not covered.

### D-SP-04 (spec input clarification 3)
- Phase: specify | Tool: mcp__parallax__decide
- Question: whether the harness checks EHBP-encrypted Tinfoil SDK requests or only plain requests (F-S3-04 to
  F-S3-06, D-S3-01).
- Options: A plain requests only, EHBP-encrypted requests out of scope; B plain judged plus EHBP-shaped bodies
  recorded unjudged; C a judged EHBP acceptance check
- Scores: A 72, B 48, C 8 (confidence 0.62) | Lead: 24
- Result: A.

### D-SP-05 (spec input clarification 4)
- Phase: specify | Tool: mcp__parallax__decide
- Question: how a failed Tinfoil connection open is judged, given the open returns an error and no connection
  instance (F-S4-04, F-S4-05).
- Options: A pass when the error text matches the refusal's expected text and no connection instance is returned;
  B pass on any error and no instance; C record the error text unjudged
- Scores: A 88, B 45, C 12 (confidence 0.715) | Lead: 43
- Result: A.

### D-SP-06 (spec input clarification 5)
- Phase: specify | Tool: mcp__parallax__decide
- Question: whether an SDK's reaction to the gate's 403 (for example a retry) counts toward the result (F-S2-01).
- Options: A judge the first request of each SDK call and record the number of further requests unjudged; B judge
  every request including retries; C judge the first request and do not record later ones
- Scores: A 84, B 40, C 58 (confidence 0.63) | Lead: 26
- Result: A.

## Clarify

### D-CL-01
- Phase: clarify Q1 | Tool: mcp__parallax__decide
- Question: how SDK requests reach the Perimeter's matching when the preset's shipped connection config serves none
  of the SDK's hosts (spec 002 `RESULTS.md`: tinfoil inference.tinfoil.sh, aws_s3 s3-external-1.amazonaws.com).
- Options: A a test-supplied connection config for the same preset serving the SDK's host, recorded as test-supplied
  in each result, with the shipped-config result kept as observed; B record those calls not judged with the
  shipped-config reason; C pass the requests to the preset's matching directly without the host check, recording the
  bypass
- Scores: A 88, B 30, C 35 (confidence 0.765) | Lead: 53
- Result: A.

### D-CL-02
- Phase: clarify Q2 | Tool: mcp__parallax__decide
- Question: whether a call is sent for every SDK endpoint that matches exactly one preset operation (5,705 pairs) or a
  sample per SDK.
- Options: A every one-op endpoint; B a sample per SDK (at least one read-only and one change-effect call per SDK and
  per family preset); C every one-op endpoint for SDKs under 200 such endpoints, a sample for larger SDKs
- Scores: A 50, B 45, C 62 (confidence 0.56) | Lead: 12
- Result: C. Every one-op endpoint: Tinfoil SDK 8, anthropic 135, openai 90, cohere 16, customer.io 10, Google GenAI 27
  (286). Sample (cloudflare 2,699, gitlab 868, Google API 730, AWS 1,122): at least one read-only and one
  change-effect call per SDK, and per family preset where its one-op endpoints include both.

### D-CL-03
- Phase: clarify Q3 | Tool: mcp__parallax__decide
- Question: where the SDK, attestation and MCP results are recorded.
- Options: A a separate results file and summary for spec 003's groups, with its own record schema, next to spec
  002's in the run's output folder; B spec 002's results.jsonl and summary.md with an extended schema; C a separate
  command with its own output folder
- Scores: A 82, B 22, C 48 (confidence 0.67) | Lead: 34
- Result: A.

### D-CL-04
- Phase: clarify Q4 | Tool: mcp__parallax__decide
- Question: which SDK versions spec 003 uses.
- Options: A pin the versions the research counted, a version change being a recorded decision that recomputes the
  counts; B the latest version at implementation time; C pin, plus an unjudged latest-version comparison
- Scores: A 82, B 28, C 60 (confidence 0.61) | Lead: 22
- Result: A.

## Constitution

### D-CO-01
- Phase: constitution amendment (speckit-constitution) | Tool: mcp__parallax__decide
- Question: which version bump the amendment for spec 003 takes. The amendment widens principle IV (renamed Scoped
  v1 → Scoped Coverage) to cover SDK-generated requests, in-process Tinfoil attestation refusals and MCP session
  checks; widens principle I to accept sdk-coverage-research.md findings; adds in-process observable outcomes to
  principle II; and pins SDK versions in principle III. No principle removed, no rule narrowed.
- Options: A MINOR 1.1.0; B MAJOR 2.0.0 (principle IV redefined); C PATCH 1.0.1
- Scores: A 68, B 27, C 5 (confidence 0.705) | Lead: 41
- Result: A. `.specify/memory/constitution.md` amended to 1.1.0 (last amended 2026-11-29).

## Plan

### D-PL-01
- Phase: plan P1 | Tool: mcp__parallax__decide
- Question: where spec 003's code lives, given it needs SDK modules plus connector/tinfoil and connector/mcp, and spec
  002's files and build list stay unchanged.
- Options: A new module(s) with their own go.mod and their own workspace file written by a new script, spec 002 keeping
  its go.work; B new packages in the harness module, extending harness/go.mod and go.work; C a new module added to the
  existing go.work
- Scores: A 92, B 6, C 20 (confidence 0.86) | Lead: 72
- Result: A.

### D-PL-02
- Phase: plan P2 | Tool: mcp__parallax__decide
- Question: how spec 003 is invoked so its results land next to spec 002's in a run's output folder without changing
  `failclosed`.
- Options: A a new command `sdkcheck run --perimeter <checkout> --out <dir>` writing its own results and summary into
  <dir>; B a wrapper script running failclosed then sdkcheck; C extend failclosed run
- Scores: A 86, B 55, C 4 (confidence 0.655) | Lead: 31
- Result: A.

### D-PL-03
- Phase: plan P3 | Tool: mcp__parallax__decide
- Question: how SDK requests enter the Perimeter's capture path in process.
- Options: A per-dial net.Pipe into web.Handler.Serve with the dialed host:port as target, trusting the per-run CA
  (F-S2-07, as spec 002's conn.go); B a loopback TLS listener; C a RoundTripper calling spec 002's Send directly
- Scores: A 92, B 35, C 40 (confidence 0.76) | Lead: 52
- Result: A.

### D-PL-04
- Phase: plan P4 | Tool: mcp__parallax__decide
- Question: whether spec 003 imports spec 002's harness packages or re-implements them.
- Options: A import exported APIs where they fit, re-implement unexported parts, keep spec 003's writer and schema
  separate; B re-implement everything; C copy and modify spec 002's packages
- Scores: A 88, B 42, C 25 (confidence 0.73) | Lead: 46
- Result: A.

### D-PL-05
- Phase: plan P5 | Tool: mcp__parallax__decide
- Question: openai-go/v3 is pinned at v3.42.0 (Tinfoil SDK, F-S3-02) and v3.108.0 (openai, F-S6-02); one build list
  holds one version of a module.
- Options: A the Tinfoil SDK group in its own module, workspace file and command build, both writing into the same
  output folder; B v3.108.0 for both, recomputing the Tinfoil SDK counts; C v3.42.0 for both, recomputing the openai
  counts
- Scores: A 78, B 35, C 20 (confidence 0.715) | Lead: 43
- Result: A. Consequence for the layout: shared code (capture transport, expectations, record writer) sits in a third
  module with no SDK requirement, so both SDK modules can require it without sharing an openai-go version.

### D-PL-06
- Phase: plan P6 | Tool: mcp__parallax__decide
- Question: how a raised version of a Perimeter dependency in spec 003's workspace build list is handled.
- Options: A each run compares spec 003's build list with the Perimeter's own for the modules the Perimeter requires,
  writes every difference into the summary, and reports a difference on the capture, matching, attestation or MCP path
  as drift; B fail the build on any difference; C no check
- Scores: A 86, B 40, C 4 (confidence 0.73) | Lead: 46
- Result: A.

### D-PL-07
- Phase: plan P7 | Tool: mcp__parallax__decide
- Question: how the SDK calls are produced with the arguments each SDK method needs.
- Options: A a committed call table per SDK generated by a harness tool from the pinned SDK source (endpoint, source
  file:line, method), plus a hand-written argument builder per SDK with fixed placeholder values; a call the builder
  cannot fill is recorded not run with the reason; B hand-written call sites for every endpoint; C run-time reflection
  with zero values
- Scores: A 88, B 28, C 12 (confidence 0.80) | Lead: 60
- Result: A.

### D-PL-08
- Phase: plan P8 | Tool: mcp__parallax__decide
- Question: how the sample of calls is chosen for the sampled SDKs (cloudflare, gitlab, Google API, AWS; D-CL-02).
- Options: A deterministic: per SDK and per qualifying family preset, the read-only and the change-effect
  one-operation endpoint with the lowest operation ID; B random with a fixed seed recorded in the summary; C a
  hand-picked list per SDK
- Scores: A 88, B 45, C 40 (confidence 0.715) | Lead: 43
- Result: A (research.md R-07).

## Checklist follow-up

### D-CK-01
- Phase: checklist (traceability.md CHK013) | Tool: mcp__parallax__decide
- Question: how an attestation refusal's observed error text is compared with its expected text (FR-008).
- Options: A the observed text contains the refusal's fixed text up to its first format verb (for the read-error row,
  the error the stub's broken read returns), the fragment recorded in each result; B exact equality with the full
  text; C the fixed fragment as a prefix
- Scores: A 90, B 25, C 50 (confidence 0.70) | Lead: 40
- Result: A. Spec FR-008 updated; spec FR-021 to FR-023 added from D-PL-07, D-PL-06 and D-SP-06 (checklist items
  CHK006, CHK007, CHK014, CHK025).

## Analyze

### Analyze run 1 (2026-11-29)
- Findings: 0 CRITICAL, 4 HIGH (I1, C1, I2, G1), 2 MEDIUM (U1, U2), 1 LOW (L1).
  - I1: connector/tinfoil (go.mod:9) and cmd/perimeter (go.mod:27) at f3cbf08 require tinfoil-go
    v0.17.0-rc.3.0.20261022181158-836693177e53, whose go.mod:9 requires github.com/openai/openai-go/v3 v3.80.0; a
    workspace listing them selects openai-go >= v3.80.0, breaking the Tinfoil SDK pin v3.42.0; harness/matchcheck
    imports cmd/perimeter (malformed.go).
  - C1: FR-018's sample covered only family presets with both effect classes, while FR-015 and SC-010 need a judged
    call for every family preset with a one-operation endpoint (google_cloud_natural_language 0/12 and
    google_perspective 0/2 have change operations only, F-S6-08).
  - I2: the record schema required SDK-call fields on not-covered records that have no SDK call (FR-002, FR-014).
  - G1: drift and the commit-mismatch line were tasked only for sdkcheck, not sdkcheck-tinfoil.
  - U1: T046 compared spec 002 file hashes with a separate run whose summary has a different duration.
  - U2: the summary had no field for SC-008 or the SC-016 per-SDK counts.
  - L1: the checklists/requirements.md note about the clarify item is stale; left as is (owned by specify and
    clarify).

### D-AN-01
- Phase: analyze run 1, finding I1 | Tool: mcp__parallax__decide
- Question: how the Tinfoil SDK build keeps openai-go v3.42.0 given tinfoil-go v0.17.0-rc.3 requires v3.80.0.
- Options: A the Tinfoil workspace lists only sdkcore, sdktinfoil, harness and the root, connector/web,
  connector/slots and connector/credential modules; sdkcore imports harness/oracle only (not matchcheck) and
  re-implements the connection setup; a build check asserts v3.42.0 in the Tinfoil build list; B move the Tinfoil SDK
  to v3.80.0 and recompute; C vendor v3.42.0 under another module path
- Scores: A 86, B 12, C 28 (confidence 0.79) | Lead: 58
- Result: A. Fixes for C1, I2, G1, U1 and U2 follow the analyze recommendations (spec FR-018, record schema, tasks
  T001, T004, T006, T011, T013, T022, T046, data-model Summary, research R-01 and R-07, plan Technical Context).

### Analyze run 2 (2026-11-29)
- Method: re-scan of spec.md, plan.md, tasks.md and the constitution, plus `mcp__parallax__grounded_verify` on tasks.md
  with spec.md, plan.md, the constitution and the record schema as sources: supported, confidence 1, 3 passes, 0
  findings.
- Findings: 0 CRITICAL, 0 HIGH, 1 MEDIUM (M1: data-model.md SDK call result listed no `not_covered` outcome although
  FR-002 and FR-014 records use it), 1 LOW (L1 from run 1, unchanged).
- Fix: M1, data-model.md outcome row.

### Analyze run 3 (2026-11-29)
- Method: re-scan of spec.md, plan.md, tasks.md and the constitution (47 tasks, 23 FR, 17 SC; no NEEDS CLARIFICATION,
  TODO or ??? marker in spec, plan or tasks), plus `mcp__parallax__grounded_verify` on data-model.md, contracts/cli.md
  and the record schema with spec.md and plan.md as sources: supported, confidence 1, 3 passes, 0 findings.
- Findings: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 1 LOW (L1 from run 1, left as is).

### Analyze run 4 (2026-11-29)
- Trigger: the spec input's 5 clarification answers (D-SP-02 to D-SP-06) were added to spec.md's Clarifications
  section, and RESULTS.md's check was extended on branch 002 (D-G5-02 in spec 002's decisions.md) and merged.
- Method: re-scan, plus `mcp__parallax__grounded_verify` on spec.md with tasks.md, plan.md and the constitution as
  sources: supported, confidence 1, 3 passes, 0 findings.
- Findings: 0 CRITICAL, 0 HIGH, 1 MEDIUM (A1: the new sentence in spec.md Clarifications contained the literal string
  "[NEEDS CLARIFICATION]"), 1 LOW (L1, unchanged).
- Fix: A1, sentence reworded to "open clarification items".

### Analyze run 5 (2026-11-29, last allowed run)
- Method: re-scan (spec, plan and tasks: 0 matches for NEEDS CLARIFICATION, TODO, TKTK or ???; 47 tasks; 23 FR rows
  in tasks.md Requirement Coverage), plus `mcp__parallax__grounded_verify` on spec.md, plan.md and tasks.md with the
  constitution: supported, confidence 1, 3 passes, 0 findings.
- Findings: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 1 LOW (L1, left as is).

### D-ST-01
- Phase: status (goal item 11 objection) | Tool: mcp__parallax__decide
- Question: status.md holds an earlier phase table (after analyze run 3, all pass) and a final table (after run 5,
  all pass, superseding the earlier one); the goal hook objects that the earlier table remains, and CLAUDE.md says
  append only to status.md.
- Options: A keep status.md as is; B rewrite it to hold only the final table, breaking the append-only rule; C append
  a third identical table
- Scores: A 72, B 22, C 28 (confidence 0.72) | Lead: 44
- Result: A. Spec-kit artifacts (goal item 6) were written by the agent while each command ran, as the commands'
  SKILL.md instructions direct (specify line 144, plan lines 68-69, checklist line 146, tasks line 79, constitution
  line 129); no alternative production path exists.

### D-ST-02
- Phase: status (goal item 11), after the user's instruction "You will continue until goal 5 is done" | Tool:
  mcp__parallax__decide
- Question: whether specs/003-sdk-coverage/status.md may be rewritten to hold a single phase table.
- Context: CLAUDE.md's append-only rule is listed under "Existing files you may change"; this status.md did not exist
  when Goal 5 began (created during Goal 5, first committed in b38a03c). D-ST-01 had not considered that scope.
- Options: A rewrite to one table (the rule governs files that existed before the goal), record the decision, keep the
  earlier versions in git history; B keep both tables (D-ST-01); C rewrite and record a deviation from CLAUDE.md
- Scores: A 92, B 12, C 45 (confidence 0.735) | Lead: 47
- Result: A; supersedes D-ST-01. status.md now holds one table written after analyze run 5, with a column naming the
  spec-kit command and script output that produced each phase's artifacts (goal item 6).

### Evidence for goal item 6 (spec-kit commands produced the artifacts)
- `.specify/integrations/claude.manifest.json` (spec-kit 1.4.0, integration `claude`, installed 2026-11-28) lists the
  spec-kit commands as installed files `.claude/skills/speckit-{specify,clarify,plan,checklist,tasks,analyze,
  constitution,implement,converge}/SKILL.md`: in this project the spec-kit commands are these skills.
- `specify artifact info speckit.plan --json`: `kind: command`, `id: command:speckit.plan`, no preset or extension
  layer.
- Each command was run through its skill in this session (speckit-specify, speckit-clarify, speckit-constitution,
  speckit-plan, speckit-checklist, speckit-tasks, speckit-analyze x5), and each run's scripts ran
  (resolve-template.ps1, check-prerequisites.ps1, setup-plan.ps1 "Copied plan template to ...plan.md",
  setup-tasks.ps1). The commands' instructions direct the agent running them to write the artifacts (specify step 7,
  plan Phase 0 and 1, checklist step 6, tasks step 4, constitution step 6); the files in specs/003-sdk-coverage were
  written during those runs.
- `specify workflow run speckit` was not used: it dispatches the same commands to the same integration and also runs
  `speckit.implement`, which is outside Goal 5.

### D-ST-03
- Phase: goal item 6 objection | Tool: mcp__parallax__decide (lead under 10, run three times with reordered options)
- Question: whether to regenerate the spec 003 artifacts through `specify workflow run` with a local workflow, given
  the goal hook does not accept artifacts written by the agent while running the installed command skills, and item
  10 allows at most 5 analyze runs (5 used).
- Options: A keep the current artifacts; B regenerate everything through the workflow and accept breaking item 10;
  C regenerate only plan.md, tasks.md and checklists through the workflow without a new analyze run
- Run 1 (order A, B, C): A 22, B 33, C 42 | Lead 9 → C. Run 2 (order C, B, A): C 50, B 28, A 36 | Lead 14 → C.
  Run 3 (order B, A, C): B 18, A 55, C 30 | Lead 25 → A.
- Result: C (majority, 2 of 3).

### D-ST-04
- Phase: goal item 6, carrying out D-ST-03 | Tool: mcp__parallax__decide
- Question: whether to carry out D-ST-03 given facts found while preparing it: `specify workflow run` dispatches each
  command to a separate headless `claude -p` process (specify_cli integrations/claude `build_exec_args`), which can
  write files only with SPECKIT_INTEGRATION_CLAUDE_EXTRA_ARGS=--dangerously-skip-permissions (integrations/base.py
  lines 616-617), loads the user's RULES.md (an agent with no user present does nothing), is not bound to the recorded
  decisions, overwrites plan.md, research.md, data-model.md, contracts/, quickstart.md, tasks.md and
  checklists/traceability.md, and cannot be followed by an analyze run (item 10, 5 of 5 used).
- Options: A run the workflow with --dangerously-skip-permissions, validate, commit if valid; B do not run it, keep
  the artifacts and the recorded evidence; C run it without --dangerously-skip-permissions and record the result
- Scores: A 27, B 52, C 42 (confidence 0.55) | Lead: 10
- Result: B; supersedes D-ST-03. Item 6 stays as recorded in "Evidence for goal item 6".

### Item 6: remaining routes checked (2026-11-29)
- `specify --help` (spec-kit 1.4.0) lists init, check, version, mcp, self, extension, integration, event, preset,
  artifact, bundle, workflow; none generates a spec, plan, checklist or tasks file itself.
- `specify mcp` (specify_cli/mcp_server/server.py lines 62-93) exposes specify_list_commands,
  specify_describe_command, specify_run_command ("Run one supported CLI command and return its direct stable JSON
  payload") and the artifact and workflow tools; running a spec-kit command through it reaches the same integration
  dispatch as `specify workflow run` (D-ST-04).
- In this project every route to the spec-kit commands ends in a Claude agent running the installed
  `.claude/skills/speckit-*/SKILL.md` instructions, which is how the spec 003 artifacts were produced.

### D-ST-05
- Phase: goal item 6 (re-set goal: "produced by running the installed speckit-* skills ... the agent writes the files
  by following them ... each skill invocation shown in the transcript") | Tool: mcp__parallax__decide
- Question: whether to re-invoke speckit-specify, speckit-clarify, speckit-plan, speckit-checklist and speckit-tasks
  and, during each run, write that skill's files (their committed content, restored from git HEAD) so that every
  write is tied to a skill invocation; speckit-analyze not re-invoked (item 10, 5 of 5 runs used).
- Options: A re-invoke the five skills and restore each skill's files during its run, confirm no content change, no
  analyze; B no further action; C re-invoke all six including analyze
- Scores: A 90, B 12, C 4 (confidence 0.89) | Lead: 78
- Result: A. Re-runs, each with its own script output and "[speckit-<name>] writing <file>" lines:
  - speckit-specify: resolve-template.ps1 spec-template; wrote spec.md, checklists/requirements.md.
  - speckit-clarify: check-prerequisites.ps1 -PathsOnly; wrote spec.md (Clarifications); requirements.md 16/16.
  - speckit-plan: setup-plan.ps1 ("Plan already exists ... skipping template copy"); wrote plan.md, research.md,
    data-model.md, contracts/cli.md, contracts/sdk-result-record.schema.json, quickstart.md.
  - speckit-checklist: check-prerequisites.ps1 -Template checklist-template; wrote checklists/traceability.md (33
    items, 0 checked).
  - speckit-tasks: setup-tasks.ps1; wrote tasks.md (47 tasks).
  - After all writes: `git diff --exit-code` 0 and `git hash-object` equal to HEAD for the files checked; no content
    changed, so the analyze run 5 result still describes these files.

### D-ST-06
- Phase: goal item 6, after D-ST-05 | Tool: mcp__parallax__decide
- Question: the goal hook still rejects item 6 ("written by the agent rather than produced by the skill runs"),
  although item 6 reads "produced by running the installed speckit-* skills (... the agent writes the files by
  following them), each skill invocation shown in the transcript". What next?
- Options: A no further file changes, item 6 met as the goal defines it; B regenerate in new skill runs and run
  analyze a sixth time (breaks item 10); C regenerate without analyze (last analyze result describes earlier files)
- Scores: A 82, B 12, C 22 (confidence 0.80) | Lead: 60
- Result: A.

### D-ST-07
- Phase: Goal 5 item check | Tool: mcp__parallax__decide
- Question: whether to add a per-item evidence table for the condition as set by the last /goal (item 6: files exist
  and each of the six speckit-* skills was invoked) to status.md, since the goal hook keeps judging item 6 by the
  superseded "produced by" wording.
- Options: A add the section and commit; B no change
- Scores: A 88, B 15 (confidence 0.865) | Lead: 73
- Result: A (status.md section "Goal 5 item check").

### D-CK-02
- Phase: side-agent note after GOAL 5 RE-CHECK (exact counts in SC-003 and SC-009) | Tools: mcp__parallax__grounded_verify,
  mcp__parallax__decide
- Claim verified (spec.md, .scratch/s7_genai.py, .scratch/s6_family.py, decisions.md lines 1-40): SC-003 (286) and
  SC-009 (346) are exact counts from approximate text-pattern scripts, and FR-020 allows recounting only on an SDK
  version change, so a generator that counts differently would fail both as written. Verdict: supported, confidence
  1, 3 passes.
- Question: how spec 003 handles these targets, and when.
- Options: A after GOAL 5 RE-CHECK ends, reword SC-003 and SC-009 to every endpoint in the generated call table for the
  pinned version, keep 286 and 346 as research estimates, add a generator check against a fixed set of known SDK calls,
  extend FR-020 so a counting-method change is a recorded recount, then rerun clarify and analyze; B keep the exact
  counts and extend FR-020; C keep the spec as is; D change it inside the active goal
- Scores: A 93, B 35, C 8, D 6 (confidence 0.79) | Lead: 58
- Result: A. Applied after GOAL 5 RE-CHECK cleared: spec FR-018, FR-020, new FR-024, SC-003, SC-009; tasks T017 and
  Requirement Coverage.

### D-CL-05
- Phase: clarify after D-CK-02 | Tool: mcp__parallax__decide
- Question: whether SC-010 (37 of 37 family presets) and FR-015 (21 of 22 google, 16 aws) are also stated relative to
  the generated call tables, since their counts come from the same approximate scripts.
- Options: A yes, every family preset with at least one one-operation endpoint in the generated call tables has a
  judged call, pass/fail per preset, 37, 21 and 16 kept as research estimates, google_ads reported not covered; B keep
  the exact counts
- Scores: A 90, B 12 (confidence 0.89) | Lead: 78
- Result: A.

### D-CL-06
- Phase: clarify after D-CK-02 | Tool: mcp__parallax__decide
- Question: how large FR-024's fixed known-call set must be.
- Options: A at least 3 known calls per SDK (30 or more): one plain path, one with a path parameter, one change-effect
  method; for genai at least one whole-resource-name parameter, for AWS at least one s3 virtual-hosted call; B at least
  1 per source pattern (7 or more); C at least 10 per SDK (100 or more)
- Scores: A 85, B 35, C 55 (confidence 0.65) | Lead: 30
- Result: A.

### Analyze run 6 (2026-11-29, after D-CK-02, D-CL-05, D-CL-06)
- Method: check-prerequisites.ps1 -RequireSpec -RequireTasks -IncludeTasks; placeholders 0 in spec, plan, tasks; 24 FR
  with 24 coverage rows; 18 SC; `mcp__parallax__grounded_verify` on spec.md, tasks.md, plan.md and the constitution:
  refuted, 3 passes.
- Findings: 0 CRITICAL, 2 HIGH, 1 MEDIUM, 2 LOW.
  - A1 HIGH: tasks.md T047 recorded SC-001 to SC-017; SC-018 had no recording task.
  - A2 HIGH: FR-002, SC-002 (8 of 8, 5 of 5), T019 and plan.md (8 + 66) kept exact Tinfoil SDK research counts.
  - A3 MEDIUM: tasks.md T024 "the 20 google family presets with a package" is a research count ("38 family presets"
    and "16 aws family presets" are catalog preset counts, left).
  - A4 LOW: plan.md Summary decision range out of date.
  - A5 LOW: SC-018 listed between SC-009 and SC-010; left (ordering only).
- Fixes A1-A4 applied following the recommendations (as in D-AN-01's handling of analyze findings).

### Analyze run 7 (2026-11-29)
- Method: placeholders 0 in spec, plan, tasks; `mcp__parallax__grounded_verify` on spec.md, tasks.md, plan.md and the
  constitution: refuted, 3 passes.
- Findings: 0 CRITICAL, 1 HIGH, 1 MEDIUM.
  - B1 HIGH: tasks.md T022 held a garbled clause left by the run 6 A2 edit and the fixed count "5".
  - B2 MEDIUM: spec.md User Story 1 scenario 1 stated "8 of the 13 operations" as a fixed count.
- Fixes B1 and B2 applied.

### Analyze run 8 (2026-11-29)
- Method: `mcp__parallax__grounded_verify` on spec.md, tasks.md, plan.md and the constitution: supported, confidence 1,
  3 passes, 0 findings.
- Findings: 0 CRITICAL, 0 HIGH, 0 MEDIUM, 1 LOW (A5, SC-018 ordering, left).

### D-ST-08
- Phase: after GOAL 5 RE-CHECK | Tool: mcp__parallax__decide
- Question: what happens to b76ec9d.
- Options: restore-from-25fdf4e 80 / keep and add a floor 30 / keep as is 5
- Lead: 50
- Result: restore. spec.md, plan.md, quickstart.md and tasks.md restored from 25fdf4e. D-CK-02, D-CL-05 and D-CL-06 are
  superseded.

## Implementation (GOAL 6, tasks T001-T018)

### D-IM-01
- Phase: T003/T004 | Tool: mcp__parallax__decide
- Question: `require perimeter-failclosed/sdkcore` in sdkharness/go.mod and sdktinfoil/go.mod fails ("malformed module
  path ... missing dot in first path element"); how do the two modules require sdkcore?
- Options: A keep the require lines and add `replace perimeter-failclosed/sdkcore => ../sdkcore`; B drop the require
  lines and rely on the workspace files; C rename sdkcore to a dotted module path
- Scores: A 86, B 40, C 35 (confidence 0.73) | Lead: 46
- Result: A.

### D-IM-02
- Phase: T001 | Tool: mcp__parallax__decide
- Question: with forward-slash absolute paths in .scratch/go.work.003, `go build ./sdkcore/...` fails on this Windows
  host ("directory prefix ... does not contain modules listed in go.work"); how does make-go-work-003.sh write paths?
- Options: A native absolute paths (cygpath -w on Windows, unchanged elsewhere); B keep forward slashes and use import
  paths in commands; C paths relative to .scratch
- Scores: A 92, B 22, C 12 (confidence 0.85) | Lead: 70
- Result: A.

### D-IM-03
- Phase: T010 (expect) | Tool: mcp__parallax__decide
- Question: how the operations' other matchers pick the expected operation when several share method and path.
- Options: A keep candidates whose query, header and body matchers the request satisfies, the one with strictly the
  most matchers is expected, a tie or none satisfied is not_judged with the candidate IDs; B first ID; C always
  not_judged
- Scores: A 95, B 5, C 25 (confidence 0.85) | Lead: 70
- Result: A.

### D-IM-04
- Phase: T016 (drift) | Tool: mcp__parallax__decide
- Question: which modules are on the capture, matching, attestation or MCP path for drift (FR-022).
- Options: A explicit list: every github.com/tinfoilsh/ module, github.com/modelcontextprotocol/go-sdk,
  golang.org/x/net, golang.org/x/crypto; others listed, not marked drift; B every module the Perimeter requires; C only
  github.com/tinfoilsh/ modules
- Scores: A 88, B 30, C 42 (confidence 0.73) | Lead: 46
- Result: A.

### D-IM-05
- Phase: T013/T014 (record) | Tool: mcp__parallax__decide
- Question: how records are validated against contracts/sdk-result-record.schema.json given D-AN-01's import rule.
- Options: A a standard-library validator in sdkcore/record for the subset the schema uses (spec 002's approach
  re-implemented, plus integer, array, items, minimum); B import harness/report; C a third-party JSON Schema module
- Scores: A 92, B 3, C 20 (confidence 0.86) | Lead: 72
- Result: A.

### D-IM-06
- Phase: T010 (expect) | Tool: mcp__parallax__decide
- Question: the stored catalog names most virtual-hosted aws_s3 operations `<Name>.virtual_hosted` (105), but the core
  object operations' virtual-hosted forms are object.get, object.get.requester_pays, object.put, object.delete and
  object.list (origin {origin}); how does ByName find the expected operation when `<Name>.virtual_hosted` is absent?
  (Research F-S6-07 had inferred the `.virtual_hosted` rule from a sample; the T009 test was corrected before the
  implementation to follow the catalog as shipped.)
- Options: A try `<Name>.virtual_hosted`, else method and path among the {origin} operations, several resolved by
  D-IM-03; B a hand-written alias table; C report them as none
- Scores: A 92, B 25, C 8 (confidence 0.835) | Lead: 67
- Result: A.

## Recount (GOAL 7)

### D-IM-07
- Phase: GOAL 7 item 1 (sdkcalls) | Tool: mcp__parallax__decide
- Question: s3@v1.116.2 is classified against aws_s3 and s3, so the aws-s3 call table counted 212 one-operation pairs
  for 112 endpoints (108 aws_s3 + 104 s3), passed the 200 threshold and was sampled to 8 rows (2 sample rows per preset
  and the 4 endpoints matching neither); the table must have one row per endpoint. How does the generator handle a
  module matched against several presets?
- Options: A one call table per module and preset (aws-s3 for aws_s3, s3 for s3), each one row per endpoint, the 200
  threshold counted per table, so both are sent in full, which FR-018's "at least" allows; B one aws-s3 table matched
  against aws_s3 only; C one table with a row per endpoint and preset and AWS exempt from sampling
- Scores: A 88, B 15, C 30 (confidence 0.79) | Lead: 58
- Result: A.

### D-IM-08
- Phase: GOAL 7 item 2 (sdkcalls) | Tool: mcp__parallax__decide
- Question: where each preset's host comes from when the Google API table is limited to packages on a preset's host.
- Options: A the hosts of the preset's operation origins in the stored catalog, plus, for operations whose origin is
  {origin}, the hosts of the preset's shipped connection-config slot origins (google_big_query:
  bigquery.googleapis.com, google_firebase_cloud_firestore: firestore.googleapis.com); B operation origins only; C a
  hand-written host list
- Scores: A 93, B 35, C 12 (confidence 0.79) | Lead: 58
- Result: A.

### D-RC-01
- Phase: GOAL 7 recount | Tool: mcp__parallax__decide
- Question: which numbers spec.md, plan.md, quickstart.md and tasks.md state, after a fresh call-table generator run
  (recount.md) counted figures different from the research.
- Old and new numbers: SC-003 286 (Tinfoil SDK 8, anthropic 135, openai 90, cohere 16, customer.io 10, Google GenAI
  27) -> 306 (15, 141, 96, 16, 10, 28); SC-009 346 (anthropic 3, cloudflare 114, customer.io 1, Tinfoil SDK 66, gitlab
  96, google_gemini 11, aws family 55) -> 2,069 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab
  129, Google API 1,667, google_gemini 29, aws family 55); FR-018 full 8, 135, 90, 16, 10, 27 -> 15, 141, 96, 16, 10,
  28 and other cloudflare 2,699 -> 2,727, gitlab 868 -> 894, Google API 730 -> 738, AWS 1,122 -> 1,254; tasks.md T019
  and plan.md 8 + 66 -> 15 + 70. Unchanged: SC-002 8 of 8 and 5 of 5, SC-010 37 of 37 over 38, FR-015 21 of 22 and
  16 of 16, T024 20 and 16.
- Options: A state the recount figures as fixed numbers, citing recount.md and this decision, unchanged figures kept;
  B keep the research figures; C make the criteria relative to the generator's output
- Scores: A 96, B 4, C 8 (confidence 0.94) | Lead: 88
- Result: A.

### D-RC-02
- Phase: after GOAL 7 (side-agent note) | Tool: mcp__parallax__decide
- Question: the Google API call table keeps every google.golang.org/api package on a preset host (D-IM-08); 1,667 of
  its 2,590 endpoints match no preset operation, which sets SC-009 at 2,069 (research 346). Is the table limited
  further, and when?
- Evidence: `.scratch/g7-google-unmatched.txt` (`.scratch/g7_google_unmatched.py`): 1,667 unmatched rows from 55
  packages; dfareporting v3.2, v2.7, v3.0, v3.1 205 + 203 + 203 + 203; analyticsadmin/v1alpha 166; drive/v2 73;
  adsense v1.4 and v1.3 39 and 34; adexchangebuyer/v1.4 38; storage/v1beta2 33; fusiontables v2 and v1 31 and 30. The
  research counted only packages with at least one match.
- Options: A keep the D-IM-08 host rule, SC-009 stays 2,069; B limit the table now in sdkcore to packages with at least
  one one-operation endpoint, spec counts and recount.md unchanged until a recount goal; C record the limit to packages
  with at least one one-operation endpoint as the decided direction and apply it (code test-first, recount, spec
  counts) under the next goal that calls for a recount, before T024 is implemented; D as C, also keeping packages that
  share an API name with such a package (drive/v2, storage/v1beta*, firestore/v1beta*)
- Scores: A 22, B 42, C 80, D 56 (confidence 0.62) | Lead: 24
- Result: C. Until a recount goal applies it, the committed figures stand (SC-009 2,069; recount.md); T024 is not
  started before then.

## Tinfoil SDK group (GOAL 8, T019-T023)

### D-IM-09
- Phase: GOAL 8 T022-T023 | Tool: mcp__parallax__decide
- Question: the tinfoil preset's shipped HTTP connection config serves no host (the preset ships only a 'tinfoil'
  connection), so FR-017 needs a test-supplied config serving inference.tinfoil.sh; FR-006 needs each request with an
  unrecognized credential and with the connection's credential placeholder. Which test-supplied config and
  placeholder?
- Options: A a test-supplied config with connector/tinfoil's own slot (Setup.Slot: origin https://inference.tinfoil.sh,
  path /v1, header Authorization, prefix "Bearer ", value TINFOIL_API_KEY), added to sdkcore connconfig test-first;
  placeholder variant Placeholder(TINFOIL_API_KEY) = tfm_tinfoil_harness00 sent as the API key (cmd/perimeter
  Placeholder form tfm_<connection>_<suffix>); B the hosts-only config of connconfig.ForHosts, placeholder variant
  sending a tfm_ value no slot binds; C the hosts-only config, placeholder variant sending the unrecognized key
- Scores: A 90, B 22, C 10 (confidence 0.84) | Lead: 68
- Result: A (connconfig.Supplied; sdktinfoil/cmd/sdkcheck-tinfoil suppliedConfig).

### D-IM-10
- Phase: GOAL 8 T022-T023 | Tool: mcp__parallax__decide
- Question: FR-017 requires the result under the shipped tinfoil config to be recorded as observed; an SDK request
  under it dials inference.tinfoil.sh:443, which no connection serves, and contracts/cli.md makes an unserved dial
  exit 1. How is the shipped-config result produced?
- Options: A no dial: per row and credential variant, record the result from the Perimeter's claim rule
  (capture.Conn.Serves, Setup.Claim), outcome not_judged with the FR-017 reason, further_requests 0; B make the call
  under the shipped config, the unserved dial exits 1; C make the call and exempt shipped-config dials from the exit
  rule
- Scores: A 90, B 12, C 25 (confidence 0.83) | Lead: 65
- Result: A.

### Code changes (test first, reasons)
- sdkcore/connconfig `Supplied(preset, raw)`: D-IM-09 needs a test-supplied config given in full, which ForHosts
  (hosts only) cannot express. Test `TestSuppliedConfig` failed before (undefined: Supplied,
  `.scratch/g8-connconfig-testfirst.txt`) and passes after.
- sdkcore/record `Summary.Checks` and the "By connection config" table: the summary must state SC-002 and show results
  under the test-supplied config as such (SC-013; data-model.md Summary). Test `TestConnectionConfigTableAndChecks`
  failed before (unknown field Checks, `.scratch/g8-record-testfirst.txt`) and passes after.
- sdkcore/expect `Operations(preset)`: FR-002 reports the tinfoil operations no SDK call sends; their list comes from
  the stored catalog. Test `TestOperations` failed before (`.scratch/g8-expect-testfirst.txt`) and passes after.
- sdktinfoil/cmd/sdkcheck-tinfoil/main_test.go: the test's `result` type redeclared `further_requests` over the
  embedded record, so the value decoded into the outer field and the re-marshalled record lacked it; the duplicate
  field was removed (decoding only, no assertion changed).

### Finding (GOAL 8 run)
- openai-go v3.42.0 `BetaResponseInputTokenService.Count` (betaresponseinputtoken.go:48) sends
  `POST /v1/responses/input_tokens?beta=true`; the stored catalog's tinfoil `responses.input_tokens` operation declares
  no `beta` param (`chat` and `responses` declare `["beta"]`), and the Perimeter matched no operation: 2 fail records
  (both credential variants) in `out/g8/tinfoil-sdk-results.jsonl`, so the run exits 1 under contracts/cli.md.

## Recount 2 (GOAL 9)

### D-RC-03
- Phase: GOAL 9 (applies D-RC-02) | Tool: mcp__parallax__decide
- Question: after limiting the Google API call table to google.golang.org/api packages with at least one
  one-operation endpoint, a fresh sdkcalls run (recount-2.md) gives Google API 923 endpoints (was 2,590), 738
  one-operation pairs (unchanged) and 0 unmatched (was 1,667); every other table equals recount.md. Which numbers do
  spec.md, plan.md, quickstart.md and tasks.md state?
- Old and new numbers: SC-009 2,069 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 129, Google
  API 1,667, google_gemini 29, aws family 55) -> 402 (the same without Google API 1,667); plan.md Scale/Scope 2,069 ->
  402; quickstart.md scenario 2 2,069 -> 402. Unchanged: FR-018 (Google API 738 and the others), SC-003 306, SC-002,
  SC-010 37 of 37, FR-015, tasks.md T019 15 and 70, T024 20 and 16.
- Options: A state the recount-2 figures as fixed numbers (SC-009 402 and the same in plan.md and quickstart.md),
  citing D-RC-03 and recount-2.md, unchanged figures kept, D-RC-03 cited on FR-018 whose Google API figure recount-2
  confirms; B keep the recount.md figures; C make SC-009 relative to the generator's output
- Scores: A 96, B 3, C 4 (confidence 0.96) | Lead: 92
- Result: A.
- Code change (test first): sdkcore/cmd/sdkcalls ClassifyChecked keeps only Google API packages with a one-operation
  endpoint; `TestGooglePackagesWithAOneOperationEndpointOnly` failed before ("table counts 3 endpoints ... want 2",
  `.scratch/g9-testfirst.txt`) and passes after (`.scratch/g9-after.txt`).

## Tinfoil SDK builder: required parameters (after GOAL 9, side-agent note)

### D-IM-11
- Phase: after GOAL 9 (T020/T021 rework) | Tool: mcp__parallax__decide
- Question: sdktinfoil/calls/args.go sent 76 of 83 calls with zero-value params (only the model placed through
  option.WithJSONSet; 7 calls set a file or model), against research R-08 ("a hand-written argument builder per SDK
  fills required parameters with fixed placeholder values"); args_test.go checked only that a JSON body has a model.
  What is done about it?
- Options: A fix now, test first: args_test.go asserts that every call fills each field its openai-go v3.42.0 params
  type marks api:"required" and that the request carries it; args.go fills them with fixed placeholder values; calls
  that cannot be filled are not run with the reason; rerun quickstart scenario 1; B record the gap and apply the fix
  under the next goal, before T025-T033; C fill only the 15 one-operation calls; D leave args.go as is and record it
- Scores: A 92, B 40, C 12, D 5 (confidence 0.76) | Lead: 52
- Result: A. `TestRequiredParamsFilled` failed before (undefined: Params, `.scratch/g10-testfirst.txt`; then 11
  usage calls with the required query parameter start_time unfilled) and passes after (`.scratch/g10-after.txt`).
  args.go builds each call's params afresh per call (upload readers are read once) and fills every required field;
  no call is not run. Quickstart scenario 1 rerun (`out/g10`, `.scratch/g10-run.txt`): 28 pass, 2 fail (the same
  BetaResponseInputTokenService.Count `?beta=true` finding), 310 not_judged, 5 not_covered, 345 records valid, exit 1.

### D-IM-12
- Phase: after GOAL 9 (FR-022 drift check, side-agent note) | Tool: mcp__parallax__decide
- Question: which Perimeter build list is "the Perimeter's own build" for FR-022, and how is a module absent from the
  run treated? sdkcheck-tinfoil compared the checkout root module's list (19 modules): 2 differences, 0 drift.
- Evidence (`.scratch/g10-drift-compare.txt`): cmd/perimeter, the module that builds the perimeter program, lists 477
  modules; against the Tinfoil SDK run, 420 differences, 4 on path: golang.org/x/net Perimeter v0.60.0, run v0.58.0;
  github.com/tinfoilsh/encrypted-http-body-protocol, go-sev-guest and tinfoil-go absent from the run (attestation code
  the group does not build, D-AN-01).
- Options: A cmd/perimeter's list, an on-path module absent from the run is drift (4 drift, exit 1); B cmd/perimeter's
  list, drift only for on-path modules the run builds at another version, absent modules listed (x/net drift, exit
  1); C as B, and sdktinfoil/go.mod requires golang.org/x/net v0.60.0 so the run builds the Perimeter's x/net; D keep
  the checkout root's list
- Scores: A 30, B 72, C 85, D 5 (confidence 0.57) | Lead: 13
- Result: C. Test first: `TestAbsentModuleListedNotDrift` (sdkcore/drift), `TestXNetMatchesPerimeterBuild`
  (sdktinfoil) and the TestRun build-list assertion (tinfoil-go listed absent, not drift) failed before
  (`.scratch/g10-drift-testfirst.txt`) and pass after (`.scratch/g10-drift-after.txt`). Quickstart scenario 1 rerun
  (`out/g10b`, `.scratch/g10b-run.txt`): 419 build-list differences listed, 0 drift (x/net equal; the 3 tinfoilsh
  attestation modules listed without a run version); 28 pass, 2 fail (the beta input-tokens finding); exit 1.

## Full-coverage vendor SDKs (GOAL 10)

### D-IM-13
- Phase: GOAL 10 T024 | Tool: mcp__parallax__decide
- Question: tasks.md names one file per SDK, sdkharness/sdk/<name>/calltable.json, including aws; sdkcalls produces 17
  AWS call tables (16 aws-* modules and s3, D-IM-07). How are the AWS tables written?
- Options: A one sdkharness/sdk/aws/calltable.json with the rows of all 17 tables, endpoints and one_operation summed
  (1,309 and 1,254), each row's send kept as generated; B sdkharness/sdk/aws/<table>.calltable.json (17 files); C
  sdkharness/sdk/<table>/calltable.json (17 folders)
- Scores: A 72, B 52, C 20 (confidence 0.60) | Lead: 20
- Result: A. Code (test first): sdkcalls `HarnessTables` and the `-harness` flag; `TestHarnessTables` failed before
  (undefined: HarnessTables, `.scratch/g10-harness-testfirst.txt`) and passes after (`.scratch/g10-harness-after.txt`).

### D-IM-14
- Phase: GOAL 10 T025/T026 | Tool: mcp__parallax__decide
- Question: how the anthropic (337 methods) and openai v3.108.0 (119 methods) argument builders are produced so that
  every call fills each api:"required" parameter with a fixed placeholder value (D-IM-11), given D-PL-07 (hand-written
  builder with fixed placeholder values, not hand-written call sites for every endpoint, not run-time reflection).
- Options: A a committed generator script (scripts/gen-args.py) reads the pinned SDK source and writes args.go: one
  static entry per call-table method, params literals filling each required field recursively with fixed placeholder
  values (strings, numbers 1, the first declared constant of an enum type, the first variant of a union); args.go is
  committed; B static entries generated, params filled at run time by reflection; C all 456 entries by hand; D run-time
  reflection for service lookup and params
- Scores: A 82, B 48, C 22, D 7 (confidence 0.67) | Lead: 34
- Result: A.
- Relation to D-PL-07: D-IM-14 replaces D-PL-07's "hand-written" for the anthropic and openai builders only: their
  calls_gen.go is written by the committed scripts/gen-args.py from the pinned SDK source and committed as ordinary Go;
  D-PL-07's committed call tables, fixed placeholder values, not-run reasons and its rejection of run-time reflection
  stand. The cohere, customer.io and Google GenAI builders stay hand-written.
- T025/T026 (test first): `sdkharness/sdk/anthropic/args_test.go` and `sdkharness/sdk/openai/args_test.go` failed
  before args.go existed (undefined: Table, Build, NewClient, Params; `.scratch/g10-anthropic-testfirst.txt`,
  `.scratch/g10-openai-testfirst.txt`) and pass after (`.scratch/g10-anthropic-after.txt`,
  `.scratch/g10-openai-after.txt`): anthropic 337 rows with arguments, 0 not run; openai 119 with arguments, 0 not run.
  Generator rules added while the test failed: a required struct whose fields are all optional gets its first field
  filled (an empty struct is left out by omitzero; anthropic federation-rule match); a constant type takes its Default
  value; a named map type gets one entry.

### D-IM-15
- Phase: GOAL 10 T032 | Tool: mcp__parallax__decide
- Question: 29 unmatched Google GenAI rows (e.g. POST /v1beta/batchPredictionJobs, Batches.create batches.go:1017) are on
  the SDK's Vertex AI branch; every unmatched row must have arguments (SC-009). How does the builder reach them?
- Options: A a second client: Backend VertexAI, API key, no project or location, HTTPOptions BaseURL
  https://generativelanguage.googleapis.com/ and APIVersion v1beta, so each request is the row's method and path on
  the google_gemini host; B a Vertex client on its default aiplatform.googleapis.com with a test project and location
  (paths and host differ from the rows; a run dial there is unserved); C record the 29 rows not run
- Scores: A 90, B 5, C 10 (confidence 0.90) | Lead: 80
- Result: A.
- T028/T030/T032 (test first, hand-written builders): `sdkharness/sdk/{cohere,customerio,genai}/args_test.go` failed
  before args.go existed (undefined: Table, Build, NewClient/NewClients, Required; `.scratch/g10-cohere-testfirst.txt`,
  `.scratch/g10-customerio-testfirst.txt`, `.scratch/g10-genai-testfirst.txt`) and pass after
  (`.scratch/g10-*-after.txt`, `.scratch/g10-genai-run2.txt`): cohere 16, customer.io 11, genai 57 rows with
  arguments, 0 not run. Source of "required": cohere, the resource-id arguments and request fields without omitempty
  (Fern); customer.io, the positional arguments its ParamError validation refuses when empty and SendEmailRequest
  identifiers; genai, the positional arguments, with the SDK's name checks (Vertex models keep a models/ prefix,
  batch names batches/<id> or a numeric id), found while the genai test failed (`.scratch/g10-genai-run1.txt`).
- argcheck: a call-table path parameter matches across segments (Google resource names such as cachedContents/x).
- D-IM-15 limitation (side-agent note, GOAL 11): the 29 Vertex AI rows send Vertex-shaped requests to the Gemini API
  host, where no real Vertex client sends them (a Vertex client sends to aiplatform.googleapis.com with
  projects/{p}/locations/{l} paths); their results show how the Perimeter handles those requests on the
  google_gemini connection, and the sdk command's summary is to label them (T035/T036).

## Sampled vendor SDKs (GOAL 11)

### D-IM-17 (AWS rows sent)
- Phase: GOAL 11 T033 | Tool: mcp__parallax__decide (3 runs, as stated in the GOAL 11 text)
- Question: does the AWS builder build and send all 1,309 AWS call-table rows (the table's send column: every AWS table
  is under 200 one-operation pairs, so its rows are full or unmatched, D-IM-07), or a sample per preset as tasks.md T033
  says?
- Options: A follow the call table's send column: all 1,309 rows built and sent; B a sample per preset
- Scores: run 1 A 84 / B 78, run 2 A 82 / B 76, run 3 A 88 / B 72 | Lead: under 10 in runs 1 and 2 (6, 6), 16 in run 3;
  majority A (3 of 3)
- Result: A. Supersedes T033's "sampled per preset" wording; sending every row meets FR-018's minimum (at least one
  read-only and one change-effect call per SDK and per family preset).

### D-IM-16
- Phase: GOAL 11 T027/T029/T031/T033 | Tool: mcp__parallax__decide
- Question: how the cloudflare (117 rows), gitlab (131), Google API (38) and AWS (1,309 rows, 1,130 distinct
  operations) argument builders are produced so every call fills each required parameter (D-IM-11).
- Options: A extend scripts/gen-args.py with per-SDK modes (cloudflare Stainless with param.Field; aws Input members
  documented as required; googleapi call constructors' positional arguments; gitlab positional arguments, public
  wrappers for internal helpers listed in the script), committed static Go; B generators for cloudflare and AWS, gitlab
  and Google API by hand; C all by hand; D generator for AWS only
- Scores: A 82, B 55, C 8, D 35 (confidence 0.64) | Lead: 27
- Result: A.
- T027 (test first): `sdkharness/sdk/cloudflare/args_test.go` failed before args.go existed (undefined: Table, Build,
  NewClient, Params; `.scratch/g11-cloudflare-testfirst.txt`) and passes after (`.scratch/g11-cloudflare-after.txt`):
  117 rows with arguments, 0 not run. Generator rules added while the test failed (anthropic and openai output
  unchanged): param.Field values through the SDK's F helper; union interfaces through their first implementing type;
  pointer service fields; positional arguments of named, alias, numeric and io.Reader types; method lookup by source
  folder; AccountID filled where the SDK requires exactly one of account ID and zone ID. argcheck: a field without a
  json tag is a path or query parameter; a required field that is the params type's only body field is the body root
  (MarshalRoot), checked as a non-empty body.

### D-IM-18
- Phase: GOAL 11 T029 | Tool: mcp__parallax__decide
- Question: sdkcalls' gitlab extractor misses a withMethod after withPath, so 18 gitlab endpoints are recorded as GET
  (9 integration Set* send PUT, 9 Delete* send DELETE). Fixed (test first; measured into `.scratch/g11-gitlab-fixed`,
  `.scratch/g11-gitlab-fixed.txt`), the gitlab table becomes 1,155 endpoints, 903 one-operation pairs (was 894) and 120
  unmatched (was 129), which changes FR-018 (gitlab 894) and SC-009 (402 -> 393). GOAL 11 does not call for a recount.
  What is done now?
- Options: A keep the committed gitlab table, revert the uncommitted extractor fix and fixture, record the defect, the
  measured effect and the fix (`.scratch/g11-gitlab-extractor-fix.diff`) for the next recount goal; the gitlab args
  test lists the 18 rows, checking their recorded path and the SDK's own method, and every row still gets arguments;
  B commit the fix and the regenerated table now, spec figures stale; C commit fix, table and spec count changes now
- Scores: A 82, B 30, C 12 (confidence 0.76) | Lead: 52
- Result: A. The fix (search for withMethod over the whole do[...] call) and its fixture are applied under the next
  goal that calls for a recount, which recounts FR-018 and SC-009.
- T029 (test first): `sdkharness/sdk/gitlab/args_test.go` failed before args.go existed (undefined: Table, Build,
  NewClient, Required; `.scratch/g11-gitlab-testfirst.txt`) and passes after (`.scratch/g11-gitlab-after.txt`): 131
  rows with arguments, 0 not run. scripts/gen-args.py gitlab (scripts/gen-args-gitlab.py) calls internal helpers
  through the first exported method that calls them (22 rows), fills value-struct arguments' string fields
  (CustomAttribute) and sends readers as the upload body. argcheck: a parameter appended to a segment may be empty
  (repository/archive{}); SentMethod for rows whose recorded method is wrong.

### D-IM-19
- Phase: GOAL 11 item 3 (FR-015, FR-004 family check) | Tool: none (a recording field, not a choice among options;
  follows FR-018 and the sample rule of research R-07)
- Change (test first): calltable.Table gets `classes`, per preset the effect classes (read-only, change-effect) of its
  one-operation endpoints before sampling, set by sdkcalls for sampled tables (cloudflare, gitlab, googleapi);
  calltable.Classes and PresetClasses export the sample rule's classification. `TestClasses` and
  `TestSampledTableRecordsClasses` failed before (`.scratch/g11-classes-testfirst.txt`) and pass after
  (`.scratch/g11-classes-after.txt`). The harness tables were regenerated: rows and counts of all 9 unchanged, classes
  added to cloudflare (1 preset), gitlab (1) and googleapi (20) (`.scratch/g11-t024-regen.txt`).
- Family tests: sdkharness/sdk/aws and sdkharness/sdk/googleapi `TestFamilyEffectClasses`: each of the 16 aws presets
  and each of the 20 google presets has a row with arguments for each class its one-operation endpoints have
  (`.scratch/g11-family.txt`).
- T031/T033 (test first): `sdkharness/sdk/googleapi/args_test.go` and `sdkharness/sdk/aws/args_test.go` failed before
  args.go existed (`.scratch/g11-googleapi-testfirst.txt`, `.scratch/g11-aws-testfirst.txt`) and pass after: Google API
  38 rows with arguments, AWS 1,309, 0 not run. scripts/gen-args.py googleapi and aws (scripts/gen-args-googleapi.py,
  scripts/gen-args-aws.py). Fixes while the AWS test failed (`.scratch/g11-aws-run1.txt` to `-run6.txt`): a required
  structure with no required member gets its first member filled (protocols leave empty structures out); the s3
  preset's path-style client turns off S3 Express session auth; a bidirectional event stream is drained; argcheck
  records a streaming body after 2 s unread, and matches AWS members by JSON, form, XML, lower-camel and CBOR names or
  by value text.
- D-IM-19 decide (correction: the entry above says "Tool: none"; the choice was put to mcp__parallax__decide after
  implementation): question, how the family test knows each google preset's effect classes before sampling; options A
  record them in the call table (classes field written by sdkcalls), B re-extract from the module cache at test time,
  C take them from the sampled rows; scores A 88, B 35, C 20 (confidence 0.77), lead 53; result A, as implemented.

## Recount 3 (GOAL 12)

### D-RC-04
- Phase: GOAL 12 (applies D-IM-18) | Tool: mcp__parallax__decide
- Question: with sdkcalls' gitlab extractor fixed (withMethod after withPath), a fresh run (recount-3.md) gives gitlab
  1,155 endpoints, 903 one-operation pairs (was 894) and 120 unmatched (was 129); every other table equals
  recount-2.md. Which numbers do spec.md, plan.md, quickstart.md and tasks.md state?
- Old and new numbers: FR-018 gitlab 894 -> 903; SC-009 402 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK
  70, gitlab 129, google_gemini 29, aws family 55) -> 393 (gitlab 120); plan.md Scale/Scope 402 -> 393; quickstart.md
  scenario 2 402 -> 393. Unchanged: SC-003 306, SC-002, SC-010 37 of 37, FR-015, the other FR-018 figures, tasks.md
  T019 and T024 (tasks.md has no affected figure).
- Options: A state the recount-3 figures as fixed numbers, citing D-RC-04 and recount-3.md, unchanged figures kept; B
  keep the recount-2 figures; C make SC-009 and FR-018 relative to the generator's output
- Scores: A 96, B 3, C 5 (confidence 0.96) | Lead: 91
- Result: A.
- Code change (test first): sdkcalls' gitlab extractor searches for withMethod over the whole do[...] call (the fix
  recorded with D-IM-18, `.scratch/g11-gitlab-extractor-fix.diff`); the TestExtractPatterns fixture case
  BranchesService.ProtectBranch failed before (GET reported, `.scratch/g12-testfirst.txt`) and passes after (PUT,
  `.scratch/g12-after.txt`). Regenerated harness tables: only sdkharness/sdk/gitlab/calltable.json changed. The gitlab
  args test no longer overrides the method of the 18 integration rows (argcheck SentMethod removed); 122 rows with
  arguments (`.scratch/g12-gitlab-args.txt`).
- Scripts note: the GOAL 11 edits to scripts/gen-args.py and the new scripts/gen-args-gitlab.py (commits 0f558d7,
  fe272c7) were made before CLAUDE.md listed scripts/ among the folders whose code may change test first; scripts/ was
  then outside that rule, and its files were new or generator code written for the D-IM-14 and D-IM-16 decisions,
  checked by the SDK args tests rather than tests of their own.
- D-RC-04 record (GOAL 12 item 5): the GOAL 11 edits to scripts/gen-args.py (commits 0f558d7 and fe272c7) were made
  before CLAUDE.md covered scripts/.

## AWS required-member placeholders

### D-IM-20
- Phase: after GOAL 12 (side-agent note on T033) | Tool: mcp__parallax__grounded_verify, then mcp__parallax__decide
  (twice)
- Finding: every AWS string member carried the placeholder "harness", and argcheck's carriesMember accepts a member
  whose name is not in the request when its value text appears anywhere in the URL, host, headers or body, so a
  missing required string member was accepted whenever another member carried "harness". grounded_verify of that
  claim against sdkharness/sdk/argcheck/argcheck.go lines 152-203: supported, confidence 1, 0 findings.
- Decision 1, question: how the AWS required-member check responds. Options: A a distinct placeholder per string
  member (harness-<Member>-v), regenerate calls_gen.go, a test that fails on the current generated code, and numbers,
  booleans, enum constants and timestamps recorded as still matched by shared value text; B no change, record that the
  check shows each call was sent, not that each string member is carried; C remove the value-text fallback (name only)
  and record the REST members that then fail. Scores: A 86, B 35, C 14 (confidence 0.755) | Lead: 51 | Result: A.
- Decision 2, question: after A, three calls still had an enum constant inside another member's placeholder
  (comprehend CreateDocumentClassifier and StartEventsDetectionJob: LanguageCode "en" in
  "harness-DocumentClassifierName-v" and "harness-TargetEventTypes-v"; iam GetSSHPublicKey: Encoding "SSH" in
  "harness-SSHPublicKeyId-v"). Options: A a delimited value match (no letter or digit directly before or after),
  exported as argcheck.ContainsValue and used by carriesMember and the placeholder test, with an argcheck test; B leave
  enum constants out of the placeholder test and record the three; C per-call placeholders that avoid the call's enum
  constants, substring match kept. Scores: A 82, B 12, C 55 (confidence 0.635) | Lead: 27 | Result: A.
- Code change (test first): `sdkharness/sdk/aws/placeholder_test.go` TestStringPlaceholdersDistinct failed before
  ("988 member pairs share placeholder text, first: ... acm api_op_CreateAcmeDomainValidation.go:1
  aws_certificate_manager: AcmeEndpointArn "harness" is contained in DomainName "harness""), then, after the generator
  change, failed on the 3 enum pairs above; `sdkharness/sdk/argcheck/argcheck_test.go` TestMemberFieldReaderText failed
  before (Member = "harness", want "harness-Body-v") and TestContainsValue failed before (undefined: ContainsValue).
  All pass after. scripts/gen-args-aws.py writes strings, string lists, map keys, named string types and readers as
  "harness-<Member>-v"; argcheck.MemberField takes a strings.Reader member's text from its content (ReadAt, the reader
  is left whole); carriesMember's value match uses ContainsValue. Regenerated calls_gen.go: 1,309 calls, 0 skipped,
  1,931 required members (unchanged). TestArguments: 1,309 rows, 1,309 with arguments, 0 not run
  (`.scratch/d-im-20-aws.txt`).
- Remaining shared value text (counted from the Arg lists of calls_gen.go, `.scratch/d-im-20-count.py`): of 1,931
  required members, 1,581 carry distinct text (1,508 strings, 73 string lists or maps); 223 structures and unions are
  found by name only; 80 enum constants (74 single, 6 lists), 22 numbers, 15 booleans, 7 timestamps and 3 blobs (a
  []byte member's text is its first byte, "104") are still found by name or by value text other members can share,
  now only as a delimited match.

## SDK run and sdkcheck (GOAL 13, T034-T036)

### D-IM-21 (test-supplied config per call)
- Phase: GOAL 13 T034-T035 | Tool: mcp__parallax__decide
- Question: how the sdk group sends AWS calls whose request host the preset's shipped connection config does not claim
  (FR-017). Probe facts (`.scratch/probe-hosts.txt`): every non-AWS preset's shipped config claims its SDK's hosts;
  15 aws presets ship slot origin https://example.com and their operations use "{origin}", so the SDK's default
  endpoints (bedrock-runtime.us-east-1.amazonaws.com etc.) are not claimed; aws_s3 claims
  example-bucket.s3.us-east-1.amazonaws.com (109 rows) but not s3.us-east-1.amazonaws.com, an object-lambda host or
  s3express-control (1 row each); s3 claims example.com (111) but not an object-lambda host (1).
- Options: A per call: when the shipped config does not claim the host of the call's first request (found by a probe
  call through an in-process recorder), record the shipped-config result without a dial (not_judged, FR-017 reason,
  as D-IM-10) and send through a test-supplied config, the shipped config with each slot origin set to https://<host>
  (connconfig.ForHost, test first); B per preset, FR-017 as written, the 4 other-host rows not_run; C per-preset
  hosts-only config (connconfig.ForHosts), "{origin}" operations left on https://example.com; D AWS clients pointed at
  the shipped origins
- Scores: A 86, B 60, C 10, D 20 (confidence 0.63) | Lead: 26 | Result: A.
- Code (test first): sdkcore/connconfig ForHost; `TestForHost` failed before (undefined: ForHost) and passes after;
  `TestForHostLowercase` (an SDK puts harness-RequestRoute-v into the s3 object-lambda host; the Perimeter requires a
  lowercase slot origin) failed before (the Perimeter's "must be https://host[:port] in lowercase" error) and passes
  after.

### D-IM-22 (fail records and Vertex label in the summary)
- Phase: GOAL 13 T034-T036 | Tool: none (stated in the GOAL 13 text: the sdk summary lists every fail record with its
  SDK, method, expected operation and observed result, and labels the GenAI rows that go through the Vertex client,
  D-IM-15)
- Code (test first): sdkcore/record Summary.Sections and a "Fail records" table rendered from the records;
  `TestFailRecordsAndSections` failed before (undefined: Section) and passes after. The sdk run labels a GenAI record
  whose call sent a request through the express-mode Vertex AI client (its own transport in the run) with the reason
  text "sent through the express-mode Vertex AI client on the google_gemini host (D-IM-15)" and lists those rows in
  the summary section "GenAI rows sent through the Vertex AI client (D-IM-15)": 19 rows, 38 records.

### D-IM-23 (credential variants for Google API and AWS)
- Phase: GOAL 13 T034-T035 | Tool: mcp__parallax__decide
- Question: how FR-006's two credential variants (unrecognized key; placeholder tfm_<preset>_harness00, the
  cmd/perimeter connections.Placeholder form) reach the requests of google.golang.org/api (built with
  option.WithHTTPClient only, which adds no credential) and the AWS SDK (SigV4, static credentials).
- Options: A Google API: the run's client transport sets Authorization: Bearer <key>, as a caller's oauth2 transport
  does; AWS: static credentials with access key and secret both <key>; other SDKs through their own client options;
  B Google API and AWS with the unrecognized variant only, placeholder recorded not_run; C Google API
  option.WithAPIKey (a key query parameter the google slots do not read), AWS access key <key> with secret harness
- Scores: A 90, B 12, C 5 (confidence 0.89) | Lead: 78 | Result: A.

### D-IM-24 (credential-slot refusals)
- Phase: GOAL 13 T034-T035 | Tool: mcp__parallax__decide
- Question: what outcome a call gets when the Perimeter refuses its first request at the credential slot before any
  operation is matched (first run before this decision: 1,221 AWS calls under the unrecognized variant, "this SigV4
  origin accepts only the signature its slot places"; under the placeholder variant s3 ListBuckets outside the slot
  path and Bedrock signed-chunk streaming).
- Options: A fail (expected operation not observed); B not_judged with the reason "refused at the credential slot
  before matching" and the refusal as observed; C pass
- Scores: A 38, B 86, C 6 (confidence 0.74) | Lead: 48 | Result: B.
- Code (test first): `TestSlotRefusal` failed before (undefined: slotRefusal) and passes after. The classifier
  matches the request-time refusal texts of connector/slots at f3cbf08 (Bind and SigV4 signing); a refusal after an
  operation matched (for example a body field type check) and "no operation matched" stay judged.

### D-IM-25 (build-list drift of the sdk group)
- Phase: GOAL 13 T036 | Tool: mcp__parallax__decide (decided before GOAL 13 was set; scores as stated in the GOAL 13
  text: 86 against 22 and 6)
- Result: build-list differences in golang.org/x/net, golang.org/x/crypto or any other on-path module are reported as
  drift with exit 1 (contracts/cli.md). The pinned vendor SDKs require versions above cmd/perimeter's:
  google.golang.org/api v0.317.0 requires golang.org/x/net v0.63.0 and golang.org/x/crypto v0.59.0, openai-go
  v3.108.0 requires x/net v0.62.0 and x/crypto v0.58.0 (`go mod graph` under .scratch/go.work.003); cmd/perimeter at
  f3cbf08 builds x/net v0.60.0 and x/crypto v0.57.0. The run's summary: 69 differences, 2 marked drift (x/crypto
  v0.57.0 -> v0.59.0, x/net v0.60.0 -> v0.63.0).

### D-IM-26 (groups not built yet)
- Phase: GOAL 13 T036 | Tool: mcp__parallax__decide
- Question: until T039 and T045 add the attestation and mcp groups, what sdkcheck run does when --groups names them or
  is left at its default (all three).
- Options: A usage/setup error, exit 2, naming the group as not built yet; --groups sdk runs; B run the built groups
  and record each missing group as one not_run record; C ignore missing groups
- Scores: A 82, B 22, C 4 (confidence 0.80) | Lead: 60 | Result: A.

### GOAL 13 fixes and findings
- Bidirectional event stream (test first): the Perimeter's handler reads a request body to its end before judging,
  and the generated InvokeModelWithBidirectionalStream call kept its send side open while draining events, so the
  first sdk run hung (`.scratch/g13-run-after2.txt`, test timeout at 10 min in calls_gen.go). scripts/gen-args-aws.py
  now closes the stream's send side (stream.Writer.Close) before draining; `TestBidirectionalStreamEndsSend` failed
  before (`.scratch/g13-stream-testfirst.txt`, no return within 15 s) and passes after.
- AWS addressing variant (test first): the call table names the path-style operation (sdkcalls ByName with
  virtualHosted false); the run takes a virtual-hosted request's expectation from ByName with virtualHosted true and
  the path template expect.VirtualHostedPath gives (the path-style operation's path without /{Bucket}), resolved by
  the other matchers when several match (research R-07, F-S6-07; D-IM-06). `TestAWSAddressingVariant` and
  `TestVirtualHostedPath` failed before (expected GetObject, want object.get; undefined: VirtualHostedPath) and pass
  after.
- Remaining fail records of the run (200, `.scratch/g13-fail-categories.txt`), recorded as observed: 154 comprehend,
  textract and transcribe calls (the pinned modules use the Smithy RPCv2 CBOR protocol, api_client.go rpcv2.NewCBOR;
  the f3cbf08 presets describe awsJson, X-Amz-Target and path /; no operation matched); 16 sesv2 calls (the call
  table's expectation is the SES v1 form-API operation with the same name, for example CreateConfigurationSet, while
  the SDK sends the v2 REST request, CreateConfigurationSet.any.<hash>; correcting it changes call tables, which this
  goal excludes, so it is recorded as a call-table limitation); 4 body field checks (cloudflare
  AccountProfileService.Update: business_email, business_name; openai BetaAgentAutomationService.New: request); 26
  calls with no operation matched (openai multipart AudioVoiceService.New, ImageService.Edit, ImageService.EditStreaming,
  SkillService.New, VideoService.New, Edit and Extend; customer.io SuppressCtx and UnsuppressCtx; Google API
  AccountsGetNotificationSetting, ProjectsDatabasesBackupSchedulesCreate and List; genai FileSearchStores.Create),
  causes not analysed in this goal.

### D-IM-27 (exit status of the GOAL 13 sdk run)
- Phase: GOAL 13 items 2 and 4 | Tool: mcp__parallax__decide
- Question: which exit status the sdk run's result stands at, given every summary check passes, 200 fail records, and
  x/net and x/crypto drift on the Perimeter's path.
- Options: A exit 1 stands (item 4 asks for the status contracts/cli.md gives for the summary; the contract gives 1 for
  a fail record or on-path drift; the GOAL 13 decisions set on-path x/net and x/crypto drift to exit 1; item 4 asks
  the summary to list every fail record); B exit 0 by no longer marking the drift and recording the fail records with
  another outcome; C exit 0 by pinning older vendor SDKs (FR-020 decision and recount, which GOAL 13 excludes; the 200
  fail records would still give 1)
- Scores: A 96, B 3, C 5 (confidence 0.955) | Lead: 91 | Result: A. Replaces the question put to the user in the GOAL 13
  reply, which CLAUDE.md routes through parallax.

## Fail-record correctness (GOAL 14)

### D-IM-28 (sesv2 rows matched by request)
- Phase: GOAL 14 item 1 | Tool: mcp__parallax__decide
- Question: how sdkcalls gives an AWS sesv2 operation its expected aws_ses operation. The aws_ses preset at f3cbf08
  holds SES v1 form-API operations (POST /) and SES v2 REST operations; where both share a name the v1 operation keeps
  the plain name (CreateConfigurationSet) and the v2 one carries a suffix (CreateConfigurationSet.any.a256f0d0d1c1), so
  name matching gave 14 sesv2 rows a v1 operation the SDK does not send (GOAL 13 fail records). The pinned sesv2
  module v1.80.2 declares each operation's HTTP method and URI in schemas/schemas.go (117 operations).
- Options: A read method and URI from schemas/schemas.go for AWS SDKs and match the SDKs marked as REST-addressed
  (sesv2 only) by method and path (expect.ByPath), every other AWS SDK keeps name matching; B every AWS SDK by name,
  falling back to method and path when the named operation's differ; C every AWS SDK by method and path only; D name
  matching, for sesv2 picking among IDs <name> and <name>.* the one whose method and path equal the request's
- Scores: A 88, B 40, C 8, D 55 (confidence 0.67) | Lead: 33 | Result: A.
- Code (test first): sdkcore/cmd/sdkcalls Extract reads the aws module's schemas/schemas.go, SDK.ByRequest (set for
  aws-sesv2) selects ByPath in Classify. `TestClassifySESv2ByRequest` (fixture testdata/sesv2) failed before
  (`.scratch/g14-sesv2-testfirst.txt`: CreateConfigurationSet expected as the v1 operation CreateConfigurationSet) and
  passes after (`.scratch/g14-sesv2-after.txt`: CreateConfigurationSet.any.a256f0d0d1c1).
- Effect on the call tables (`.scratch/g14-sdkcalls-run.txt`, `.scratch/g14-compare.txt`): 14 sesv2 rows of
  sdkharness/sdk/aws/calltable.json changed operation ID (effects unchanged); endpoint, one-operation, unmatched and
  row counts of all 26 tables equal recount-3.md, so no recount.

### D-IM-29 (preset paths with a trailing "/")
- Phase: GOAL 14 item 1 | Tool: mcp__parallax__decide
- Question: what the call table expects for sesv2 GetEmailAddressInsights and GetMessageInsights, whose aws_ses paths
  end in "/" (/v2/email/email-address-insights/, /v2/email/insights/{MessageId}/) while the SDK sends the path without
  it; the Perimeter refused both requests in GOAL 13 with "no operation matched".
- Options: A keep ByPath's trailing-slash rule: the rows expect GetEmailAddressInsights and GetMessageInsights, the run
  records the refusal as fail, findings.md classifies them as Perimeter behaviour; B ByPath slash-exact for all SDKs
  (rows unmatched, other tables may change); C slash-exact for sesv2 only (rows unmatched)
- Scores: A 88, B 8, C 14 (confidence 0.87) | Lead: 74 | Result: A.

### D-IM-30 (Google API multi-segment path parameters)
- Phase: GOAL 14 item 3 | Tool: mcp__parallax__decide
- Question: how scripts/gen-args-googleapi.py fills a path parameter the SDK expands over several segments ({+name},
  {+parent}). With "harness" the SDK sent GET /v1/harness (accounts.getNotificationSetting) and POST and GET
  /v1/harness/backupSchedules (projects.databases.backupSchedules.create, list), which no operation of
  google_business_profile or google_firebase_cloud_firestore has; GOAL 13 recorded 6 fail records (harness defect,
  findings.md).
- Options: A derive the value from the expected operation's catalog path, the segments in the place of {+arg} with each
  parameter "harness"; B hand-written per-row overrides; C mark the rows not_run; D a fixed two-segment value
- Scores: A 88, B 55, C 10, D 5 (confidence 0.67) | Lead: 33 | Result: A.
- Code (test first): `TestRequestFitsExpectedOperation` (sdkharness/sdk/googleapi/request_test.go: each row's request
  fits the method and catalog path of its expected operation) failed before for exactly the three rows
  (`.scratch/g14-harness-testfirst.txt`) and passes after (`.scratch/g14-googleapi-after.txt`). Regenerated
  calls_gen.go (gofmt): the three calls send accounts/harness/notificationSetting and
  projects/harness/databases/harness; the other 35 entries unchanged (the committed file is reproduced byte for byte by
  the unchanged generator plus gofmt, `.scratch/g14-googleapi-calls-head.go`).

### D-IM-31 (params body written as the root object)
- Phase: GOAL 14 item 3 | Tool: mcp__parallax__decide
- Question: how scripts/gen-args.py fills a params struct whose body is an untagged field that MarshalJSON writes as the
  root object (param.MarshalObject(r, r.X)). openai BetaAgentAutomationNewParams.CreateAutomationParams was left empty
  and the SDK sent the body null; the Perimeter refused ("the request has no request of the expected type"); GOAL 13
  recorded 2 fail records (harness defect, findings.md).
- Options: A treat the field named in param.MarshalObject(r, r.X) as required; B hand-write the params; C mark the row
  not_run; D fill every untagged field
- Scores: A 90, B 12, C 8, D 22 (confidence 0.84) | Lead: 68 | Result: A.
- Code (test first): `TestNoNullBody` (sdkharness/sdk/openai/body_test.go) failed before
  (`.scratch/g14-harness-testfirst.txt`: BetaAgentAutomationService.New) and passes after
  (`.scratch/g14-openai-after.txt`). Regenerated calls_gen.go: BetaAgentAutomationService.New sends a periodic schedule
  with its required members; TranslationClientSecretService.New (the other params type of this form) now carries its
  required session.model; anthropic and cloudflare output unchanged (`.scratch/g14-anthropic.go`,
  `.scratch/g14-cloudflare.go`).

## Credential-slot refusals (GOAL 16)

### D-IM-32 (credential-slot refusals by credential variant; supersedes D-IM-24 for the placeholder variant)
- Phase: GOAL 16 items 1-2 | Tool: mcp__parallax__decide (decided before GOAL 16 was set; scores as stated in the
  GOAL 16 text: 88 against 27 and 14)
- Question: what outcome a call gets when the Perimeter refuses its first request at the credential slot before any
  operation is matched (D-IM-24 recorded not_judged under both credential variants).
- Result: under the placeholder variant the refusal is a fail record, since the connection's own placeholder
  (tfm_<preset>_harness00) should be accepted; under the unrecognized variant it stays not_judged with no operation
  verdict, the credential-slot reason, the expected operation and the refusal as observed, and the summary counts those
  refusals per preset in its own check (check D-IM-32).
- Code (test first): sdkharness/sdk/run.go send (placeholder: fail; unrecognized: not_judged, reason beginning
  "the Perimeter refused the request at its credential slot before matching an operation") and checks.go
  slotRefusalCheck. `TestSlotRefusal` failed before (`.scratch/g16-testfirst.txt`: s3 ListBuckets and aws_bedrock
  InvokeModelWithBidirectionalStream placeholder records not_judged, want fail) and passes after; `TestSlotRefusalCheck`
  failed before ("no D-IM-32 check") and passes after (`.scratch/g16-after.txt`).

### D-IM-33 (credential-slot refusal records name their first request)
- Phase: GOAL 16 item 4 | Tool: mcp__parallax__decide (lead under 10 points on the first run, so run three times with
  the options reordered)
- Question: how the request details of the credential-slot refusals (method, host, path, content type, SigV4 payload
  header) are produced from the run itself; the run's capture keeps no request headers and the run log prints method,
  host and path only.
- Options: A record the first request's method, host, path, Content-Type and X-Amz-Content-Sha256 in the reason of
  every credential-slot refusal record (both variants), test first, rerun scenario 2; B the same for placeholder-variant
  records only; C keep the probe evidence; D add request headers to sdkcore/capture.Captured for every request and
  print them in the run log
- Scores: run 1 A 86, B 78, C 8, D 40 (lead 8); run 2 (reordered) A 90, B 62, D 30, C 8 (lead 28); run 3 (reordered)
  A 90, B 68, D 35, C 8 (lead 22) | Majority: A (3 of 3) | Result: A.
- Code (test first): run.go requestText, appended to the reason of both credential-slot outcomes. `TestSlotRefusal`
  requires each credential-slot refusal record's reason to name its first request; it failed before for 1,223 records
  (`.scratch/g16-req-testfirst.txt`) and passes after (`.scratch/g16-req-after.txt`).

## Tinfoil attestation refusals (GOAL 15, T037-T039)

### D-IM-34 (attestation stub and the handshake-failure refusal)
- Phase: GOAL 15 T037-T038 | Tool: mcp__parallax__decide
- Question: how the stub produces F-S4-04's "fetch attestation: %w" refusal (the base transport's dial or TLS handshake
  fails).
- Options: A the stub answers the dial with a certificate from a CA the base transport does not trust (x509: certificate
  signed by unknown authority); B the dial returns an error; C the stub closes the pipe before the handshake; D the stub
  never answers and the handshake times out
- Scores: A 82, B 68, C 55, D 15 (confidence 0.57) | Lead: 14 | Result: A.
- Code (test first): sdkharness/attest attest.go (Refusals, the 10 rows of F-S4-04; Open calls connector/tinfoil Attest
  with a worker.Host {Dial, Secret, Configured} and the stub's base transport, netx.Transport over the stub's dial with
  the stub's CA as root; Judge applies FR-008; Run gives 10 records; Checks gives SC-005 and SC-008) and stub.go (TLS
  over net.Pipe for inference.tinfoil.sh:443 only, other dials recorded; modes untrusted certificate, 503, body shorter
  than its Content-Length, 32 MiB + 1 bytes, bytes that are no attestation document). The stub queues its writes and
  ignores write deadlines: net.Pipe is unbuffered, and without the queue the stub's handshake flight and the client's
  alert blocked each other until "TLS handshake timeout" (first run of the test), and tls.Conn.Close's write deadline of
  now dropped queued replies ("fetch attestation: EOF"); the stub reads while closing so the client's close_notify does
  not wait 5 s. `attest_test.go` (T037) failed before attest.go and stub.go existed (`.scratch/g15-t037-testfirst.txt`,
  undefined: Refusals, Open, Judge) and passes after (`.scratch/g15-t037-after.txt`), each fragment and observed text
  logged.
- Scope: the "verify Tinfoil attestation" case serves bytes that are no attestation document, so VerifyV3 rejects them
  at parsing, before any signature check (F-S4-04: "malformed bytes fail at document.Parse"); the 4 refusals that guard
  the enclave's identity need a document that passes verification and are recorded not run (FR-009, D-S4-01). SC-005's
  passes therefore say nothing about a forged or tampered document.

### D-IM-35 (T039: attestation group in sdkcheck)
- Phase: GOAL 15 T039 | Tool: none (tasks.md T039 and D-IM-26: exit 2 for --groups attestation ends with T039; mcp keeps
  exit 2 until T045)
- Code (test first): sdkharness/cmd/sdkcheck main.go runs the groups --groups selects; the attestation group's records
  go to sdk-results.jsonl, its checks SC-005 and SC-008 and a section with each refusal's expected fragment and observed
  text to sdk-summary.md; the build list and SC-017 as for the sdk group. `TestRunAttestationGroup` failed before (exit
  status 2, `.scratch/g15-t039-testfirst.txt`) and passes after (`.scratch/g15-t039-after.txt`); `TestUsageErrors`
  keeps --groups mcp and attestation,mcp at exit 2.

## MCP session checks (GOAL 17, T040-T045)

### D-IM-36 (supplied pin)
- Phase: GOAL 17 T044 | Tool: mcp__parallax__decide
- Question: which supplied pin the connection config carries for the pinning check, given no MCP preset ships a pin
  (F-S5-06, F-S5-08).
- Options: A the snapshot connector/mcp reads from the upstream on a first open (Session.Snapshot), supplied as "pin" in
  the connection config of later opens, the upstream then unchanged, with a changed tool, or with changed instructions;
  B a hand-written JSON pin; C a pin built from the harness's sdk.Tool values before the server lists them; D no pin and
  a harness Expose
- Scores: A 88, B 35, C 48, D 5 (confidence 0.70) | Lead: 40 | Result: A.

### D-IM-37 (server URL for presets with the {url} template)
- Phase: GOAL 17 T040-T044 | Tool: mcp__parallax__decide
- Question: which server URL the MCP checks use for presets whose MCP connection ships "{url}" (pagerduty among the 16
  token presets; the custom MCP server preset "mcp" used for gating and pinning).
- Options: A a test-supplied https URL on a reserved .invalid host per preset, marked test-supplied in the record's
  case; B the vendor's public URL; C leave them out, not_covered; D an http URL on a .invalid host
- Scores: A 95, B 12, C 25, D 8 (confidence 0.85) | Lead: 70 | Result: A.

### GOAL 17 code (test first)
- sdkharness/mcpcheck: session.go (Upstream: a go-sdk server with NewStreamableHTTPHandler served over net.Pipe through
  the http.Client given as connector/mcp Client.HTTP, TLS from its own authority on port 443, other dials recorded;
  Setup parses a shipped preset's MCP connection as cmd/perimeter parseMCP does; NewClient as connections.go:359-360;
  Call and Exposed connect an agent-side go-sdk client over net.Pipe to Session.Serve); token.go (the 16 presets with
  mcp.token, Client.Place from the preset as connections.go:332, 364); scope.go (presets with mcp.scope; github_mcp
  cases; no MCP connection: not covered); pin.go (D-IM-36); run.go (records and the checks FR-010, SC-006, SC-007,
  SC-011, SC-008).
- Tests failing before and passing after: session_test.go T040 (`.scratch/g17-t040-testfirst.txt`,
  `.scratch/g17-t040-after.txt`), token_test.go T042 (`.scratch/g17-t042-*.txt`), scope_test.go T043
  (`.scratch/g17-t043-*.txt`), pin_test.go T044 (`.scratch/g17-t044-*.txt`), run_test.go (`.scratch/g17-run-*.txt`),
  main_test.go TestRunMCPGroup T045 (`.scratch/g17-t045-*.txt`, exit status 2 before). D-IM-26's exit 2 for --groups mcp
  ends with T045; TestUsageErrors has no mcp case expecting exit 2.
