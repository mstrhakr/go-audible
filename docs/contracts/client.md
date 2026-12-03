# CLIENT: Client Credentials

**Status:** Draft foundation; no requirement or proposed case is approved.

## Purpose And Scope

Define credential state, refresh, persistence, and concurrency at the SDK
boundary. Authentication and registration flow details require separate
discovery. This contract does not prescribe an application's account database
or secret store.

## Ownership

go-audible owns its client state and credential APIs. Callers own their
credential storage, key management, and decisions about when to persist
updated credentials. The maintainer decides the supported concurrency and
compatibility guarantees.

## Requirements

### CLIENT-001: Credential State And Ownership

**Observed:** `GetCredentials` returns a copy; `SetCredentials` retains the
provided pointer. Credential fields include tokens and private key material.
See [client implementation](../../audible.go).

**Open:** Should setting credentials copy the input? Which operations can run
concurrently on one client, including replacing credentials or marketplace
configuration? What must a caller avoid mutating?

### CLIENT-002: Refresh And Persistence

**Observed:** `RefreshAccessToken` checks expiry and updates client state;
API calls can invoke it. Credential JSON and file helpers are available.
`SaveCredentials` writes plaintext JSON and uses mode `0600` when creating a
file; this does not change an existing file's permissions. See
[client implementation](../../audible.go),
[request implementation](../../library.go), and
[credential file issue](https://github.com/mstrhakr/go-audible/issues/11).

**Open:** How should concurrent refreshes and credential replacement interact?
How can callers know when state has changed and needs persistence? What file
and error guarantees should apply across platforms?

## Dependencies

Depends on upstream authentication and token behavior, whose contract remains
to be discovered. Consumed by [LIB-001](library.md#lib-001-library-retrieval)
and [DL-001](downloads.md#dl-001-license-information); both make authenticated
requests. Applications choose their own storage and account policy.

## Acceptance Cases

Proposed for review, not yet approved:

- Setting and retrieving credentials has an explicit, tested ownership rule.
- Concurrent requests and credential changes follow a defined safety rule;
  refresh errors remain visible to callers.
- Credential persistence failures are reported, and the caller can establish
  when it needs to save refreshed state.

## Decisions

No client-specific owner decisions recorded. Copying inputs, synchronization,
refresh notifications, and storage mechanisms remain open.

## Verification

Evidence: [credential and refresh tests](../../audible_additional_test.go) and
[client tests](../../audible_test.go). They do not establish the entire
concurrency or persistence contract. No tests were run as evidence for this
draft; verification and owner approval remain separate.
