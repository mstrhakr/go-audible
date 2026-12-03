# AUTH: Authentication And Device Registration

**Status:** Draft extraction; observed behavior, not owner approval.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own sign-in preparation, redirect parsing, registration profiles and
deregistration. Refresh and persisted credential state belong to CLIENT.

## Ownership

The SDK constructs protocol requests and installs registration results.
The application owns browser interaction, association of a callback with a
user/session, and storage of pending registration inputs. Amazon decides
whether registration or revocation succeeds.

## Requirements

### AUTH-001: Sign-In Inputs And Redirect Parsing

**Observed:** `GetAuthURL` defaults to iPhone. `GetAuthURLForDevice` returns
the URL, verifier and device serial, and replaces the client's stored verifier
and serial. `HandleAuthRedirect` extracts the authorization-code query value;
it does not validate the redirect host or bind it to a pending login.

Evidence: [auth.go](../../auth.go), `GetAuthURLForDevice`, `HandleAuthRedirect`;
[auth tests](../../audible_test.go), `TestHandleAuthRedirect`,
`TestGetAuthURL`.

**Open:** Explicit versus client-stored pending state; concurrent sign-ins;
which callback validation is the caller's duty versus the SDK's.

### AUTH-002: Matching Device Registration

**Observed:** `Authenticate` accepts explicit verifier and serial, falling
back to client-stored values when omitted. The profile defaults to iPhone;
Android changes device identity, registration payload and auth routing.
Unknown profiles are rejected. Returned device information is preserved,
with profile/serial fallbacks for missing fields.

Evidence: [auth.go](../../auth.go), `Authenticate`;
[device_profile.go](../../device_profile.go);
[profile tests](../../device_profile_test.go),
`TestAndroidRegistrationAndReloadKeepTheDeviceProfile`.

**Open:** Detection of mismatched profile/verifier/serial, minimum valid
registration response, and failed-registration state preservation.

### AUTH-003: Deregistration

**Observed:** `DeregisterDevice` sends a request using current credentials
and clears local credentials after HTTP 200. It is not simply a local logout.
See [auth.go](../../auth.go), `DeregisterDevice`, and
[auth tests](../../audible_additional_test.go),
`TestDoRefreshTokenAndDeregisterDevice`.

**Open:** Refresh before deregistration, concurrent requests, and whether
local logout needs a separately documented workflow.

## Dependencies

Depends on [CRYPTO-001](crypto.md#crypto-001-random-inputs-and-request-signatures)
for PKCE and serial generation and
[CRYPTO-002](crypto.md#crypto-002-encryption-and-wire-compatibility) for Android
registration context,
[HTTP-001](transport.md#http-001-marketplace-and-endpoint-selection) and
[HTTP-002](transport.md#http-002-request-and-transport-behavior) for routing and
transport, [CLIENT-001](client.md#client-001-credential-state-and-ownership) for
installed state, and [ERR-001](errors.md#err-001-error-identity-and-scope) for
failure identity. AUTH-002 is consumed by CLIENT-002's refresh profile behavior.
REPO-001/002/003 in [REPO](repository.md#dependencies) consume AUTH requirements
for compatibility, guidance and verification.

## Acceptance Cases

Candidate cases, not approved guarantees:

- AUTH-001/002: Explicit registration inputs continue to identify the intended sign-in even
  if another URL was generated; decide separately whether fallback is supported.
- AUTH-002: Reloading credentials preserves the selected device behavior.
- AUTH-002/003: Failed registration or deregistration has a defined effect on local state.

## Decisions

No AUTH requirement approved. Existing iPhone defaults are observations, not
authorization to change defaults or to promise all profile/marketplace pairs.

## Verification

Mock evidence includes [auth_e2e_test.go](../../auth_e2e_test.go),
[auth_internal_test.go](../../auth_internal_test.go) and profile tests above.
No tests or live registration were executed for this extraction. Browser
session security and real-world profile coverage remain unverified here.
