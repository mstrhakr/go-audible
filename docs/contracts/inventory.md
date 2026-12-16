# Contract Discovery Inventory

## Scope And Evidence

First breadth extraction: 2026-12-03, based on runtime source revision
`807beb3` with documentation foundations in `88d75e3` and local workflow skills
initially in `d34a523`. Those provisional skills were replaced during this
worktree pass with adaptations of the established workflow; see
[source provenance](sources.md#workflow-provenance). No runtime files changed.

Ten provisional behavioral owners cover 24 requirement IDs: ten draft owner
documents, five partially approved requirements (CLIENT-001/002, LIB-001/002 and ERR-001), zero fully approved
requirements and zero requirements claimed as behaviorally verified by this
pass. This counts documents and review units, not completeness.

| Owner | Inspected surfaces | Evidence and definition gaps |
| --- | --- | --- |
| [CLIENT-001/002](client.md#requirements) | Client construction, credential get/set/JSON/files, expiry and refresh | Input independence, concurrent operations, account isolation, latest-state detection, acknowledgements, caller-managed save ordering, stale/out-of-order refresh protection, in-flight identity, independent cancellation and detectable clearing approved but not verified; other refresh coordination, replacement waiting, notification delivery and file semantics need decisions |
| [LIB-001/002/003](library.md#requirements) | Paged/all/single retrieval, options, identity classification, eligibility | Known-gap versus uncertain completeness, partial results, bounded repeated-page handling and continuing after short pages alone approved but not verified; representation, error identity, other termination and non-ASIN serialization need review |
| [DL-001/002/003](downloads.md#requirements) | License normalization/vouchers/URL fallback, streaming callbacks, narrow retries, idle cancellation | Malformed license outcomes, short writes/counts, cleanup/callback failures and writer blocking need deeper review |
| [AUTH-001/002/003](authentication.md#requirements) | PKCE URL, redirect parser, iPhone/Android registration, deregistration | Pending sign-in association, response validity and concurrent auth state need decisions |
| [HTTP-001/002](transport.md#requirements) | Marketplace helpers, overrides, signed API and CDN client construction | Per-path routing, redirect policy, supplied-client semantics, limits and supported regions need decisions |
| [ERR-001/002](errors.md#requirements) | Sentinels, API statuses, structured denials, raw diagnostics | Signed API 429 identity and access to retry timing approved but not verified; representation, other paths, taxonomy and safe diagnostics need decisions |
| [META-001/002](metadata.md#requirements) | Chapter endpoint/representation/formatter and date parser | Missing/nested metadata, units, formatting and timezone promises need refinement |
| [ACT-001/002](activation.md#requirements) | Cached/fresh activation, endpoint and two extraction helpers | Cache lifecycle, profile coverage and legacy heuristic guarantees need refinement |
| [CRYPTO-001/002](crypto.md#requirements) | Random inputs, RSA formats/signature, AES/PBKDF2/voucher and XXTEA helpers | Wire vectors, invalid inputs, compatibility and security-use guidance need refinement |
| [REPO-001/002/003](repository.md#requirements) | Go version, public guidance/examples/tool, CI and release workflows | Stable API baseline, required release evidence, consumer example coverage and support policy need decisions |

## Definition Priorities

These are priorities for **defining intent**, not a defect severity ranking or
authorization to implement fixes.

1. CLIENT, HTTP and AUTH together: who owns mutable state, what simultaneous
   requests/sign-ins mean, and where credentials may be sent.
2. DL and ERR: writer lifecycle, partial failure, cancellation, retry boundaries
   and safe machine-readable diagnostics.
3. LIB: what a successful fetch proves, identifiers and safe use of partial data.
4. META, ACT and CRYPTO: supported formats, missing/malformed data and distinction
   between protocol compatibility and security guarantees.
5. REPO: consolidate the reviewed promises into compatibility policy and release
   readiness evidence before declaring a stable API.

Existing security follow-ups are
[credential files](https://github.com/mstrhakr/go-audible/issues/11),
[diagnostics](https://github.com/mstrhakr/go-audible/issues/12), and
[encryption helpers](https://github.com/mstrhakr/go-audible/issues/10).
They remain implementation work, separate from contract definition.

## Discovery Limits

- Sources were inspected breadth first; this is not exhaustive path-by-path
  extraction, a security audit or an external protocol specification.
- Test functions are evidence pointers, not results of this pass. Mock server
  success does not prove real entitlement, profile or marketplace coverage.
- Examples and the diagnostic tool were identified as consumers; their complete
  CLI/output/file behavior has not been extracted into separate contracts.
- Historical rationale and issue/PR discussions were not comprehensively mined.
  Inspect them when concrete ambiguous behavior warrants that research.
- Detailed value validation, zero/nil input rules, aliasing of all exported
  structs/slices, size limits and platform behavior need deeper extraction.
- Some early review units remain broad, particularly LIB-003's identity and
  eligibility concerns. Split only when useful, retaining old-ID provenance
  rather than silently changing the meaning of an existing requirement.
- No consumer repository was modified or exhaustively traced. Consumer links
  can be added as requirements become specific; do not make one application's
  policies universal SDK promises.

## Verification Record

Executed on 2026-12-03 in the Linux development environment, against the new
documentation worktree based on `d34a523`:

- An ad hoc `python3` check validated 19 Markdown documents, ten owner documents,
  24 unique/prefixed requirement IDs, required sections and draft statuses,
  skill name/description frontmatter, and 203 local links including anchors.
- Reciprocal owner/consumer references were reviewed manually. This does not
  prove that every dependency has been discovered.
- `git -c core.whitespace=cr-at-eol diff --check` passed; `cr-at-eol`
  accommodates the README's existing CRLF format.

These are documentation/customization checks, not behavioral verification.
No Go tests, live accounts, native-platform checks or publication were run.
Future behavioral verification must record actual commands, environment, source
revision, results and remaining gaps separately from approval.
