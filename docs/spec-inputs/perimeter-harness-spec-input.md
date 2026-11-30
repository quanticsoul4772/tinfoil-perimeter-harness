# Perimeter fail-closed test harness: spec-kit input

Input for `/speckit.specify`, then `/speckit.plan`. All evidence is in `perimeter-harness-research.md`. Each requirement and criterion cites finding IDs from that file (F-Gx-nn) and nothing else. Tech stack, file layout and design are left to `/speckit.plan`.

## Feature description (what and why)

**What:** a test harness that checks whether Tinfoil's Perimeter fails closed on HTTP and GraphQL requests, measured against the Perimeter source at commit `f3cbf08` (F-G7-01, F-G7-02). For every reviewed HTTP operation in the shipped preset catalog, the harness:
1. confirms that a request built from the operation's own definition gets its expected verdict;
2. confirms that requests breaking each documented matching rule are refused, or classified as unknown, and never matched to the operation they break;
3. confirms that every refusal at the gate stops the request before the upstream service and before any credential is placed;
4. checks the policy layer's fail-closed defaults (F-G4-09, F-G3-10).

**Why:** the Perimeter's matcher and gate decide whether an agent's request reaches a third-party API carrying the owner's credential. The catalog has 192 presets with 64,790 HTTP and GraphQL operations (F-G4-02, F-G4-05). The README states 22 matching rules for them, each traced to the code that enforces it (F-G1-01…F-G1-22). Unknown requests go on to policy instead of being refused (F-G2-07, F-G3-04). One connection mode is explicitly not fail-closed (F-G2-07). An open change rewrites the policy layer and part of the matcher (F-G7-04, F-G7-05, F-G7-06). A harness that ties each expectation to the documented rule and to the code that enforces it makes regressions, and differences between documentation and code, visible.

## User scenarios

1. **Catalog regression check.** A Perimeter maintainer runs the harness against the catalog at the pinned commit. They get, for each preset and operation, whether a conforming request is matched to that operation, and every operation where it is not, with the observed verdict (F-G4-02, F-G4-05, F-G2-05).
2. **Rule violation check.** A reviewer asks whether a request that breaks a documented matching rule (path constraint, unlisted query key, wrong JSON field, wrong GraphQL operation, empty path segment, address outside the configured API) can still match. They get a per-rule, per-preset result showing that no violating request matched the operation it violates (F-G1-01…F-G1-22, F-G4-06).
3. **Refusal containment check.** A security reviewer asks whether any refused request reached the upstream or carried a credential. They get, for each refusal path, the status, the body and whether upstream contact or credential placement happened (F-G2-01, F-G2-02, F-G2-04, F-G2-06, F-G2-08).
4. **Policy default check.** An owner asks what happens with no access grant, no owner policy, an unknown request, or a policy evaluation error. They get the observed outcome for each default (F-G3-02, F-G3-03, F-G3-04, F-G3-10).
5. **Vendor inventory cross-check.** A catalog author asks which operations in a vendor's published API spec have no reviewed preset operation. They get a per-preset list for every preset with a locked vendor source (F-G5-02, F-G5-07).
6. **Pin drift.** A maintainer runs the harness against a commit other than the pinned one. The run reports the mismatch instead of passing silently (F-G7-02, F-G7-05, F-G7-06).

## Functional requirements

- **FR-001**: Every run MUST report the source commit its expectations were derived from (`f3cbf08`). It MUST report a mismatch when the Perimeter under test is a different commit. (F-G7-01, F-G7-02, F-G7-05, F-G7-06)
- **FR-002**: The harness MUST cover every preset that has HTTP operations (192), and every HTTP and GraphQL operation in them (63,073 + 1,717). (F-G4-02, F-G4-05, F-G4-09)
- **FR-003**: For each covered operation, the harness MUST send at least one request built from that operation's definition. It MUST report whether the request was matched to that operation, matched to another, classified unknown, or refused. (F-G1-21, F-G4-05)
- **FR-004**: For each matcher rule, the harness MUST send violating requests and expect the verdict the research records for that rule:
  - ambiguity → refused (F-G1-01, F-G1-04)
  - capture-pattern violation → not that operation (F-G1-02)
  - JSON `fields`/`present` mismatch → not that operation (F-G1-05)
  - selector type mismatch → refused (F-G1-06)
  - unlisted query key → not that operation (F-G1-07)
  - empty path segment → refused (F-G1-09)
  - address outside the configured API → refused (F-G1-10)
  - unmatched origin or base path → unknown (F-G1-13)
  - GraphQL kind or field mismatch → not that operation; an undecodable document → refused (F-G1-22)

  This applies to every preset that uses the rule's feature. (F-G4-06)
