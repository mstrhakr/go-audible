# DL: Licenses And Downloads

**Status:** Draft foundation; no requirement or proposed case is approved.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Define license retrieval, streaming, writer callbacks, cancellation and errors
at the SDK boundary. File naming, temporary-file cleanup, decryption, queues,
and retry policy chosen by an application are outside scope.

## Ownership

go-audible owns its Audible license requests and download lifecycle. The caller
supplies the writer and owns its destination and cleanup. Audible and its CDN
control remote availability and responses.

## Requirements

### DL-001: License Information

**Observed:** `GetDownloadInfo` requests license information, and
`DownloadBook` obtains its own information rather than accepting a previously
retrieved result. License responses and URLs can contain sensitive data. See
[download implementation](../../download.go) and the
[debug logging issue](https://github.com/mstrhakr/go-audible/issues/12).

The parser currently accepts several nested key/IV and URL representations,
tries voucher decryption when needed, and can synthesize a CDN URL when no
license URL is found. Voucher-decryption failure is not always returned as
an error. A returned URL does not establish a successful CDN transfer.

**Open:** Which missing fields or parse failures invalidate the result?
Error identity and sensitive diagnostic policy belong to ERR, not this parser.

### DL-002: Writer Lifecycle And Results

**Observed:** A download invokes `OnStart`, writes content and progress, and
calls `OnComplete` after a successful stream. The current implementation does
not detect a short write without an error, and the public download method
returns zero on an error even if bytes were written. See
[download implementation](../../download.go).

Current retries obtain a new license for a narrowly recognized textual CDN
assembly error, before invoking `OnStart`. This is not general network retry
or resume support. The interface does not close the destination for the caller.

**Open:** Define callback ordering, retries, byte counts on failure, short
writes, cleanup responsibility, and behavior when a callback fails.

### DL-003: Cancellation And Idle Timeout

**Observed:** A caller can supply a context and opt into an idle timeout.
The watchdog includes time waiting for a license or CDN response and resets
when content arrives. See [download implementation](../../download.go).

**Open:** Define cancellation and timeout error identity, callback behavior,
and the interaction between the watchdog and slow caller-supplied writers.

## Dependencies

Depends on [CLIENT-001](client.md#client-001-credential-state-and-ownership)
and [CLIENT-002](client.md#client-002-refresh-and-persistence) for client
credentials and refresh. [DL-001](#dl-001-license-information) is consumed by
[LIB-003](library.md#lib-003-book-identifiers-and-eligibility). Applications
consume the writer interface and own their destination lifecycle.
DL-001 depends on [META-001](metadata.md#meta-001-chapters) for chapter
representation and [CRYPTO-002](crypto.md#crypto-002-encryption-and-wire-compatibility)
for voucher handling. All three DL requirements depend on HTTP-001/002 in
[HTTP](transport.md#dependencies) and [ERR-001](errors.md#err-001-error-identity-and-scope);
DL-001 also consumes [ERR-002](errors.md#err-002-sensitive-diagnostics).
REPO-001/002/003 in [REPO](repository.md#dependencies) consume DL requirements
for compatibility, examples and verification.

## Acceptance Cases

Proposed for review, not yet approved:

- DL-001: Missing license fields and unsuccessful voucher parsing have explicit
  outcomes distinct from confirmed CDN availability.
- DL-002: Short writes and write errors cannot silently report a complete download;
  returned byte counts follow a defined rule.
- DL-002/003: Callback failures and cancellation follow an explicit lifecycle and leave
  cleanup responsibility clear.
- DL-003: An idle timeout is distinguishable from parent context cancellation under
  the agreed error contract.

## Decisions

No download-specific owner decisions recorded. Callback and byte-count
semantics, retry boundaries, and cleanup expectations remain open.

## Verification

Evidence: [download tests](../../audible_additional_test.go) and
[idle-timeout tests](../../download_idle_test.go). These do not establish all
writer and concurrency edge cases. No tests were run as evidence for this
draft; successful tests would not alone approve the contract.
