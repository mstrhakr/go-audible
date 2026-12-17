# CRYPTO: Protocol And Cryptographic Helpers

**Status:** Draft extraction; observed behavior, not owner approval.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own public random-generation, signature and cryptographic helper behavior.
Protocol compatibility is distinct from general-purpose secure secret storage.

## Ownership

The SDK owns helper algorithms and input/output interpretation. Callers own
key management and suitable use. This document does not approve any helper
as a complete credential-storage scheme.

## Requirements

### CRYPTO-001: Random Inputs And Request Signatures

**Observed:** Public helpers generate PKCE verifiers/challenges, device serials
and random state. `SignRequest` accepts RSA private keys in PEM or base64 DER
form, parses PKCS1 or PKCS8, and signs the Audible method/path/date/body/token
representation using SHA256 and RSA PKCS1v15.

Evidence: [crypto.go](../../crypto.go), random and signing helpers;
[signing tests](../../signing_key_test.go).

**Open:** Stable encodings and key formats, invalid-input guarantees and
clock control. A random-state helper does not establish state validation in auth.

### CRYPTO-002: Encryption And Wire Compatibility

**Observed:** AES helpers use a 32-byte key, random IV and PKCS7-padded CBC,
with IV prepended and no authentication tag. `DeriveKey` exposes PBKDF2
parameters supplied by the caller. Voucher decryption uses device/account
inputs. XXTEA helpers require aligned data of at least two words and a 16-byte
key; metadata wrappers use the protocol key.

Evidence: [crypto.go](../../crypto.go), AES, derivation and voucher helpers;
[xxtea.go](../../xxtea.go);
[helper issue](https://github.com/mstrhakr/go-audible/issues/10).

**Open:** Intended security use, malformed-input behavior, interoperability
vectors versus round-trip tests, and whether authenticated storage helpers
belong here. No new encryption format or migration is authorized.

## Dependencies

CRYPTO-001 is consumed by AUTH-001/002 in
[AUTH](authentication.md#dependencies) and
[HTTP-002](transport.md#http-002-request-and-transport-behavior).
CRYPTO-002 is consumed by [DL-001](downloads.md#dl-001-license-information) for
voucher handling and AUTH-002 for Android registration context. It depends on
[ERR-001](errors.md#err-001-error-identity-and-scope) for exported input-error
identities. CLIENT-002's file helpers do not automatically use these ciphers.
REPO-001/002/003 in [REPO](repository.md#dependencies) consume CRYPTO requirements
for compatibility, guidance and verification.

## Acceptance Cases

Candidate cases:

- CRYPTO-001: Accepted signing formats yield signatures verifiable against the expected
  message; malformed or non-RSA keys fail.
- CRYPTO-002: Wire helpers have defined malformed-input outcomes and independent protocol
  vectors where available, not only self-round-trip evidence.
- CRYPTO-002: Documentation distinguishes protocol compatibility from authenticated storage
  and makes key/parameter responsibility explicit.

## Decisions

No CRYPTO requirement approved. Existing public helpers must be assessed for
compatibility before altering or deprecating them.

## Verification

Evidence: [crypto tests](../../crypto_test.go),
[signing tests](../../signing_key_test.go),
[XXTEA tests](../../xxtea_test.go), and
[voucher tests](../../audible_additional_test.go), `TestDecryptVoucher`.
No tests executed here. Round trips alone do not prove external interoperability
or security properties.
