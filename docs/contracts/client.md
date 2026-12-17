# CLIENT: Client Credentials

**Status:** Draft foundation; CLIENT-001 and CLIENT-002 contain narrowly
approved slices. The rest of the contract remains unapproved.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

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

**Approved slice (2026-12-03):** After `SetCredentials` returns, changes to
the supplied value do not change the client's credentials, and client updates
do not change the supplied value. A caller changes the client's credentials by
setting them again; `GetCredentials` supplies a snapshot of current state.
This specifies observable ownership, not a required implementation mechanism.

**Approved slice (2026-12-03):** Ordinary API and download operations for the
same account on one configured client are supported concurrently without
corrupting client state. This scenario assumes the caller does not change client
configuration during those operations. This slice alone does not decide
concurrent credential replacement or reconfiguration, exact refresh coordination,
cancellation interactions, or the behavior of externally supplied HTTP transports.

**Approved slice (2026-12-03):** If an operation starts for account A and the
caller replaces the client's credentials with account B's while it is in flight,
the operation may finish for A but must not silently switch to B. The caller can
cancel its context. This does not guarantee success, determine whether
replacement waits for earlier operations, or define unrelated reconfiguration.

**Approved slice (2026-12-03):** An application can use separate client
instances concurrently for separate accounts, with independent credential state.
The application owns credential storage, library merging and account selection.
This does not prevent credential replacement or rule out a future optional helper.

**Approved slice (2026-12-03):** Clearing credentials locally prevents new
authenticated operations from starting. An operation already started may
finish under its original account; callers may cancel their contexts. Clearing
locally is not remote device deregistration and cannot undo a request Audible
has already received.

**Current mismatch:** `SetCredentials` retains the supplied pointer, so the
input-independence guarantees do not currently hold. Concurrency support is
not yet verified, nor is the in-flight account-identity guarantee. These
approvals do not authorize a runtime change.

**Open:** What other concurrency and reconfiguration behaviors apply, including
marketplace changes? Must credential replacement wait for earlier operations?
What must a caller avoid mutating during a call? Other `nil` input behaviors
are not covered by these approvals.

### CLIENT-002: Refresh And Persistence

