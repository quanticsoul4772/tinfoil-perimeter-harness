# Data model: 003 SDK coverage

Entities from spec.md Key Entities, with fields, rules and sources. Every record carries `group`, `outcome`,
`perimeter_commit` and the citation of its expectation (constitution I).

## Run

| Field | Rule |
|---|---|
| perimeter_commit, expectations_commit | expectations at f3cbf08; a mismatch is reported (constitution III) |
| command | `sdkcheck` or `sdkcheck-tinfoil` |
| build_list_differences | module, Perimeter version, run version, on-path yes/no (D-PL-06) |
| duration | from start to summary |

## Call table row (committed, generated, D-PL-07)

| Field | Rule |
|---|---|
| sdk_module, sdk_version | equals the pinned version (FR-020, SC-015) |
| endpoint | method and path, or the AWS operation name (F-S6-07, F-S6-09) |
| source | SDK source file:line of the call (constitution I) |
| sdk_method | the SDK method sending the request |
| preset | the preset the endpoint is matched against (one row per endpoint and preset) |
| match | `one`, `several` or `none` against the stored catalog (F-S6-02) |
| send | `full`, `sample` or `unmatched` (FR-005, FR-018) |

## SDK call result (records file)

| Field | Rule |
|---|---|
| group | `sdk` or `tinfoil-sdk` |
| sdk_module, sdk_version, sdk_method, source | from the call-table row (FR-007) |
| preset | preset of the connection |
| credential_variant | `unrecognized` or `placeholder` (FR-006) |
| connection_config | `shipped` or `test-supplied` (FR-017) |
| expected_operation, expected_effects | from the stored catalog (FR-003); empty when not judged |
| observed | operation ID from the gate's facts, or the error or refusal text |
| further_requests | integer ≥ 0 (FR-016) |
| outcome | `pass`, `fail`, `not_judged` (with reason), `not_run` (with reason) or `not_covered` (with reason: an operation with no SDK call, FR-002, or a preset with no v1 SDK package, FR-014; the SDK-call fields are then absent) |
| reason | required for `not_judged` and `not_run` |

Rules: only the first request of a call is judged (FR-016). An SDK call with `match: none` is `not_judged` with the
observed verdict (FR-005). A shipped-config result whose config serves none of the SDK's hosts is recorded next to the
test-supplied result (FR-017).

## Attestation refusal result

| Field | Rule |
|---|---|
| group | `attestation` |
| refusal | one of the 10 rows of F-S4-04 |
| expected_text | the refusal's fixed text up to its first format verb, or the stub's read error (F-S4-04, D-CK-01) |
| observed_text | the returned error's text |
| connection_instance | `none` or `returned` |
| outcome | `pass` only when observed_text contains expected_text and connection_instance is `none` (FR-008); `not_run` with the reason for the 4 refusals that need a verified document (FR-009) |

## MCP check result

| Field | Rule |
|---|---|
| group | `mcp` |
| preset | the MCP preset |
| check | `gating`, `token_placement`, `scope_selection` or `pinning` |
| case | for pinning: `unchanged`, `changed_tool`, `changed_instructions`, `no_pin` (FR-013) |
| expected, observed | action and effects (F-S5-05); token location (F-S5-02); exposed or not (F-S5-06); blocked result text (F-S5-04) |
| outcome | `pass`, `fail`, or `not_covered` with reason (tinfoil_websearch, D-SP-03) |

## Summary (per command)

Counts of pass, fail, not_judged, not_run and not_covered per group and per SDK or preset; the count of FR-021
not-run calls per SDK (SC-016); dials to addresses the run does not serve (SC-008); the SC-003 full and sample
checks per SDK; the SC-010 per-preset check; build-list differences; Perimeter commit and mismatch line.
