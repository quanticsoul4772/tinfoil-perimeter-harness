# Spec input: 003 SDK coverage for the Perimeter fail-closed harness

Input for `/speckit.specify`. Every requirement and criterion cites findings in `sdk-coverage-research.md` (F-S1-01 to
F-S6-09). Priorities follow the decision recorded there (D-S0-01): A+B first (vendor SDKs as real-traffic generators,
the Tinfoil SDK first), then D (Tinfoil attestation refusals), then C (MCP).

## Feature description

What: run requests produced by real client SDKs through the Perimeter's own request capture, matching and gating, with
no network access, and compare the operation each request is judged as with the operation the preset declares for that
SDK call. Add the Tinfoil attestation refusals and the MCP session checks that can be reached the same way.

Why: spec 002 builds its conforming requests from the presets themselves, so it cannot show a preset that disagrees
with what real clients send (F-S6-03, F-S6-06). The Perimeter's capture and matching accept requests from any client
connection and decide before any upstream contact (F-S2-01, F-S2-03), and SDKs exist that can be pointed at them
(F-S1-02).

## User scenarios

### Scenario 1: real SDK traffic through the presets (priority A+B; Tinfoil SDK first)

A harness user runs the SDK group. For each SDK in the v1 set (F-S1-06), calls are made, each request reaches the
Perimeter's matching for the SDK's preset, and the result shows the expected and the observed operation.

Acceptance:
1. Given a Tinfoil SDK call that has a preset operation (8 of the 13 operations, F-S3-03), when it is sent, then the
   recorded facts name that operation and its declared effects, and no real enclave is needed (F-S3-05, F-S3-07).
2. Given a vendor SDK call whose method and path match exactly one preset operation, when it is sent, then the result
   records that operation's ID and effects as expected and the operation the Perimeter matched as observed (F-S6-02,
   F-S6-03).
3. Given an SDK call that has no preset operation, when it is sent, then the observed verdict is recorded
   (F-S3-03, F-S6-06).
4. Given any SDK call, nothing is sent outside the process (F-S2-01).

### Scenario 2: Tinfoil attestation refusals (priority D)

A harness user runs the attestation group. Each attestation refusal that a stub can cause is produced and recorded with
its text; the refusals that need a genuinely verified document are recorded as not run with that reason.

Acceptance:
1. Given each of the 6 refusals reachable with a stub (F-S4-04), when the attestation is attempted, then the refusal
   occurs with its text and no network access (F-S4-02).
2. Given each of the 4 refusals that need a document passing verification (F-S4-03, F-S4-04), then the result records
   it as not run with that reason.

### Scenario 3: MCP session checks (priority C)

A harness user runs the MCP group. Tool calls pass through the Perimeter's MCP session gating, and token placement,
scope selection and pinning are checked for the presets that use them.

Acceptance:
1. Given a tool call through the MCP session, then the recorded facts carry the read or use action and the effects the
   tool's hints imply, and a refused call returns a blocked result (F-S5-04, F-S5-05).
2. Given a preset with token placement (16 presets, F-S5-08), then the token is placed as the preset declares
   (F-S5-02).
3. Given a pin, then a tool whose definition or instructions differ from the pin is not exposed, and with no pin no tool
   is exposed (F-S5-06).

## Functional requirements

- **FR-001** The harness MUST send requests produced by each SDK in the v1 set through the Perimeter's own request
  capture and preset matching, without network access, and record each result; whether a result is judged is governed
  by FR-003 (F-S1-02, F-S1-06, F-S2-01, F-S2-02, F-S2-07).
- **FR-002** For the Tinfoil SDK, the harness MUST cover each of the 8 preset operations that have a Tinfoil SDK call,
  without a real enclave, and MUST report the 5 operations without one as not covered by the SDK (F-S3-03, F-S3-05,
  F-S3-07).
- **FR-003** For each SDK call, the expected operation ID and effects MUST come from the preset operation with the same
  method and path when exactly one operation matches, or, for an SDK that names its operations the way the preset's
  operation IDs do, from the operation with that name and the request's addressing variant; a call that matches several
  operations MUST either get its expected operation from those operations' other matchers or be reported as not judged
  with the reason (F-S6-02, F-S6-03, F-S6-05, F-S6-07, F-S6-09).
- **FR-004** For each SDK whose matched calls include both read-only and change-effect operations, the selected calls
  MUST include at least one of each (F-S6-01, F-S6-02, F-S6-04).
- **FR-005** SDK calls that have no preset operation MUST be sent and their observed verdict recorded (F-S3-03,
  F-S6-06).
- **FR-006** SDK requests MUST be run both with a credential value the connection does not recognize and with the
  connection's credential placeholder, and each result MUST state which was used (F-S2-05).
- **FR-007** Each result MUST name the SDK module and version, the SDK call, the expected operation and effects, and the
  observed operation (F-S1-02, F-S6-03).
- **FR-008** The 6 attestation refusals reachable with a stub MUST each be produced and their refusal text recorded,
  without network access (F-S4-01, F-S4-02, F-S4-04).
- **FR-009** The 4 attestation refusals that need a document passing verification MUST be recorded as not run with that
  reason (F-S4-03, F-S4-04).
- **FR-010** MCP tool calls through the Perimeter's MCP session MUST be recorded with their action and effects, and a
  refused call MUST be shown to return a blocked result (F-S5-04, F-S5-05).