- **FR-005**: The harness MUST check the optional spellings presets allow: format suffix (F-G1-11), trailing slash (F-G1-12), and the no-HTTP-section browse/submit fallback (F-G1-20). It MUST confirm that each allowed spelling is matched and each disallowed one is not.
- **FR-006**: The harness MUST include malformed preset definitions and confirm each is rejected at load: unknown or duplicate capture-pattern names (F-G1-03), a query key template without a whole-query grant binding (F-G1-08), inconsistent origin templates (F-G1-13), invalid fragments (F-G1-14), grant names missing from scope (F-G1-17), empty effect lists (F-G1-18).
- **FR-007**: For each of the 14 presets that declare sensitive query names, the harness MUST confirm that recorded facts show a fingerprint, never the raw value, for valid, unknown and invalid requests alike. (F-G1-16, F-G4-06)
- **FR-008**: For each gate refusal path (capture error, host not served by the connection, method refused, match error, ambiguity, policy deny), the harness MUST record four things: the status, the body, whether the upstream was contacted, and whether a credential reached the upstream. (F-G2-01, F-G2-02, F-G2-04, F-G2-06, F-G2-08)
- **FR-009**: The harness MUST cover the seven operations whose methods the gate refuses (COPY, MKCOL, MOVE, PROPFIND, PROPPATCH, REPORT, SEARCH). It MUST report them as unreachable, not as matched. (F-G2-05, F-G4-05)
- **FR-010**: The harness MUST check the policy layer's fail-closed defaults:
  - no access grant → deny (F-G3-02)
  - no owner allow → deny (F-G3-03)
  - an unknown request at the read level → deny, and at the ask or allow level → approval required (F-G3-04)
  - an evaluation error → refused (F-G3-03)

  (F-G3-10)
- **FR-011**: The harness MUST cover the approval path: a held request that is then denied, times out, or is approved. It MUST confirm the client-visible result of each. (F-G2-09)
- **FR-012**: The harness MUST test connections in match-only mode separately. It MUST report that an unknown request there is treated as a custom request instead of failing closed. (F-G2-07)
- **FR-013**: The harness MUST include an allowed-request control. The request is forwarded with the credential placed at the upstream, and an upstream failure is told apart from a refusal. (F-G2-02, F-G2-12)
- **FR-014**: For every preset with a locked vendor source (180), the harness MUST compare the vendor spec's method-and-path operations with the preset's operations. It MUST list vendor operations that have no preset operation. Sources pinned only by URL MUST be compared against a stored copy whose checksum matches the lock. (F-G5-02, F-G5-04, F-G5-05, F-G5-07)
- **FR-015**: The harness MUST report any read-only method (GET, HEAD, OPTIONS) operation whose effects include a change effect, as a coarse cross-check against the vendor spec. It MUST NOT treat the vendor spec as an independent oracle for effects otherwise. (F-G5-06)
- **FR-016**: Each result MUST name the preset, the operation ID, the research finding ID of the rule or path under test, the expected verdict and the observed verdict. (F-G1-01…F-G1-22, F-G2-01…F-G2-13)
- **FR-017**: Tests of behavior that has an open question for Tinfoil MUST be labeled as such and assert the code's behavior at the pinned commit. (F-G1-01, F-G1-03, F-G1-11, F-G1-13, F-G1-18, F-G1-22, F-G3-04)

## Success criteria

- **SC-001**: 192 of 192 HTTP presets are loaded and exercised; the run reports the count. (F-G4-02)
- **SC-002**: 64,790 of 64,790 HTTP and GraphQL operations have at least one conforming request sent. The run reports how many were matched to their own operation and lists every other one with its verdict. (F-G4-05, F-G1-21)
- **SC-003**: For each matcher rule in FR-004, every preset that uses the rule's feature is tested. Counts: capture patterns 121, query key templates 4, open params 18, origin sets 59, origin templates in operations 103, JSON fields 25, present 2, GraphQL 8. Pass when zero violating requests are matched to the operation they violate. (F-G4-06, F-G1-01…F-G1-22)
- **SC-004**: Zero refusal tests observe upstream contact, and zero observe a credential at the upstream. (F-G2-01, F-G2-02)
- **SC-005**: For each of the six refusal paths in FR-008, the observed status is 403 and the body equals the recorded error text. Pass/fail per path. (F-G2-01, F-G2-04, F-G2-06, F-G2-08)
- **SC-006**: 7 of 7 refused-method operations are reported refused with "method <M> is refused". (F-G2-05)
- **SC-007**: 5 of 5 policy default checks in FR-010 pass. (F-G3-02, F-G3-03, F-G3-04, F-G3-10)
- **SC-008**: 3 of 3 approval outcomes are observed: approved → forwarded; denied → "this request was denied"; timeout → "waiting for approval in the Perimeter timed out". (F-G2-09)
- **SC-009**: 14 of 14 sensitive-query presets show only fingerprints in recorded facts, across valid, unknown and invalid requests. (F-G1-16, F-G4-06)
- **SC-010**: Malformed-preset checks: 6 of 6 definition classes in FR-006 are rejected at load. (F-G1-03, F-G1-08, F-G1-13, F-G1-14, F-G1-17, F-G1-18)
- **SC-011**: The vendor inventory report covers 180 of 180 presets with a locked source. Every URL-only source is checked against a stored copy whose checksum equals the lock. (F-G5-02, F-G5-05)
- **SC-012**: A run against a commit other than `f3cbf08` reports the mismatch. Pass/fail. (F-G7-02)
- **SC-013**: The match-only test reports an unknown request classified as a custom request. Pass/fail. (F-G2-07)

