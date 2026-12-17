# REPO: Compatibility And Delivery

**Status:** Draft extraction; observed behavior and proposals, not owner approval.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own library compatibility, published guidance and delivery evidence. This is
not a mandate to adopt go-template's application stack or release workflow.

## Ownership

The maintainer decides supported API/Go versions, compatibility and publication.
CI supplies bounded verification evidence. Consumers choose their SDK version;
application releases are separate from SDK releases.

## Requirements

### REPO-001: Compatibility Surface

**Observed:** The module declares Go 1.26.0. Exported functions, types, JSON
representations and observable behavior form different compatibility surfaces.
There is no API-diff gate in the inspected CI.

Evidence: [go.mod](../../go.mod), [package docs](../../doc.go),
[CI](../../.github/workflows/go-ci.yaml).

**Proposed:** Define a pre-1.0 breaking-change policy and a reviewed 1.0
baseline. Do not equate compatible hardening with a required minor bump.
Exact guarantees and enforcement remain to be decided.

### REPO-002: Documentation And Consumer Examples

**Observed:** README, package docs, registration guidance, examples and a
diagnostic tool expose overlapping guidance. They are not automatically
validated against contract requirements.

Evidence: [README](../../README.md), [doc.go](../../doc.go),
[Android guide](../../ANDROID_REGISTRATION.md),
[basic example](../../examples/basic/main.go),
[download example](../../examples/download/main.go),
[diagnostic tool](../../tools/library-downloadable-check/main.go).

**Open:** Which examples are normative, runnable-example validation, safe
defaults, and how to label configured versus live-tested support.

### REPO-003: Validation And Publication

**Observed:** CI tests the root package with coverage and race detection and
runs linting. Live integration tests require a build tag and credentials.
The tag-triggered release workflow publishes a GitHub release without running
tests in that workflow; publication alone does not establish readiness.

Evidence: [CI](../../.github/workflows/go-ci.yaml),
[release workflow](../../.github/workflows/release.yml),
[integration tests](../../integration_test.go).

**Open:** Required release checks, example/tool coverage, test platform matrix,
support policy, and immutable-version/public-module availability verification.

## Dependencies

REPO-001/002/003 consume the behavior/status definitions in
[CLIENT](client.md#dependencies), [LIB](library.md#dependencies),
[DL](downloads.md#dependencies), [AUTH](authentication.md#dependencies),
[HTTP](transport.md#dependencies), [ERR](errors.md#dependencies),
[META](metadata.md#dependencies), [ACT](activation.md#dependencies) and
[CRYPTO](crypto.md#dependencies). No product contract depends on a particular
CI provider. SDK consumers depend on published versions and guidance.

## Acceptance Cases

Candidate cases:

- REPO-001: An incompatible API or behavior change receives explicit compatibility review.
- REPO-002: Examples compile and illustrate the agreed error, persistence and cleanup rules.
- REPO-003: A release has traceable verification of the published revision and clearly
  distinguishes mock tests, live checks and unverified environments.

## Decisions

No REPO requirement approved. Current workflows are observations, not a proposed
requirement to retain them or authorization to change release automation.

## Verification

Source and workflow inspection only. No CI, live account, release or module
publication was exercised for this extraction. All behavior owners above are
drafts; this pass establishes neither 1.0 readiness nor whole-contract approval.
