# Feature Specification: SDK Coverage for the Perimeter Fail-Closed Harness

**Feature Branch**: `003-sdk-coverage`

**Created**: 2026-11-29

**Status**: Draft

**Input**: User description: "D:\Projects\tinfoil\sdk-coverage-spec-input.md" (SDK coverage for the Perimeter
fail-closed harness, spec 003; facts cited by finding ID from D:\Projects\tinfoil\sdk-coverage-research.md, decisions
in `decisions.md` of this folder)

## Summary in plain terms

Spec 002's harness builds the requests it sends from the Perimeter's own presets, so it cannot show a preset that
disagrees with what real client libraries send (F-S6-03, F-S6-06). This feature sends requests produced by the
vendors' own client libraries (SDKs) through the Perimeter's request capture and matching, with no network access,
and compares the operation each request is judged as with the operation the preset declares for that SDK call. It
also produces the Tinfoil attestation refusals that can be reached without a real enclave, and checks the Perimeter's
MCP session gating, token placement, scope selection and pinning.

**Terms used below**
- *SDK*: a vendor-published client library for a service the Perimeter has a preset for.
- *v1 SDK set*: the SDKs this feature covers: the Tinfoil SDK, anthropic, openai, cloudflare, cohere, gitlab,
  customer.io, the Google API client, the Google GenAI client and the AWS SDK (F-S1-06, D-SP-02).
- *SDK call*: one method of an SDK that sends one request.
- *Endpoint*: the method and path an SDK call sends, or for AWS the operation name (F-S6-07, F-S6-09).
- *Judged*: the result compares an expected operation with the observed one and is pass or fail.
- *Not judged*: the result records what was observed and the reason no expected operation exists.
- *Attestation refusal*: a reason the Perimeter refuses to open a Tinfoil connection (F-S4-04).
- *Pin*: a recorded copy of an MCP tool's definition and the server's instructions; the Perimeter exposes a tool only
  when it matches the pin (F-S5-06).

## Clarifications

### Session 2026-11-29

The spec input's 5 open clarification items, each answered by parallax decide before the spec was written:

- Q: (spec input item 1) Should google_gemini be covered through google.golang.org/genai, and google_ads through
  another Go client, both outside the v1 set? → A: google_gemini through google.golang.org/genai v1.79.1, whose
  custom-client and base-URL options were confirmed; google_ads reported not covered (D-SP-02; FR-014, FR-015).
- Q: (spec input item 2) tinfoil_websearch declares an MCP scope but its catalog has no MCP connection; is it in scope
  for scope selection? → A: No; it is reported not covered with that reason, and scope selection is checked for
  github_mcp (D-SP-03; FR-012).
- Q: (spec input item 3) Should the harness check whether the tinfoil preset accepts requests whose bodies the
  Tinfoil SDK encrypts, or only plain requests? → A: Plain requests only; EHBP-encrypted requests are out of scope
  (D-SP-04; FR-002).
- Q: (spec input item 4) How is a failed Tinfoil connection open judged, given it returns an error and no connection
  instance? → A: Pass when the error text contains the refusal's expected text and no connection instance is returned
  (D-SP-05; FR-008).
- Q: (spec input item 5) Does an SDK's reaction to the gate's 403 count toward the result? → A: Only the first request
  of each SDK call is judged; the number of further requests is recorded (D-SP-06; FR-016).

Clarify session answers:

- Q: Are SC-010 and FR-015 stated as exact preset counts or relative to the generated call tables? → A: Relative to
  the generated call tables; 37, 21 and 16 are research estimates (D-CL-05).
- Q: How large is the known-call set the call-table generator must reproduce? → A: At least 3 known calls per SDK
  (30 or more), covering a plain path, a path parameter and a change-effect method, plus a genai whole-resource-name
  parameter and an s3 virtual-hosted call (D-CL-06).

- Q: When the connection config a preset ships with serves none of the hosts an SDK sends to, how do that SDK's
  requests reach the Perimeter's matching? → A: Through a test-supplied connection config for the same preset that
  serves the SDK's host; each result records that the config was test-supplied, and the shipped-config result is kept
  as observed (D-CL-01).
