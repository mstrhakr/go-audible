# ACT: Activation Bytes

**Status:** Draft extraction; observed behavior, not owner approval.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own activation-blob retrieval, caching and extraction helpers. Performing
decryption or invoking media tools is outside the SDK workflow.

## Ownership

The SDK obtains and interprets blobs. Callers own storage of returned sensitive
material and downstream use. Audible controls blob availability and format.

## Requirements

### ACT-001: Retrieval And Cache

**Observed:** `GetActivationBytes` returns a cached credential value when
available. Otherwise it fetches a signed marketplace license endpoint, extracts
the value and caches it in credentials. A cached result does not include the
raw blob returned by a fresh fetch.

Evidence: [activation.go](../../activation.go), `GetActivationBytes`,
`fetchActivationBlob`.

**Open:** Cache lifetime and invalidation, concurrent credential replacement,
supported device profiles, and endpoint-override expectations.

### ACT-002: Extraction Formats

**Observed:** `ExtractActivationBytes` checks error/format markers and extracts
an eight-character hex value from the fixed-layout tail.
`ExtractActivationBytesLegacy` is a separate heuristic search; retrieval does
not automatically fall back to it.

Evidence: [activation.go](../../activation.go), extraction helpers.

**Open:** Supported blob formats, validation strength, and whether heuristic
output should carry a distinct confidence or compatibility caveat.

## Dependencies

ACT-001 depends on [CLIENT-001](client.md#client-001-credential-state-and-ownership)
for cached state and [HTTP-001](transport.md#http-001-marketplace-and-endpoint-selection)
and [HTTP-002](transport.md#http-002-request-and-transport-behavior) for routing
and signed transport. ACT-001/002 consume
[ERR-001](errors.md#err-001-error-identity-and-scope) and
[ERR-002](errors.md#err-002-sensitive-diagnostics) for failure and exposure
conventions. Consumers are applications using returned activation material.
REPO-001/002/003 in [REPO](repository.md#dependencies) consume ACT requirements
for compatibility, guidance and verification.

## Acceptance Cases

Candidate cases:

- ACT-001: Cache hits and misses expose the documented value/raw-blob distinction.
- ACT-002: Invalid or rejected blobs produce a failure rather than an arbitrary value.
- ACT-002: Current and legacy formats have explicitly separate supported behavior.

## Decisions

No ACT requirement approved. Legacy extraction is not evidence that the remote
workflow supports all older blob formats.

## Verification

Evidence: [activation tests](../../audible_additional_test.go),
`TestGetActivationBytesCached`, `TestGetActivationBytesFetch`,
`TestExtractActivationBytesErrors`, `TestExtractActivationBytesLegacyHeuristic`.
No tests executed for this extraction; live retrieval/profile coverage remains open.
