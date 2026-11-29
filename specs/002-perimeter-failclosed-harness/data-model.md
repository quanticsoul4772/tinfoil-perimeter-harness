# Data Model: Perimeter Fail-Closed Harness

Entities from spec.md Key Entities, with fields and validation drawn from the requirements.

## Expectation (oracle row)

| Field | Type | Rule |
|---|---|---|
| id | string | unique per row |
| finding_id | string | MUST exist in the research file: the oracle loader reads the research file's finding IDs and refuses a row whose ID is not among them (constitution I; FR-016) |
| preset | string | a shipped preset name, or `-` for preset-independent checks |
| operation_id | string | an operation in that preset, or `-` |
| case | enum | `conforming`, `violating`, `malformed`, `refusal_path`, `policy_default`, `approval`, `match_only`, `allowed_control`, `gate_state`, `inventory`, `effects`, `pin` |
| request | object | method, URL, headers, body; absent for `malformed`, `inventory`, `effects`, `pin` |
| expected_verdict | enum | see Verdict |
| expected_body | string | exact response text for end-to-end cases: the text quoted in the cited finding, or else copied from the source at f3cbf08 (SC-005) |
| body_source | string | finding ID or `file:line @ f3cbf08` for `expected_body` |
| open_question | string | Q-G1-1..6 or Q-G3-1 when the README and code disagree (FR-017); else empty |
| group | enum | `default` or `slow` (FR-011: approval timeout is `slow`) |

Oracle rules:

- Expectation rows are written from the research file's findings and the source at f3cbf08. They are
  never generated from, or edited to match, the Perimeter's observed output; changing a row requires a
  changed citation (constitution I).
- The expected presets and operations come from the shipped catalog at f3cbf08, extracted once and
  stored with the harness (`oracle/catalog-f3cbf08.json`). A run against another commit compares the
  checkout's catalog with this stored set and reports the differences (spec FR-001; decisions.md D-P5-03).

## Verdict

`matched_self`, `matched_other`, `unknown`, `refused`, `not_matched`, `rejected`, `forwarded`, `denied`,
`approval_required`, `custom_request`, `upstream_failed_502`, `listed`, `mismatch_reported`,
`fingerprint_only` / `raw_value_seen` (FR-007), `no_egress` / `egress_seen` (FR-019, SC-021),
`no_upstream_response` (unclaimed target, F-G2-11, D-P2-01), `not_run`.
`not_matched` is the expected verdict for FR-004's "not that operation" and "not covered": it passes when
the observed verdict is `matched_other`, `unknown` or `refused`, and fails on `matched_self`.
On a conforming case, `matched_other`, `refused` and `unknown` are failures unless the row carries an
`open_question` label (FR-003; decisions.md D-P3-01, D-P5-04). `not_run` is never a pass and carries a
`reason` (FR-011; research.md R-03, R-05, R-06; the 150-second timeout, decisions.md D-P5-06).

## Outcome

Each result has one outcome (decisions.md D-P7-04): `pass` (observed matches expected), `fail`,
`not_run` (with a `reason`), or `reported` (an open-question-labeled result that would otherwise fail;
FR-003, FR-017). The summary counts pass, fail, reported and not_run separately.

## Observation (end-to-end cases)

| Field | Type | Source |
|---|---|---|
| status | int | client response |
| body | string | client response; compared exactly with `expected_body` (SC-005) |
| upstream_contacted | bool | stub upstream log (FR-008, SC-004) |
| credential_at_upstream | bool | stub upstream saw the connection's synthetic credential value, as written or in base64, basic-auth, URL or hex form (FR-008, SC-004) |
| cause | enum | `matcher`, `policy`, `gate_state`, `capture`, `routing`, `approval`, `allowed` (FR-018) |

## Result record

One JSON Lines object per expectation run; schema in contracts/result-record.schema.json.
Required: the five FR-016 fields `preset`, `operation_id`, `finding_id`, `expected`, `observed`
(SC-017), plus `outcome`, `group` and `perimeter_commit`. Optional: `open_question`, `reason`
(required when `observed` is `not_run`), and `observation` (end-to-end cases only). No credential value
is ever written to a record (FR-019).

## Run

| Field | Rule |
|---|---|
| expectations_commit | `f3cbf08f2959782e496a37b97cda0b94497e4def` (F-G7-01) |
| perimeter_commit | commit of the Perimeter checkout under test; a difference is reported (FR-001, SC-012) |
| groups | `default` or `default+slow` |
| started, finished | run start and summary-written timestamps; SC-020 compares the difference with 30 minutes |
| cpu_count | CPUs visible to the run (SC-020) |
| catalog_differences | presets and operations in the checkout's catalog that differ from the stored f3cbf08 set (FR-001) |
| p01_not_run | count of operations with method or origin `*` recorded not run (SC-002) |
| counts | per finding ID: total, pass, fail, reported, not_run |
| inventory_presets | count of presets with HTTP operations and at least one locked source, comma-separated preset values split (FR-014, SC-011) |

## Vendor spec copy

| Field | Rule |
|---|---|
| preset, source | from the catalog's locked sources (F-G5-02) |
| locked_sha256 | from the lock |
| stored_sha256 | of the stored copy; differs → reported (D-P2-02, F-G5-05) |
| pinned_by | `commit` or `url` (F-G5-04, F-G5-05) |

## State transitions

Approval case: `held` → `denied` (403 "this request was denied") | `timed_out` after 2 minutes
(403 "waiting for approval in the Perimeter timed out") | `approved` → re-decided → `forwarded` when
allowed (F-G2-09).