- Q: Is a call sent for every SDK endpoint that matches exactly one preset operation, or a sample per SDK? → A: Every
  such endpoint for SDKs with fewer than 200 of them; a sample for larger SDKs (D-CL-02).
- Q: Where are the SDK, attestation and MCP results recorded? → A: In a separate results file and summary with their
  own record schema, next to spec 002's in the run's output folder (D-CL-03).
- Q: Which SDK versions are used? → A: The versions the research counted; a version change is a recorded decision
  that recomputes the counts (D-CL-04).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Real SDK traffic through the presets (Priority: P1)

A harness user runs the SDK group. For each SDK in the v1 set, calls are made; each request reaches the Perimeter's
matching for the SDK's preset, and each result shows the expected and the observed operation. The Tinfoil SDK is
covered first (D-S0-01).

**Why this priority**: it is the only check that can show a preset disagreeing with what real clients send
(D-S0-01: benefit 80 for vendor SDKs, 62 for the Tinfoil SDK, same method).

**Independent Test**: run the SDK group alone and read its results: every SDK in the v1 set has results, every
one-operation endpoint of the SDKs sent in full (FR-018) has a judged result, and the sampled SDKs meet FR-018's
sample rule.

**Acceptance Scenarios**:

1. **Given** a Tinfoil SDK call that has a preset operation (research estimate 8 of the 13 operations, F-S3-03; FR-002), **When** it is sent,
   **Then** the recorded facts name that operation and its declared effects, and no real enclave is used (F-S3-05,
   F-S3-07).
2. **Given** a vendor SDK call whose endpoint matches exactly one preset operation, **When** it is sent, **Then** the
   result records that operation's ID and effects as expected and the operation the Perimeter matched as observed
   (F-S6-02, F-S6-03).
3. **Given** an SDK call that has no preset operation, **When** it is sent, **Then** the observed verdict is
   recorded (F-S3-03, F-S6-06).
4. **Given** an SDK that sends further requests after the gate's refusal, **When** the call ends, **Then** only the
   first request is judged and the number of further requests is recorded (D-SP-06).
5. **Given** any SDK call, **When** it is sent, **Then** nothing is sent outside the process (F-S2-01).

---

### User Story 2 - Tinfoil attestation refusals (Priority: P2)

A harness user runs the attestation group. Each attestation refusal a stub can cause is produced and checked against
its expected text; the refusals that need a genuinely verified document are recorded as not run with that reason.

**Why this priority**: D-S0-01 ranks the Tinfoil verification negative paths second (benefit 66).

**Independent Test**: run the attestation group alone: 10 results, 6 judged and 4 not run with the reason.

**Acceptance Scenarios**:

1. **Given** each of the 6 refusals reachable with a stub (F-S4-04), **When** the connection open is attempted,
   **Then** the open returns an error whose text matches the refusal's expected text and no connection instance,
   with no network access (F-S4-02, F-S4-05, D-SP-05).
2. **Given** each of the 4 refusals that need a document passing verification (F-S4-03, F-S4-04), **Then** the
   result records it as not run with that reason.

---

### User Story 3 - MCP session checks (Priority: P3)

A harness user runs the MCP group. Tool calls pass through the Perimeter's MCP session gating, and token placement,
scope selection and pinning are checked for the presets that use them.

**Why this priority**: D-S0-01 ranks the MCP checks last (benefit 55).

**Independent Test**: run the MCP group alone: gating, 16 token-placement presets, github_mcp scope selection and 4
pinning cases have results.

**Acceptance Scenarios**:

1. **Given** a tool call through the MCP session, **Then** the recorded facts carry the read or use action and the
   effects the tool's hints imply, and a refused call returns a blocked result (F-S5-04, F-S5-05).
2. **Given** a preset with token placement (16 presets, F-S5-08), **Then** the token is placed as the preset declares
   (F-S5-02).