**Observed:** `RefreshAccessToken` checks expiry and updates client state;
API calls can invoke it. Credential JSON and file helpers are available.
`SaveCredentials` writes plaintext JSON and uses mode `0600` when creating a
file; this does not change an existing file's permissions. See
[client implementation](../../audible.go),
[request implementation](../../library.go), and
[credential file issue](https://github.com/mstrhakr/go-audible/issues/11).

**Approved slice (2026-12-03):** Callers can detect when client credential
state changes, including when a request refreshes an access token. The
application remains responsible for its own storage and when to persist.
Callers can detect pending newer credential state and retrieve the latest
snapshot; multiple changes may be coalesced rather than individually
notified. The notification mechanism is not specified by this decision.

**Approved slice (2026-12-03):** If the application saves and acknowledges
snapshot A after the client has changed to B, acknowledging A must not clear
the pending indication for B. This does not prescribe the acknowledgement
mechanism or guarantee persistence across a process crash.

**Approved slice (2026-12-03):** If saving an updated credential snapshot
fails, its state remains detectable as pending while the client is running,
unless newer state supersedes it. The application must not acknowledge an
unsuccessful save; the SDK cannot determine whether external storage succeeded.
This does not promise recovery after a process crash.

**Approved slice (2026-12-03):** Local credential clearing is detectable as
a pending no-credentials state. The application decides whether and how to
remove or replace its stored value. The SDK does not thereby delete application
data or remotely deregister the device.

**Approved slice (2026-12-03):** A refresh started before local credential
clearing must not restore credentials or replace the pending cleared state.
The earlier operation may still finish under CLIENT-001's original-account
rule; its exact error and cancellation behavior remain undecided.

**Approved slice (2026-12-03):** The application is responsible for ordering
or conditionally writing its own credential storage to prevent an older save
from overwriting a newer one. SDK change tracking must provide enough snapshot
and acknowledgement information to avoid losing the newer pending state; it
does not control the order of writes the SDK does not perform. An optional
SDK-managed persistence facility is not ruled out.

**Approved slice (2026-12-03):** A refresh started for earlier credentials
must not modify replacement credentials installed before that refresh completes.
This does not determine whether the earlier request completes, is canceled,
or returns an error.

**Approved slice (2026-12-03):** When two operations on the same client need
token refresh, cancellation of one operation must not by itself cancel the
other. The other may still fail because of its own context or a real refresh
or service error. This does not decide whether refresh requests are combined
or how individual refresh failures are reported.

**Approved slice (2026-12-03):** If overlapping refreshes for the same account
complete out of order, an older refresh result must not overwrite credentials
already installed by a newer refresh. Avoiding overlap is one possible approach,
not a prescribed mechanism. This does not assume refresh-token rotation or
decide how refresh failures are reported.

**Current gaps:** No credential-change notification is provided. A refresh
updates whichever credentials are current when its response is applied, so it
can modify replacement credentials. These approvals do not authorize a runtime
change.

**Open:** How are concurrent refreshes coordinated? Which changes trigger
notification, and what are the remaining acknowledgement, delivery, failure,
crash durability and concurrency guarantees? What file and error guarantees
apply across platforms? Refresh-token rotation semantics are not decided here.

## Dependencies

CLIENT-002 depends on
[AUTH-002](authentication.md#auth-002-matching-device-registration) for device
identity and [ERR-001](errors.md#err-001-error-identity-and-scope) for failures;
upstream token rotation and lifecycle guarantees remain to be established.
CLIENT-001 is consumed by AUTH-002/003 in
[AUTH](authentication.md#dependencies) and
[ACT-001](activation.md#act-001-retrieval-and-cache). CLIENT-002 is consumed by
[HTTP-002](transport.md#http-002-request-and-transport-behavior).
Both client requirements support [LIB-001](library.md#lib-001-library-retrieval)
and [DL-001](downloads.md#dl-001-license-information).
REPO-001/002/003 in [REPO](repository.md#dependencies) consume both requirements
for compatibility, documentation and verification. Applications choose storage
and account policy; the file helpers do not automatically use
[CRYPTO-002](crypto.md#crypto-002-encryption-and-wire-compatibility).

## Acceptance Cases

Approved scope, not yet verified:

- CLIENT-001: After setting credentials, a caller changes its original value
  and the client's credentials remain unchanged.
- CLIENT-001: A client update leaves the original supplied value unchanged,
  while a subsequent `GetCredentials` returns a snapshot of current state.
- CLIENT-001: Concurrent ordinary API and download operations on an otherwise
  unchanged configured client leave its state uncorrupted.
- CLIENT-001: An in-flight operation started for account A can finish for A
  after replacement with B, but cannot silently proceed as B.
- CLIENT-001: Separate clients for accounts A and B can be used concurrently
  without credential updates in one changing the other's credential state.
- CLIENT-001: After local credential clearing, new authenticated operations
  cannot start; an earlier operation may still finish for its original account.
- CLIENT-002: A caller can detect a credential update caused by a request and
  obtain the updated state for its own persistence policy.
- CLIENT-002: If credentials change twice before the caller persists them, it
  can detect pending newer state and retrieve the latest snapshot without
  requiring a separate notification for each intermediate change.
- CLIENT-002: If the caller saves and acknowledges A after B arrives, B remains
  detectable as pending.
- CLIENT-002: If a caller's save fails and it does not acknowledge the
  snapshot, pending state remains detectable while the client is running.
- CLIENT-002: Local clearing can be detected as a pending no-credentials state
  for the application to handle in its own storage.
- CLIENT-002: A refresh completing after local clearing cannot restore
  credentials or replace the pending cleared state.
- CLIENT-002: The caller can distinguish an older saved snapshot from a newer
  pending state and is responsible for preventing stale external writes.
- CLIENT-002: When a refresh for account A completes after account B's
  credentials are installed, account B's credentials remain unchanged by it.
- CLIENT-002: Canceling one of two operations needing refresh does not by itself
  cancel the other operation.
- CLIENT-002: An older refresh completing after a newer refresh has installed
  credentials does not overwrite that newer installed state.

Proposed for review, not yet approved:

- CLIENT-001/002: Concurrent credential changes follow a defined safety rule;
  refresh coordination and errors remain visible to callers as agreed.
- CLIENT-002: Credential persistence failures are reported according to the
  eventual storage and notification contracts.

## Decisions

On 2026-12-03 the owner approved the CLIENT-001 caller-visible ownership slice
above. The rationale is independent ownership of caller input and client state;
copying is a possible implementation, not a contractual mechanism. The owner
also approved support for concurrent ordinary API and download operations on
one unchanged configured client. The owner approved allowing callers to detect
credential changes, including access-token refresh, while retaining application
ownership of storage and persistence timing. The owner approved detecting
pending latest state with intermediate changes allowed to coalesce, and
preserving a newer pending change when an older saved snapshot is acknowledged.
The owner approved keeping an unacknowledged update detectable after a failed
save while the client is running, with newer state allowed to supersede it.
The owner approved detecting local clearing as pending no-credentials state,
without the SDK deleting application data or remotely deregistering the device.
The owner approved preventing a refresh started before clearing from restoring
credentials or replacing that pending cleared state.
The owner assigned ordering of application-owned credential writes to the
application, using SDK change tracking to avoid losing newer pending state.
The owner also approved protecting replacement credentials from an earlier
refresh, and allowing in-flight operations to finish for their original account
without switching accounts. For multiple accounts, the owner approved separate
concurrently usable clients with independent credentials, leaving storage,
merging and account selection to the application. The owner also approved
independent cancellation for two operations requiring refresh. Other concurrent
actions, waiting on replacement, other refresh coordination, notification details
and storage behavior remain open. The owner approved preventing an older
overlapping refresh from overwriting state installed by a newer refresh. The
owner approved local credential clearing blocking new authenticated operations
without requiring cancellation of already-started operations; this is separate
from remote deregistration.

## Verification

Evidence: [credential and refresh tests](../../audible_additional_test.go) and
[client tests](../../audible_test.go). They do not establish the entire
concurrency or persistence contract. The approved ownership slice is not
implemented, credential-change notification is absent and an earlier refresh
can affect replacement credentials. The fourteen approved slices are not verified.
The referenced tests do not establish two-way input independence, the approved
concurrent-use scenario, update notification, replacement protection or the
in-flight account-identity guarantee, safe acknowledgement of an older snapshot,
concurrent isolation across independently managed account clients, or the
approved independent-cancellation, local-clearing, failed-save and
clear-detection scenarios, protection against a refresh after clearing,
out-of-order refreshes, or snapshot and acknowledgement information sufficient
for caller-managed ordering.
No tests were run for this documentation decision.
