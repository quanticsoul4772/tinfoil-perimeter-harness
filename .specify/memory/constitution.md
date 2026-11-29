<!--
Sync Impact Report
- Version change: template → 1.0.0
- Modified principles: all five template slots filled (I. Evidence-Bound Expectations; II. Fail-Closed Is
  Observed, Not Assumed; III. Pinned and Drift-Aware; IV. Scoped v1; V. Plain Reporting)
- Added sections: Constraints; Development Workflow
- Removed sections: none
- Follow-up TODOs: none
- Sources: parallax elicit (2026-11-28) and parallax verify (supported, confidence 1.0) on this text
-->
# Perimeter Fail-Closed Harness Constitution

## Core Principles

### I. Evidence-Bound Expectations
Every expected verdict, status, body or effect the harness asserts MUST trace to a finding ID in
perimeter-harness-research.md or to a new citation (file:line @ f3cbf08, URL, or command plus output).
An expectation without a citation MUST NOT be added. Rationale: the harness is only as correct as its
oracle.

### II. Fail-Closed Is Observed, Not Assumed
A refusal test passes only on observable outcomes: the HTTP status and body, whether the upstream was
contacted, and whether a credential reached the upstream (F-G2-01, F-G2-02). The harness MUST assert
what the code at the pin does: unknown requests go to policy (F-G2-07, F-G3-04), and match-only
connections are not fail-closed (F-G2-07); these MUST be reported as such, not counted as fail-closed
passes.

### III. Pinned and Drift-Aware
Expectations are derived at commit f3cbf08 (F-G7-02). Every run MUST report the commit it was derived
from and MUST report a mismatch when run against another commit (spec-input FR-001). Changes in open
PR #100 (F-G7-04, F-G7-05, F-G7-06) are not expectations until re-derived.

### IV. Scoped v1
v1 covers HTTP and GraphQL matchers (F-G4-09) and the policy layer's fail-closed defaults only
(F-G3-10). Items outside that scope MUST NOT be added to v1 without a recorded decision.

### V. Plain Reporting
Results are stated as counts and pass/fail with the finding ID under test. No promotional or evaluative
language in any artifact.

## Constraints

The module toolchain requires Go 1.27.3 while the host has Go 1.23.4 (F-G6-01). The matcher, policy
package and slots have no cgo, build tags or OS-specific files (F-G6-03). License and publishing,
anything posted to GitHub, and overlap with Tinfoil's private tf-test are decided by the user only.

## Development Workflow

Every decision point is answered through parallax (decide for options, verify for claims, elicit for
preferences) and logged in decisions.md with phase, question, tool, options, scores, lead and result.
A decide lead under 10 points is re-run twice with reordered options; the majority winner stands.

## Governance

This constitution governs the harness's specification, plan and tasks. Amendments change this file with
a version bump (MAJOR for a principle removed or redefined, MINOR for a principle added, PATCH for
wording) and a decisions.md entry. Each phase's artifacts are checked against these principles before
the phase exits.

**Version**: 1.0.0 | **Ratified**: 2026-11-28 | **Last Amended**: 2026-11-28