3. **Given** a supplied pin, **Then** a tool whose definition or instructions differ from the pin is not exposed, and
   with no pin no tool is exposed (F-S5-06).

---

### Edge Cases

- An SDK endpoint matches several preset operations: the expected operation comes from those operations' other
  matchers, or the result is not judged with the reason (F-S6-03).
- The connection config a preset ships with serves none of the hosts an SDK sends to: spec 002 records this for
  tinfoil (inference.tinfoil.sh), aws_s3 (s3-external-1.amazonaws.com) and ollama (`RESULTS.md` at the workspace
  root, not_run by reason). The SDK's requests are sent through a test-supplied connection config for the same preset
  that serves the SDK's host (FR-017, D-CL-01).
- A Tinfoil SDK client cannot be built without a verified attestation; its requests are produced through the client
  library it embeds (F-S3-05, F-S3-07).
- tinfoil_websearch declares an MCP scope but has no MCP connection (F-S5-08): reported not covered (D-SP-03).
- google_ads has no package in the v1 Google SDKs (F-S6-08): reported not covered (D-SP-02).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The harness MUST send requests produced by each SDK in the v1 set through the Perimeter's own request
  capture and preset matching, without network access, and record each result; whether a result is judged is
  governed by FR-003 (F-S1-02, F-S1-06, F-S2-01, F-S2-02, F-S2-07, D-SP-02).
- **FR-002**: For the Tinfoil SDK, the harness MUST cover each tinfoil preset operation that has a call in the generated
  Tinfoil SDK call table (research estimate 8 of the 13 operations), using plain (not EHBP-encrypted) requests and no
  real enclave, and MUST report each other operation as not covered by the SDK (research estimate 5) (F-S3-03,
  F-S3-05, F-S3-07, D-SP-04, D-CK-02).
- **FR-003**: For each SDK call, the expected operation ID and effects MUST come from the preset operation with the
  same method and path when exactly one operation matches, or, for an SDK that names its operations the way the
  preset's operation IDs do, from the operation with that name and the request's addressing variant; a call that
  matches several operations MUST either get its expected operation from those operations' other matchers or be
  reported as not judged with the reason (F-S6-02, F-S6-03, F-S6-05, F-S6-07, F-S6-09).
- **FR-004**: For each SDK whose matched calls include both read-only and change-effect operations, the calls sent
  MUST include at least one of each (F-S6-01, F-S6-02, F-S6-04).
- **FR-005**: SDK calls that have no preset operation MUST be sent and their observed verdict recorded (F-S3-03,
  F-S6-06).
- **FR-006**: SDK requests MUST be run both with a credential value the connection does not recognize and with the
  connection's credential placeholder, and each result MUST state which was used (F-S2-05, D-S2-01).
- **FR-007**: Each result MUST name the SDK module and version, the SDK call, the expected operation and effects, and
  the observed operation (F-S1-02, F-S6-03).
- **FR-008**: The 6 attestation refusals reachable with a stub MUST each be produced without network access, and each
  MUST pass only when the open returns an error whose text contains the refusal's expected text and no connection
  instance. The expected text is the refusal's fixed text up to its first format verb, or for the read-error refusal
  the error the stub's broken read returns, and it is recorded in each result (F-S4-01, F-S4-02, F-S4-04, F-S4-05,
  D-SP-05, D-CK-01).
- **FR-009**: The 4 attestation refusals that need a document passing verification MUST be recorded as not run with
  that reason (F-S4-03, F-S4-04, D-S4-01).
- **FR-010**: MCP tool calls through the Perimeter's MCP session MUST be recorded with their action and effects, and a
  refused call MUST be shown to return a blocked result (F-S5-04, F-S5-05).
- **FR-011**: Token placement MUST be checked for each of the 16 presets that declare it (F-S5-02, F-S5-08).
- **FR-012**: Scope selection MUST be checked for github_mcp; tinfoil_websearch MUST be reported not covered because
  its catalog has no MCP connection (F-S5-05, F-S5-08, D-SP-03).