## Out of scope

- WebSocket operations (11 in 4 presets), MCP presets (18 with an MCP section, 160 catalog-only), and the 7 protocol-group presets. (F-G4-03, F-G4-04, F-G4-09)
- The full policy decision table: per-action and per-effect overrides, effect scopes, label lattices, saved rules. (F-G3-10)
- The policy and matcher changes in open PR #100, until it merges. (F-G7-04, F-G7-05, F-G7-06, F-G3-07, F-G3-08, F-G3-09)
- Using vendor specs as an oracle for read/write effects. (F-G5-06)
- What the client sees when no connection claims the target. (F-G2-11)
- Building, running or publishing the harness in this session; G8; G9.

## [NEEDS CLARIFICATION]

1. **Q-G1-1**: Should a GraphQL decode error on an earlier candidate refuse a request that a later candidate would match? (F-G1-01, F-G1-22)
2. **Q-G1-2**: Is rejecting a capture-pattern name that appears twice in one path documented behavior? (F-G1-03)
3. **Q-G1-3**: Is "unknown" intended for format-suffixed requests on ID-constrained routes, and which suffix wins when several match? (F-G1-11)
4. **Q-G1-4**: May an origin template label hold a capture with a literal prefix or suffix? (F-G1-13)
5. **Q-G1-5**: Which layer should reject a preset with empty effects: preset compilation or connection setup? (F-G1-18)
6. **Q-G1-6**: Is `graphql.field: "*"` (any number of top-level fields) intended, and should an undecodable document be refused even when no GraphQL candidate reaches the body check? (F-G1-22)
7. **Q-G3-1**: Do unknown requests require approval at every access level, or only at ask/allow? (F-G3-04)
8. **G8**: How does this harness overlap with Tinfoil's private tf-test suite? (Interview question; not researched.)
9. **G9**: License and publishing of the harness. (User decision; not researched.)
10. Does the harness need to run on the Windows host (Go 1.23.4, auto toolchain switch to 1.27.3), and has a Windows build of the matcher and policy packages been verified? (F-G6-01, F-G6-02, F-G6-05, F-G6-06)

## Traceability

| Item | Findings |
|---|---|
| FR-001 | F-G7-01, F-G7-02, F-G7-05, F-G7-06 |
| FR-002 | F-G4-02, F-G4-05, F-G4-09 |
| FR-003 | F-G1-21, F-G4-05 |
| FR-004 | F-G1-01, F-G1-02, F-G1-04, F-G1-05, F-G1-06, F-G1-07, F-G1-09, F-G1-10, F-G1-13, F-G1-22, F-G4-06 |
| FR-005 | F-G1-11, F-G1-12, F-G1-20 |
| FR-006 | F-G1-03, F-G1-08, F-G1-13, F-G1-14, F-G1-17, F-G1-18 |
| FR-007 | F-G1-16, F-G4-06 |
| FR-008 | F-G2-01, F-G2-02, F-G2-04, F-G2-06, F-G2-08 |
| FR-009 | F-G2-05, F-G4-05 |
| FR-010 | F-G3-02, F-G3-03, F-G3-04, F-G3-10 |
| FR-011 | F-G2-09 |
| FR-012 | F-G2-07 |
| FR-013 | F-G2-02, F-G2-12 |
| FR-014 | F-G5-02, F-G5-04, F-G5-05, F-G5-07 |
| FR-015 | F-G5-06 |
| FR-016 | F-G1-01…F-G1-22, F-G2-01…F-G2-13 |
| FR-017 | F-G1-01, F-G1-03, F-G1-11, F-G1-13, F-G1-18, F-G1-22, F-G3-04 |
| SC-001 | F-G4-02 |
| SC-002 | F-G4-05, F-G1-21 |
| SC-003 | F-G4-06, F-G1-01…F-G1-22 |
| SC-004 | F-G2-01, F-G2-02 |
| SC-005 | F-G2-01, F-G2-04, F-G2-06, F-G2-08 |
| SC-006 | F-G2-05 |
| SC-007 | F-G3-02, F-G3-03, F-G3-04, F-G3-10 |
| SC-008 | F-G2-09 |
| SC-009 | F-G1-16, F-G4-06 |
| SC-010 | F-G1-03, F-G1-08, F-G1-13, F-G1-14, F-G1-17, F-G1-18 |
| SC-011 | F-G5-02, F-G5-05 |
| SC-012 | F-G7-02 |
| SC-013 | F-G2-07 |
