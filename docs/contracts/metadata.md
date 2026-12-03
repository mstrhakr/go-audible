# META: Metadata And Formatting

**Status:** Draft extraction; observed behavior, not owner approval.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

## Purpose And Scope

Own chapter retrieval and formatting and the public date parser. Book
identifiers and eligibility remain LIB's responsibility.

## Ownership

The SDK interprets upstream metadata and provides format helpers; applications
choose enrichment sources, output files, timezone presentation and media tools.

## Requirements

### META-001: Chapters

**Observed:** `GetChapters` retrieves content metadata and extracts chapter
information. `GetDownloadInfo` can also return chapter metadata as part of its
result. `FormatChaptersFile` formats the supplied chapter list into timestamp
and title lines; it does not fetch metadata or create a file.

Evidence: [download.go](../../download.go), `GetChapters`,
`ContentMetadata`, `ChapterInfo`, `FormatChaptersFile`.

**Open:** Missing/invalid metadata, nested chapter handling, timing units,
title escaping and ordering; whether malformed embedded license metadata may
be ignored or must cause an error.

### META-002: Audible Dates

**Observed:** `ParseDate` trims whitespace and accepts RFC3339 timestamps,
including fractional seconds, and date-only values. Empty or unrecognized
values return an error.

Evidence: [library.go](../../library.go), `ParseDate`;
[date tests](../../audible_additional_test.go), `TestParseDate`.

**Open:** Whether these formats are the full supported set and what callers
may assume about date-only timezone interpretation.

## Dependencies

META-001 depends on [HTTP-002](transport.md#http-002-request-and-transport-behavior)
and [ERR-001](errors.md#err-001-error-identity-and-scope).
META-002 also consumes ERR-001's distinction between generic and stable errors.
META-001 is consumed by [DL-001](downloads.md#dl-001-license-information);
applications consume both helpers for their own output and display policies.
REPO-001/002/003 in [REPO](repository.md#dependencies) consume META requirements
for compatibility, guidance and verification.

## Acceptance Cases

Candidate cases:

- META-001: Chapter timing units and output order are clear for flat and nested input.
- META-001: Missing metadata has a defined result, distinguishable from request failure
  where required by the agreed contract.
- META-002: Date-only, fractional and offset timestamps parse predictably; invalid dates
  produce an error rather than an invented value.

## Decisions

No META requirement approved. Current chapter output is not a promise of
compatibility with every media server or chapter file consumer.

## Verification

Evidence: [metadata tests](../../audible_additional_test.go),
`TestGetChapters`, `TestFormatChaptersFile`, `TestParseDate`.
No tests executed here. Nested metadata and consumer interoperability are not
established by these references alone.