- **FR-013**: Pinning MUST be checked with a supplied pin: an unchanged tool is exposed, a changed tool or changed
  instructions block exposure, and no pin exposes no tool (F-S5-06, D-S5-01).
- **FR-014**: google_ads, which has no package in the v1 Google SDKs, MUST be reported as not covered (F-S6-08,
  D-SP-02).
- **FR-015**: Every preset in the google and aws families with at least one one-operation endpoint in the generated
  call tables MUST have at least one judged call (research estimates: 21 of the 22 google presets, all 16 aws presets)
  (F-S1-06, F-S6-01, F-S6-08, F-S6-09, D-SP-02, D-CL-05).
- **FR-016**: For each SDK call, only the first request MUST be judged; the number of further requests the SDK sent
  for that call MUST be recorded (F-S2-01, D-SP-06).
- **FR-017**: When a preset's shipped connection config serves none of the hosts an SDK sends to, the SDK's requests
  MUST be sent through a test-supplied connection config for the same preset that serves the SDK's host; each such
  result MUST state that the config was test-supplied, and the result under the shipped config MUST be recorded as
  observed (D-CL-01).
- **FR-018**: For each SDK whose generated call table (FR-024) has fewer than 200 one-operation endpoints (research
  estimates: Tinfoil SDK 8, anthropic 135, openai 90, cohere 16, customer.io 10, Google GenAI 27), every one-operation
  endpoint in that table MUST be sent and judged. For each other SDK (research estimates: cloudflare 2,699, gitlab 868,
  Google API 730, AWS 1,122), the calls sent MUST include at least one read-only and
  one change-effect call per SDK, and per family preset with a one-operation endpoint at least one call, with one of each effect class
  where that preset's one-operation endpoints include both (F-S6-02, F-S6-05,
  F-S6-08, F-S6-09, D-SP-02, D-CL-02).
- **FR-019**: Spec 003's results MUST be written to their own results file and summary, with their own record schema,
  next to spec 002's in the run's output folder; spec 002's results file, summary and schema MUST stay unchanged
  (D-CL-03).
- **FR-020**: The SDK versions MUST be the ones the research counted (F-S1-02, F-S6-02, F-S6-05, F-S6-08, F-S6-09,
  D-SP-02); a different version, or a change in how the call tables are generated, MUST be a recorded decision that
  recomputes the research estimates (D-CL-04, D-CK-02).
- **FR-021**: An SDK call whose required arguments the harness cannot fill, or which sends no request, MUST be recorded
  not run with the reason (D-PL-07).
- **FR-022**: Each run MUST compare the versions of the modules the Perimeter requires in its own build with the
  versions used in the run, list every difference in the summary, and report a difference in a module on the capture,
  matching, attestation or MCP path as drift (constitution III, D-PL-06).
- **FR-023**: "Further requests" (FR-016) MUST count every request an SDK sends during one SDK call after the first,
  on any connection the call opens (D-SP-06).
- **FR-024**: The endpoints each SDK sends MUST come from a call table generated from the pinned SDK source; the
  generator MUST be checked against a fixed set of at least 3 known calls per SDK (30 or more: a plain path, a path
  parameter and a change-effect method per SDK, plus a genai whole-resource-name parameter and an s3 virtual-hosted
  call) (D-CL-06), each with its expected method, path
  (or AWS operation name) and source location, and the run MUST report each SDK's generated counts next to the research
  estimates (D-PL-07, D-CK-02).

### Key Entities

- **SDK call result**: SDK module and version, SDK call, credential variant (FR-006), connection config used (shipped
  or test-supplied, FR-017), expected operation ID and effects (or the not-judged reason), observed operation,
  outcome, number of further requests.
- **Attestation refusal result**: refusal, expected text, observed error text, whether a connection instance was
  returned, outcome or not-run reason.
- **MCP check result**: preset, check kind (gating, token placement, scope selection, pinning), expected and observed
  outcome.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 10 of 10 SDKs in the v1 set (Tinfoil SDK, anthropic, openai, cloudflare, cohere, gitlab, customer.io,
  Google API, Google GenAI, AWS) have their calls sent and recorded, and each produces at least one judged call, counted
  across all of the run's results files
  (F-S1-06, F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02).