- **FR-011** Token placement MUST be checked for each of the 16 presets that declare it (F-S5-02, F-S5-08).
- **FR-012** Scope selection MUST be checked for the presets that declare an MCP scope (F-S5-05, F-S5-08).
- **FR-013** Pinning MUST be checked with a supplied pin: an unchanged tool is exposed, a changed tool or changed
  instructions block exposure, and no pin exposes no tool (F-S5-06).
- **FR-014** The google family presets that have no package in google.golang.org/api (google_ads, google_gemini) MUST
  be reported as not covered by the v1 SDKs (F-S6-08).
- **FR-015** Every preset in the google and aws families with an SDK endpoint that matches exactly one of its
  operations (20 of the 22 google presets, all 16 aws presets) MUST have at least one judged call (F-S1-06, F-S6-01,
  F-S6-08, F-S6-09).

## Success criteria

- **SC-001** All 9 SDKs in the v1 set (Tinfoil SDK, anthropic, openai, cloudflare, cohere, gitlab, customer.io,
  google API, AWS) have their calls sent and recorded, and each produces at least one judged call (F-S1-06, F-S6-02,
  F-S6-05, F-S6-08, F-S6-09).
- **SC-002** Tinfoil SDK: 8 of 8 operations with an SDK call are judged, and 5 of 5 without one are reported not
  covered (F-S3-03).
- **SC-003** Every SDK endpoint that matches exactly one operation of a preset has a recorded result for that preset:
  5,678 endpoint and preset pairs (tinfoil 8, anthropic 135, openai 90, cloudflare 2,699, cohere 16, customer.io 10,
  gitlab 868, google family 730, aws family 1,122) (F-S6-02, F-S6-05, F-S6-08, F-S6-09).
- **SC-004** Each SDK whose matched endpoints include both read-only and change-effect operations has at least one
  judged call of each: pass/fail per SDK (F-S6-02, F-S6-04).
- **SC-005** 6 of 6 stub-reachable attestation refusals occur with their expected text, and 4 of 4 others are recorded
  not run with the reason (F-S4-04).
- **SC-006** 16 of 16 token-placement presets are checked (F-S5-08).
- **SC-007** Pinning: unchanged tool exposed, changed tool blocked, changed instructions blocked, no pin exposes no
  tool: 4 of 4 pass (F-S5-06).
- **SC-008** No connection leaves the process during a run: pass/fail (F-S2-01, F-S4-02).
- **SC-009** Every SDK endpoint with no preset operation is sent and recorded: 335 endpoints (anthropic 3, cloudflare
  114, customer.io 1, Tinfoil SDK 66, gitlab 96, aws family 55) (F-S6-05, F-S6-06, F-S6-09).
- **SC-010** 36 of 36 google and aws family presets with a one-operation endpoint have at least one judged call, and
  google_ads and google_gemini are reported not covered: pass/fail per preset, over the 38 family presets (F-S6-08,
  F-S6-09).

## Out of scope

- Changing spec 002 or its code.
- G8 (overlap with tf-test), G9 (license and publishing), and posting to GitHub: the user decides.
- SDKs outside the v1 set: those with only partial or unresolved client options (F-S1-03), modules not published by the
  vendor (F-S1-04), and presets with no module found (F-S1-05).
- Any request to a real service or a real enclave.
- Attestation refusals that need a genuinely verified document (F-S4-03).

## [NEEDS CLARIFICATION]

1. Should google_gemini be covered through google.golang.org/genai, and google_ads through another Go client, both
   outside the v1 set (F-S6-08)?
2. tinfoil_websearch declares an MCP scope but its catalog has no MCP connection; which connection carries it, and is it
   in scope for FR-012 (F-S5-08)?
3. Should the harness also check whether the `tinfoil` preset accepts requests whose bodies the Tinfoil SDK encrypts, or
   only the plain requests a client behind the Perimeter sends (F-S3-06)?
4. How should a failed Tinfoil connection open be judged, given that the open returns an error and no connection
   instance (F-S4-05)?
5. Should an SDK's reaction to the gate's 403 (for example a retry) count toward the result (F-S2-01)?

## Traceability

| Item | Findings |
|---|---|
| FR-001 | F-S1-02, F-S1-06, F-S2-01, F-S2-02, F-S2-07 |
| FR-002 | F-S3-03, F-S3-05, F-S3-07 |
| FR-003 | F-S6-02, F-S6-03, F-S6-05, F-S6-07, F-S6-09 |
| FR-004 | F-S6-01, F-S6-02, F-S6-04 |
| FR-005 | F-S3-03, F-S6-06 |
| FR-006 | F-S2-05 |
| FR-007 | F-S1-02, F-S6-03 |
| FR-008 | F-S4-01, F-S4-02, F-S4-04 |
| FR-009 | F-S4-03, F-S4-04 |
| FR-010 | F-S5-04, F-S5-05 |
| FR-011 | F-S5-02, F-S5-08 |
| FR-012 | F-S5-05, F-S5-08 |
| FR-013 | F-S5-06 |
| FR-014 | F-S6-08 |
| FR-015 | F-S1-06, F-S6-01, F-S6-08, F-S6-09 |
| SC-001 | F-S1-06, F-S6-02, F-S6-05, F-S6-08, F-S6-09 |
| SC-002 | F-S3-03 |
| SC-003 | F-S6-02, F-S6-05, F-S6-08, F-S6-09 |
| SC-004 | F-S6-02, F-S6-04 |
| SC-005 | F-S4-04 |
| SC-006 | F-S5-08 |
| SC-007 | F-S5-06 |
| SC-008 | F-S2-01, F-S4-02 |
| SC-009 | F-S6-05, F-S6-06, F-S6-09 |
| SC-010 | F-S6-08, F-S6-09 |
