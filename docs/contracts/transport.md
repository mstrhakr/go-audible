# HTTP: Marketplaces And Request Transport

**Status:** Draft extraction; observed behavior, not owner approval.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own endpoint selection, HTTP client configuration and protocol request
authentication. Operation-specific payloads and error mappings have other owners.

## Ownership

The SDK chooses marketplace/profile routing and authenticates requests. Callers
choose supplied transports and endpoint overrides. Marketplace definitions
describe configured regions, not proof of working live service coverage.

## Requirements

### HTTP-001: Marketplace And Endpoint Selection

**Observed:** `Marketplace` exposes Amazon/Audible domains and an API endpoint.
`GetMarketplace` looks up predefined country codes. `SetAPIEndpoint` overrides
the API base; `SetMarketplace` updates a default base but preserves an explicit
override. Android authentication and activation retrieval have distinct routing;
an API override does not redirect every SDK request.

Evidence: [marketplace.go](../../marketplace.go),
[audible.go](../../audible.go), `SetMarketplace`, `SetAPIEndpoint`;
[device_profile.go](../../device_profile.go), `authEndpoint`;
[activation.go](../../activation.go), `fetchActivationBlob`.

**Open:** Valid custom marketplace values, override scope and validation,
and which live marketplace/profile combinations are supported.

### HTTP-002: Request And Transport Behavior

**Observed:** The default client has a 30-second timeout. `NewClientWithHTTP`
retains the supplied HTTP client. API requests refresh credentials and sign
method, path including query, and body. CDN downloads use a separate HTTP client
that shares only the configured transport, without inheriting the original
timeout, redirect callback or cookie jar. CDN requests set bearer auth and
attempt ADP signing. These are different request paths, not a single uniform
transport guarantee.

Evidence: [audible.go](../../audible.go), constructors;
[library.go](../../library.go), `doAPIRequest`;
[auth.go](../../auth.go), `signRequest`;
[download.go](../../download.go), `doDownloadRequest`.

**Open:** Redirect and credential-forwarding policy, nil custom clients,
which custom-client settings must carry over, body/resource limits, and
concurrent mutation of client configuration. No new transport policy approved.

## Dependencies

Depends on [CLIENT-002](client.md#client-002-refresh-and-persistence) for refresh
and [CRYPTO-001](crypto.md#crypto-001-random-inputs-and-request-signatures) for
signatures. Consumed by AUTH-001/002/003 in
[AUTH](authentication.md#dependencies), LIB-001/002 in
[LIB](library.md#dependencies), DL-001/002/003 in
[DL](downloads.md#dependencies), META-001 in
[META](metadata.md#dependencies), and ACT-001 in
[ACT](activation.md#dependencies). HTTP-002 supplies responses classified by
[ERR-001](errors.md#err-001-error-identity-and-scope).
REPO-001/002/003 in [REPO](repository.md#dependencies) consume HTTP requirements
for compatibility, guidance and verification.

## Acceptance Cases

Candidate cases:

- HTTP-001: Marketplace changes preserve an intentional override while default routing
  changes coherently.
- HTTP-002: An injected transport observes the documented request paths; custom-client
  behavior and cancellation follow an explicit rule for CDN requests too.
- HTTP-002: Query/body signing and accepted key formats interoperate with the expected
  protocol without exposing credentials to unintended destinations.

## Decisions

No HTTP requirement approved. Differences between request paths are evidence
for review, not endorsements or confirmed vulnerabilities.

## Verification

Evidence: [client/request tests](../../audible_additional_test.go),
`TestClientAPIEndpointOverride`, `TestNewClientWithHTTP`,
`TestDoAPIRequest`, `TestDoDownloadRequestErrors`;
[profile tests](../../device_profile_test.go). No tests executed for this
extraction; redirect behavior and live marketplace coverage are not established.