- **SC-002**: Tinfoil SDK: every tinfoil preset operation with a call in the generated call table is judged, and every
  other one of the 13 operations is reported not covered: pass/fail (research estimates 8 and 5) (F-S3-03, D-CK-02).
- **SC-003**: Every one-operation endpoint in the generated call tables of the SDKs sent in full has a judged result
  (research estimate 286: Tinfoil SDK 8, anthropic 135, openai 90, cohere 16, customer.io 10, Google GenAI 27), and
  each sampled SDK (cloudflare, gitlab,
  Google API, AWS) meets FR-018's sample rule: pass/fail per SDK (F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02,
  D-CL-02).
- **SC-004**: Each SDK whose matched endpoints include both read-only and change-effect operations has at least one
  judged call of each: pass/fail per SDK (F-S6-02, F-S6-04).
- **SC-005**: 6 of 6 stub-reachable attestation refusals pass under FR-008, and 4 of 4 others are recorded not run with
  the reason (F-S4-04, D-SP-05).
- **SC-006**: 16 of 16 token-placement presets are checked (F-S5-08).
- **SC-007**: Pinning: unchanged tool exposed, changed tool blocked, changed instructions blocked, no pin exposes no
  tool: 4 of 4 pass (F-S5-06).
- **SC-008**: No connection leaves the process during a run: pass/fail (F-S2-01, F-S4-02).
- **SC-009**: Every endpoint in the generated call tables with no preset operation is sent and recorded: pass/fail
  (research estimate 346: anthropic 3, cloudflare 114, customer.io 1, Tinfoil SDK 66, gitlab 96, google_gemini 11, aws
  family 55) (F-S6-05, F-S6-06, F-S6-09, D-SP-02, D-CK-02).
- **SC-018**: The call-table generator reproduces every entry of the fixed known-call set (FR-024): pass/fail per SDK
  pattern; the summary lists each SDK's generated counts next to the research estimates (D-CK-02).
- **SC-010**: Every google and aws family preset with at least one one-operation endpoint in the generated call tables
  has at least one judged call, and google_ads is reported not covered: pass/fail per preset, over the 38 family
  presets (research estimate 37 with such an endpoint) (F-S6-08, F-S6-09, D-SP-02, D-CL-05).
- **SC-011**: github_mcp scope selection checked: pass/fail; tinfoil_websearch reported not covered (D-SP-03).
- **SC-012**: Every SDK call result records the number of further requests: pass/fail over all SDK call results
  (D-SP-06).
- **SC-013**: Every result sent through a test-supplied connection config says so, and its shipped-config result is
  recorded: pass/fail over the Tinfoil SDK and aws s3 results (D-CL-01).
- **SC-014**: Spec 002's results file, summary and record schema are unchanged by a run that includes spec 003's
  groups, and every spec 003 record validates against spec 003's schema: pass/fail (D-CL-03).
- **SC-015**: Every SDK call result names a module version equal to the pinned version: pass/fail (D-CL-04).
- **SC-016**: Every SDK call recorded not run under FR-021 carries a reason: pass/fail; the count of such calls per SDK
  is in the summary (D-PL-07).
- **SC-017**: The summary lists every build-list difference and marks each on-path difference as drift: pass/fail
  (D-PL-06).

## Assumptions

- Expectations are derived at Perimeter commit f3cbf08, as in spec 002.
- Spec 002 and its code are not changed by this feature.
- Requests to real services or real enclaves are never made; attestation refusals that need a genuinely verified
  document are out of scope (F-S4-03).
- SDKs outside the v1 set are out of scope: those with only partial or unresolved client options (F-S1-03), modules
  not published by the vendor (F-S1-04), presets with no module found (F-S1-05), and google_ads (D-SP-02).
- G8 (overlap with Tinfoil's private tf-test) is not decided here; the user decides.
- G9 (license and publishing) is not decided here; the user decides.
- Posting anything to GitHub is not decided here; the user decides.
