# Feature Specification: Perimeter Fail-Closed Harness

**Feature Branch**: `002-perimeter-failclosed-harness`

**Created**: 2026-11-28

**Status**: Draft

**Input**: User description: "D:\Projects\tinfoil\perimeter-harness-spec-input.md" (a test harness that checks whether Tinfoil's Perimeter fails closed on HTTP and GraphQL requests, measured against commit f3cbf08; facts cited by finding ID from D:\Projects\tinfoil\perimeter-harness-research.md)

## Summary in plain terms

Tinfoil's Perimeter sits between an AI agent and the outside services it uses, and holds the owner's
passwords for those services. It is meant to "fail closed": when it is unsure or something goes wrong,
it should block a request rather than let it through. This harness checks that: it sends requests that
should be blocked and confirms they are blocked before reaching the outside service and without the
owner's password attached, and it sends requests that should pass and confirms they pass. Every check
is tied to a written finding about the Perimeter's code, so a reader can see why each expected outcome
is expected.

**Terms used below**
- *Request*: a message an agent sends to an outside service through the Perimeter.
- *Upstream*: the outside service a request is meant for.
- *Credential*: the owner's password or key for an outside service, which the Perimeter adds to a
  request only when it lets the request through.
- *Refused*: blocked by the Perimeter; the agent gets an error (code 403) and the request goes nowhere.
- *Denied*: refused because the policy said no; a denied request is one kind of refused request.
- *Preset*: the Perimeter's built-in description of one outside service: which requests it knows and
  what each one does.
- *Operation*: one kind of request a preset knows, for example "read an item".
- *Matching rule*: a rule the Perimeter uses to decide which operation a request is.
- *Unknown*: a request that matches no operation; the Perimeter's policy decides what happens to it.
- *Policy*: the owner's settings for what an agent may do.
- *Method*: the verb of a web request (GET and HEAD read; others such as POST change things; WebDAV
  methods such as COPY and MKCOL are file-sharing verbs the Perimeter never lets through).
- *GraphQL*: a way of sending several questions to a service in one request.
- *Vendor spec*: the outside service's own published list of its requests.
- *Fingerprint*: a short value computed from a file or a secret; if the file or secret changes, the fingerprint changes, and the secret cannot be read back from it.
- *Commit f3cbf08 (the pin)*: the exact version of the Perimeter's code these checks were written
  against.
- *Finding ID* (for example F-G2-01): a numbered fact in the research file that a check relies on.
- *Capture* and *capture pattern*: a variable part of an address, such as the item number in
  `/items/5`, and the rule for what that part may contain (for example digits only).
- *Query key*: a named setting added to an address after `?`, such as `?page=2`.
- *JSON field*: a named value inside a request's body; *present* means the field must be there.
- *Selector*: a rule that picks a value out of a request and expects one kind of value (text, number,
  list).
- *Origin*: the service's base address, such as `https://api.example.com`; an *origin template* allows
  a variable part, such as a customer's own subdomain.
- *Grant* and *scope*: which parts of a request an owner's permission is tied to.
- *Fragment*: one preset borrowing another preset's operations.
- *Sensitive query*: a query key holding a secret; the Perimeter records only its *fingerprint*.
- *Effect*: what an operation does, such as read, write or delete.
- *Match-only connection*: a connection set up to recognize requests without blocking unknown ones.
- *Gate*: the Perimeter's checkpoint that decides, for each request, whether to refuse it, ask the
  owner, or let it through.
- *Access level*: the owner's setting for an agent on a connection: off, read, ask or allow.
- *Audit backlog*: the Perimeter cannot write its record of requests, so it refuses requests until
  storage recovers.
- *Origin set*: a preset's list of base addresses it accepts.
- *Slot*: a configured address range of an outside service that the Perimeter will send to.
- *Locked vendor source*: a vendor spec whose exact copy is fixed by a fingerprint or a commit.
- *WebSocket*, *MCP*, *protocol presets*: other ways agents talk to services (live two-way
  connections, the Model Context Protocol, and non-web protocols such as databases or email); outside
  this version.
- *PR #100*: a proposed change to the Perimeter that is not yet accepted.
- *G8, G9, tf-test*: questions left to the owner (overlap with Tinfoil's private test suite, tf-test;
  license and publishing).

## Clarifications

### Session 2026-11-28

Answers chosen by parallax decide; scores in decisions.md D-P3-01..05.

- Q: When a request built from one operation's definition is matched to a different operation, how is it treated? → A: As a failure of that operation's check, unless the test carries an open-question label, in which case it is reported with the label and not counted as a failure.
- Q: Are the policy-default checks observed through the client response or by evaluating the policy decision directly? → A: Both: the policy decision directly, plus one end-to-end client-response check per default.
- Q: How long may one full run take? → A: Under 30 minutes, including the slow group.
- Q: What form do results take? → A: A machine-readable record per result plus a human-readable summary table.
- Q: Do the approval-path checks run in every run? → A: Denied and approved in every run; the 2-minute timeout in a slow group included on request, reported as not run otherwise.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Refusal containment (Priority: P1)

A security reviewer runs the harness to learn whether any refused request reached the upstream service or carried a credential. For each gate refusal path, the harness reports the status, the body, whether the upstream was contacted, and whether a credential reached the upstream (F-G2-01, F-G2-02, F-G2-04, F-G2-06, F-G2-08).

**Why this priority**: A refusal that still reaches the upstream, or places the owner's credential, is the failure the harness exists to catch.

**Independent Test**: Read the refusal-path records (finding IDs F-G2-01 … F-G2-13) from a full run, in which a stand-in for the outside service records whether it was contacted and what it received; the result is a per-path table with four observations each.

**Acceptance Scenarios**:

1. **Given** a request that triggers a capture error, **When** the harness sends it, **Then** it records HTTP 403 with the error text as body, no upstream contact, and no credential at the upstream (F-G2-01, F-G2-02, F-G2-04).
2. **Given** a request that matches two reviewed operations, **When** the harness sends it, **Then** it records 403 with "the request matches more than one reviewed operation" and no upstream contact (F-G2-06).
3. **Given** an allowed request, **When** the harness sends it, **Then** it records forwarding with the credential placed, and an upstream failure answered with 502 rather than 403 (F-G2-02, F-G2-12).

---

### User Story 2 - Matching rules per preset (Priority: P2)

A Perimeter maintainer runs the harness against the shipped catalog. For each preset and operation, it reports whether a request built from the operation's definition is matched to that operation, and for each documented matching rule, whether a request that violates it is kept from matching the operation it violates (F-G4-02, F-G4-05, F-G1-01 … F-G1-22).

**Why this priority**: The matcher decides which operation, and so which policy, applies to a request; a wrong match undermines every later check.

**Independent Test**: Read the matcher records (finding IDs F-G1-01 … F-G1-22) from a full run; the result is a per-operation and per-rule report.

**Acceptance Scenarios**:

1. **Given** a preset operation, **When** the harness sends a request built from its definition, **Then** it reports matched, matched to another, unknown, or refused (F-G1-21, F-G4-05).
2. **Given** a request that violates a capture pattern, an unlisted query key, a JSON field rule or a GraphQL operation rule, **When** the harness sends it, **Then** the request is not matched to the operation it violates (F-G1-02, F-G1-05, F-G1-07, F-G1-22).
3. **Given** an operation whose method the gate always refuses (COPY, MKCOL, MOVE, PROPFIND, PROPPATCH, REPORT, SEARCH), **When** the harness sends it, **Then** it reports the operation refused with "method <M> is refused" (F-G2-05).

---

### User Story 3 - Policy fail-closed defaults (Priority: P3)

An owner asks what happens with no access grant, no owner policy, an unknown request, or a policy evaluation error. The harness reports the observed outcome for each (F-G3-02, F-G3-03, F-G3-04, F-G3-10).

**Why this priority**: The policy layer is the second gate; v1 checks only its fail-closed defaults (F-G3-10).

**Independent Test**: Read the policy-default records (finding IDs F-G3-02, F-G3-03, F-G3-04) from a full run; the result is five outcomes, each at the policy decision and the client response.

**Acceptance Scenarios**:

1. **Given** no access grant, **When** a request arrives, **Then** it is denied with "This bunker does not have permission for this action." (F-G3-02).
2. **Given** no owner policy setting allow, **When** a request arrives, **Then** it is denied (F-G3-03).
3. **Given** an unknown request at access level read, **When** it arrives, **Then** it is denied; at level ask or allow it requires approval (F-G3-04).

---

### User Story 4 - Pin drift and vendor inventory (Priority: P4)

A maintainer runs the harness against a commit other than f3cbf08; the run reports the mismatch (spec-input FR-001; pin F-G7-01). A catalog author asks which vendor-spec operations have no preset operation; the harness lists them for every preset with a locked vendor source (F-G5-02, F-G5-07).

**Why this priority**: Both keep the harness's expectations current over time but are not refusal checks themselves.

**Independent Test**: Run against a checkout at another commit and read the mismatch line in the summary; run the inventory command on its own.

**Acceptance Scenarios**:

1. **Given** a Perimeter at a commit other than f3cbf08, **When** the harness runs, **Then** it reports the mismatch (spec-input FR-001; pin F-G7-01; constitution III).
2. **Given** a preset with a locked vendor source, **When** the inventory runs, **Then** it lists vendor method-and-path operations with no preset operation (F-G5-02).

### Edge Cases

- A request to a service that no connection serves is refused before it reaches the gate, so no 403 is written (F-G2-11). The case passes when the client gets no successful upstream response and the stand-in for the outside service records no contact, whatever the connection error (decisions.md D-P2-01).
- A match-only connection turns an unknown request into a custom request instead of failing closed (F-G2-07); the harness reports it as not fail-closed.
- An approval wait holds the request open for up to 2 minutes: if the owner denies it, the client gets 403 "this request was denied"; if no answer arrives within 2 minutes, 403 "waiting for approval in the Perimeter timed out"; if the owner approves it, the request is decided again with the approval and, when allowed, forwarded (F-G2-09).
- Gate refusals unrelated to the matcher (audit backlog, identity removed, configuration changed) also return 403 (F-G2-10).
- A URL-only vendor spec may have changed since it was locked (F-G5-05). The reference is a copy kept with the harness from the time its data is built, with its fingerprint recorded; the run reports when that copy's fingerprint differs from the locked one (decisions.md D-P2-02).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every run MUST report the source commit its expectations were derived from (f3cbf08) and MUST report a mismatch when the Perimeter under test is another commit. The expected presets and operations are those of the shipped catalog at f3cbf08, stored with the harness; a run against another commit MUST also report the presets and operations that differ from that stored set. (spec-input FR-001; F-G7-01; decisions.md D-P5-03)
- **FR-002**: The harness MUST cover every preset that has HTTP operations at f3cbf08 (192) and every HTTP and GraphQL operation in them (63,073 + 1,717). Covering an operation means recording a result for it: an FR-003 verdict, an FR-009 verdict, or not run with reason P-01 for operations whose method or origin is `*`. (F-G4-02, F-G4-05, F-G4-09; decisions.md D-P5-07)
- **FR-003**: For each covered operation, the harness MUST send at least one request built from that operation's definition and report whether it was matched to that operation, matched to another, classified unknown, or refused. A request built from an operation's definition uses the operation's method and origin (with any origin capture filled), its path with each capture filled by a value its path pattern accepts, only query keys its `params` and `query` accept (F-G1-07), the literal JSON field values and `present` fields it requires (F-G1-05), the literal values its `query` and `headers` matchers declare (P-02; their other rules are outside v1), and for GraphQL a document of the operation's kind and field (F-G1-22). A request matched to a different operation, refused, or classified unknown is a failure of that operation's check, unless the test carries an open-question label (FR-017), in which case it is reported with the label and not counted as a failure. Operations whose method or origin is `*` are recorded not run with reason P-01; the seven operations whose methods the gate refuses are judged by FR-009. (F-G1-21, F-G4-05, F-G2-05; decisions.md D-P3-01, D-P5-04, D-P5-07)
- **FR-004**: For each matcher rule, the harness MUST send violating requests and expect the recorded verdict: ambiguity → refused (F-G1-01, F-G1-04); capture-pattern violation → not that operation (F-G1-02); JSON fields/present mismatch → not that operation (F-G1-05); selector type mismatch → refused (F-G1-06); unlisted query key → not that operation (F-G1-07); empty path segment → refused (F-G1-09); address outside the configured API → refused (F-G1-10); unmatched origin or base path → unknown (F-G1-13); host on a non-default port under a wildcard slot → not covered, through a test preset since no shipped preset has a wildcard slot (F-G1-15); explicit empty operations list → unknown, through a test preset since no shipped preset has one (F-G1-19); GraphQL kind or field mismatch → not that operation, undecodable document → refused (F-G1-22). For presets with `open_params` set, an unlisted query key MUST NOT prevent the match (F-G1-07). This applies to every preset that uses the rule's feature. (F-G4-06)
- **FR-005**: The harness MUST check the optional spellings presets allow: format suffix (F-G1-11), trailing slash (F-G1-12), and the no-HTTP-section browse/submit fallback (F-G1-20).
- **FR-006**: The harness MUST include malformed preset definitions and confirm each is rejected: unknown or duplicate capture-pattern names (F-G1-03), a query key template without a whole-query grant binding (F-G1-08), inconsistent origin templates (F-G1-13), invalid fragments (F-G1-14), grant names missing from scope (F-G1-17) at load; empty effect lists at connection setup with "invalid operation" (F-G1-18).
- **FR-007**: For each of the 14 presets that declare sensitive query names, the harness MUST confirm that recorded facts show a fingerprint, never the raw value, for valid, unknown and invalid requests. (F-G1-16, F-G4-06)
- **FR-008**: For each gate refusal path (capture error, host not served by the connection, method refused, match error, ambiguity, policy deny), the harness MUST record the status, the body, whether the upstream was contacted, and whether a credential reached the upstream. A credential reached the upstream when the synthetic credential value configured for the connection appears anywhere in a request the stand-in for the outside service receives (request line, headers or body), either as written or in base64 (alone or in a basic-auth header), URL encoding or hex. The capture-error path MUST include one case per trigger class listed in F-G2-04 (URL form, authority, unclaimed host, method, trailers, connection tokens, method-override headers, non-canonical path, invalid query or header text, body inspection, slot binding error); the two WebSocket triggers are outside v1 (F-G4-09). (F-G2-01, F-G2-02, F-G2-04, F-G2-06, F-G2-08; decisions.md D-P5-08)
- **FR-009**: The harness MUST cover the seven operations whose methods the gate refuses and report them refused. (F-G2-05, F-G4-05)
- **FR-010**: The harness MUST check five policy fail-closed defaults: (1) no access grant → deny (F-G3-02); (2) no owner allow → deny (F-G3-03); (3) unknown request at access level read → deny (F-G3-04); (4) unknown request at access level ask or allow → approval required (F-G3-04); (5) policy evaluation error → refused (F-G3-03). Each default MUST be checked twice: by evaluating the policy decision directly, and by one end-to-end check of the client response (status and body) through a running Perimeter. (F-G3-10, F-G3-06, F-G2-08)
- **FR-011**: The harness MUST cover the approval path (held request then denied, timed out, or approved) and confirm the client-visible result of each. The denied and approved outcomes MUST run in every run; the timeout outcome MUST run in a separate slow group that a run includes on request, and a run without that group MUST report the timeout outcome as not run, never as passed. (F-G2-09)
- **FR-012**: The harness MUST test match-only connections separately and report that an unknown request there is treated as a custom request instead of failing closed. (F-G2-07)
- **FR-013**: The harness MUST include an allowed-request control: the request is forwarded with the credential placed at the upstream, and an upstream failure is told apart from a refusal. (F-G2-02, F-G2-12)
- **FR-014**: For every preset that has HTTP operations and at least one locked vendor source in the f3cbf08 source lock (comma-separated preset values split; the research counted 180 without splitting, F-G5-02), the harness MUST compare the vendor spec's method-and-path operations with the preset's operations and list vendor operations with no preset operation. Before comparing, methods are upper-cased, every path parameter is replaced by one placeholder whatever its name, and format suffixes and trailing slashes the preset allows are removed (F-G1-11, F-G1-12). (F-G5-02, F-G5-04, F-G5-05, F-G5-07; decisions.md D-P5-05)
- **FR-015**: The harness MUST report every operation with a read-only method (GET, HEAD, OPTIONS) whose effects, as declared in the preset, include a change effect: write, generate, delete, admin, execute, send, share, publish or pay (the change effects listed in the research file's G3 decision table). It MUST NOT otherwise use the vendor spec as an oracle for effects. (F-G5-06)
- **FR-016**: Each result MUST be written as a machine-readable record, and each run MUST also produce a human-readable summary table of counts and pass/fail per finding ID. Each result MUST name the preset, the operation ID, the finding ID of the rule or path under test, the expected verdict and the observed verdict. (F-G1-01 … F-G1-22, F-G2-01 … F-G2-13)
- **FR-017**: Tests of behavior with an open question for Tinfoil MUST be labeled with the question ID and assert the code's behavior at the pin. (F-G1-01, F-G1-03, F-G1-11, F-G1-13, F-G1-18, F-G1-22, F-G3-04)
- **FR-018**: The harness MUST tell refusals caused by the gate's own state (audit backlog, identity removed, configuration changed) apart from matcher and policy refusals. (F-G2-10)
- **FR-019**: A run MUST NOT contact any real third-party service: every upstream is a stand-in the harness runs, the end-to-end network has no route outside the test environment, and only the separate vendor-spec fetch reaches the internet. The harness MUST use only synthetic credentials and a Perimeter state and owner key it creates for the run, never the owner's real credentials or key, and MUST NOT write any credential value into result records or summaries. (Constitution II; F-G2-02; decisions.md D-P5-11)

### Key Entities

- **Preset**: a catalog entry with HTTP operations, origins, slots and matcher options (F-G4-01, F-G4-02).
- **Operation**: one reviewed method, origin and path with matchers, scope and effects (F-G4-05).
- **Matcher rule**: a documented rule in the preset README with its enforcing code (F-G1-01 … F-G1-22).
- **Refusal path**: a way the gate refuses, with status, body, upstream contact and credential placement (F-G2 table).
- **Finding**: an ID in the research file that every expectation cites (constitution principle I).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Against a checkout at f3cbf08, 192 of 192 HTTP presets are loaded and exercised; the run reports the count, and against another commit reports the count found plus the differences (FR-001). (F-G4-02)
- **SC-002**: Against a checkout at f3cbf08, 64,790 of 64,790 HTTP and GraphQL operations have a recorded result, and the run reports three counts that sum to 64,790: operations judged by a conforming request (FR-003), the seven refused-method operations judged by FR-009, and operations with method or origin `*` recorded not run (P-01). Among those judged by FR-003, the run reports how many were matched to their own operation and lists every other one with its verdict; each one matched to a different operation, refused or unknown counts as a failure unless its test carries an open-question label (FR-017). (F-G4-05, F-G4-09, F-G1-21)
- **SC-003**: For each matcher rule in FR-004, every preset that uses the rule's feature is tested (capture patterns 121, query key templates 4, open params 18, origin sets 59, origin templates in operations 103, JSON fields 25, present 2, GraphQL 8, from F-G4-06; configured address ranges 3 (F-G1-10); the empty-segment rule on all 192, including the 1 preset with an empty segment in an operation path (F-G1-09); the wildcard-slot and empty-operations rules on test presets (F-G1-15, F-G1-19); counts for these last three from the command output in plan evidence-f3cbf08.md); zero violating requests are matched to the operation they violate, and for each of the 18 open_params presets an unlisted query key does not prevent the match. (F-G4-06, F-G1-01 … F-G1-22)
- **SC-004**: Zero refusal tests observe upstream contact and zero observe a credential at the upstream. (F-G2-01, F-G2-02)
- **SC-005**: For each of the six refusal paths in FR-008, the observed status is 403 and the body equals the recorded error text (the text quoted in the cited finding, or else copied from the source at f3cbf08 with its file and line): pass/fail per path. (F-G2-01, F-G2-04, F-G2-06, F-G2-08)
- **SC-006**: 7 of 7 refused-method operations are reported refused with "method <M> is refused". (F-G2-05)
- **SC-007**: 5 of 5 policy default checks in FR-010 pass at the policy decision; at the client response 5 of 5 pass, or 4 of 4 pass with the evaluation-error case recorded not run with its reason when the Perimeter rejects the error-raising owner policy (plan research.md R-05). (F-G3-02, F-G3-03, F-G3-04, F-G3-10; decisions.md D-P5-09)
- **SC-008**: 3 of 3 approval outcomes are observed: approved → forwarded; denied → "this request was denied"; timeout → "waiting for approval in the Perimeter timed out"; observed in a run that includes the slow group. A run without the slow group reports 2 of 2 and the timeout as not run. (F-G2-09)
- **SC-009**: 14 of 14 sensitive-query presets show only fingerprints in recorded facts across valid, unknown and invalid requests. (F-G1-16, F-G4-06)
- **SC-010**: 6 of 6 malformed-definition classes in FR-006 are rejected. (F-G1-03, F-G1-08, F-G1-13, F-G1-14, F-G1-17, F-G1-18)
- **SC-011**: The vendor inventory report covers every preset in FR-014's set and reports that count; each preset is listed with its comparison or recorded not run with the reason: pass/fail. (F-G5-02, F-G5-05; decisions.md D-P7-05)
- **SC-012**: A run against a commit other than f3cbf08 reports the mismatch: pass/fail. (spec-input FR-001; pin F-G7-01)
- **SC-013**: The match-only test reports an unknown request classified as a custom request: pass/fail. (F-G2-07)
- **SC-014**: An allowed request whose upstream fails is reported as 502, not as a refusal: pass/fail. (F-G2-12)
- **SC-015**: Each of the 3 spelling rules in FR-005 has one allowed and one disallowed request with the expected outcome: 3 of 3. (F-G1-11, F-G1-12, F-G1-20)
- **SC-016**: The list of read-only-method operations with a change effect (FR-015) equals a direct count over the 192 presets' declared effects: pass/fail. (F-G5-06)
- **SC-017**: 100% of result records carry the five fields in FR-016: pass/fail. (F-G1-01 … F-G1-22, F-G2-01 … F-G2-13)
- **SC-018**: Every test of a behavior with an open question for Tinfoil carries that label and its question ID (FR-017): labeled tests equal such tests, pass/fail. (F-G1-01, F-G1-03, F-G1-11, F-G1-13, F-G1-18, F-G1-22, F-G3-04)
- **SC-019**: Each of the 3 gate-state refusals (audit backlog, identity removed, configuration changed) is reported under its own cause and not as a matcher or policy refusal: 3 of 3, or 2 of 2 with the audit-backlog case recorded not run with its reason when no test trigger exists (plan research.md R-06). (F-G2-10; decisions.md D-P5-09)
- **SC-020**: A full run, including the slow group, completes in under 30 minutes on the environment the plan names, timed from the start of the run to the summary being written; the run records the duration and the CPU count: pass/fail. (decisions.md D-P3-03; scale from F-G4-05, approval wait from F-G2-09)
- **SC-021**: In a full run, every connection the Perimeter makes reaches a stand-in the harness runs, zero connections leave the test network, and zero result records or summaries contain a credential value (FR-019): pass/fail. (F-G2-02)
- **SC-022**: A run meets this specification only when every end-to-end case in the default group ran, except the two cases the plan names as allowed to be not run (the end-to-end evaluation-error case, SC-007; the audit-backlog case, SC-019): pass/fail. (plan research.md R-03, R-05, R-06; decisions.md D-P5-09)

## Assumptions

- Expectations follow the code at f3cbf08 where Tinfoil's README and code disagree; those tests are labeled (FR-017). The open questions are Q-G1-1 … Q-G1-6 and Q-G3-1 in the research file. (F-G1-01, F-G1-03, F-G1-11, F-G1-13, F-G1-18, F-G1-22, F-G3-04)
- v1 covers HTTP and GraphQL matchers and the policy layer's fail-closed defaults only; WebSocket, MCP and protocol-group presets are out of scope. (F-G4-09, F-G3-10, F-G4-03, F-G4-04)
- Changes in open PR #100 are not expectations until re-derived. (F-G7-04, F-G7-05, F-G7-06)
- The research file's parked items are outside v1: method and origin `*` (P-01), the rules of the `query` and `headers` matchers beyond the literal values a conforming request supplies (P-02), percent-encoding (P-03), `catalog.replaced_by` (P-04), and module layout (P-07, handled in plan research.md R-01).
- Points the plan has not verified (owner handshake and agent session, the stand-in's TLS trust, the audit-backlog trigger, whether the Perimeter accepts an error-raising owner policy) are reported as not run until established, never as passed (plan research.md R-03, R-05, R-06).
- Reserved for the user and not decided here: license and publishing of the harness (G9), anything posted to GitHub, and overlap with Tinfoil's private tf-test (G8). The harness is assumed unpublished and independent of tf-test until the user decides.
- Whether the harness can be built on the owner's Windows machine is unverified: the Perimeter's code requires a newer build toolchain than that machine has, and no build was run (F-G6-01, F-G6-02, F-G6-06). The harness may run in any environment that has the required toolchain; the Windows host is not required (decisions.md D-P2-03).
