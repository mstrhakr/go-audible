# ERR: Errors And Diagnostics

**Status:** Draft extraction; ERR-001 contains one narrowly approved slice.
The rest of the contract remains unapproved.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own error identity, structured denial interpretation, and diagnostic exposure.
Operations own when failure occurs; applications own presentation and retry policy.

## Ownership

The SDK exposes errors and controls its own diagnostics. Callers must not infer
stable machine-readable semantics from arbitrary error strings. This draft does
not yet define a universal error taxonomy or automatic retry policy.

## Requirements

### ERR-001: Error Identity And Scope

**Observed:** [errors.go](../../errors.go) exports sentinels. The API request
path maps 401, 404 and 429 to specific errors; other paths can return formatted
status/body errors instead. `LicenseDeniedError` includes structured reasons.
`HasReason` matches case-insensitively with empty-field wildcards, but two empty
fields do not match. Idle cancellation uses `ErrDownloadStalled`.

Evidence: [library.go](../../library.go), `doAPIRequest`;
[download.go](../../download.go), `LicenseDeniedError`,
`HasReason`, `DownloadBookWithOptions`.

**Approved slice (2026-12-16):** A readable HTTP 429 response on the shared
signed API request path produces a structured error exposing the available
`Retry-After` value. Callers can still identify it with
`errors.Is(err, ErrRateLimited)`. Direct comparison with `ErrRateLimited`
need not continue to work. A 429 does not trigger a new automatic SDK retry.
This enables consumers to implement their own pacing without requiring a
custom HTTP transport.

This decision covers signed library and license requests that use this path;
it does not extend 429 classification to authentication, token refresh, or
CDN requests. It does not decide the error's concrete API, parsing of missing
or malformed values, cooldown policy, or download-watchdog behavior.

**Implementation:** The signed API request path returns `*RateLimitError`,
whose `RetryAfter` field contains the unparsed header value. An absent value
is empty; malformed values are retained for the caller to validate. Its error
chain includes `ErrRateLimited`. This does not classify responses whose bodies
cannot be read, or decide any behavior for other request paths.

**Open:** Which errors are stable across operation paths, context error
preservation, retry classification, and what other HTTP status metadata needs
a structured public representation.

### ERR-002: Sensitive Diagnostics

**Observed:** `DEBUG_GO_AUDIBLE` enables raw license response and key-fragment
output. Some request failures include upstream response bodies. Returned error
strings and debug logs are therefore not established as safe to share.

Evidence: [download.go](../../download.go), debug helpers and
`GetDownloadInfo`; [auth.go](../../auth.go), non-200 responses;
[debug issue](https://github.com/mstrhakr/go-audible/issues/12).

**Open:** Redaction and safe diagnostic interface, retained upstream details,
and caller guidance. No permission to log secrets is implied.

## Dependencies

ERR-001 consumes response status handling from
[HTTP-002](transport.md#http-002-request-and-transport-behavior).
ERR-001 is consumed by AUTH-001/002/003 in
[AUTH](authentication.md#dependencies), CLIENT-002 in
[CLIENT](client.md#dependencies), LIB-001/002/003 in
[LIB](library.md#dependencies), DL-001/002/003 in
[DL](downloads.md#dependencies), META-001/002 in
[META](metadata.md#dependencies), ACT-001/002 in
[ACT](activation.md#dependencies), and CRYPTO-002 in
[CRYPTO](crypto.md#dependencies). ERR-002 is consumed by
[DL-001](downloads.md#dl-001-license-information) and
[ACT-001/002](activation.md#dependencies).
REPO-001/002/003 in [REPO](repository.md#dependencies) consume both ERR
requirements for compatibility, guidance and verification.

## Acceptance Cases

Candidate cases:

- ERR-001: Callers can distinguish agreed auth, rate-limit, denial and cancellation
  conditions without parsing human-facing messages.
- ERR-001: A readable signed API 429 preserves `Retry-After` through library,
  license and download errors, without automatically retrying the request.
- ERR-001: A wrapped denial retains its structured reasons and documented matching rule.
- ERR-002: Diagnostics have an explicit sensitive-data policy, tested without real secrets.

## Decisions

Only the ERR-001 429 slice above is approved; no whole ERR requirement is
approved. Existence of an exported sentinel does not prove every operation
emits it. Sensitive-output changes remain tracked separately.

## Verification

Evidence: [denial tests](../../download_internal_test.go),
`TestLicenseDeniedHasReason`, `TestParseLicenseDenialReasons`;
[status tests](../../audible_additional_test.go),
`TestDoAPIRequestStatusMapping`; [idle tests](../../download_idle_test.go).

On 2026-12-16, against `9946312` plus the implementation and test changes
introduced with this record, `go test ./...` and `go test -race ./.` passed
on Linux with Go 1.27.5. HTTP mocks cover the approved signed API 429 slice
through library, pagination, license and download calls, both standard header
forms, missing and malformed headers, 503 classification, cancellation and
absence of an automatic retry. No live Audible calls were made; behavior on
other paths, unreadable bodies and absence of secret leakage are not verified.
