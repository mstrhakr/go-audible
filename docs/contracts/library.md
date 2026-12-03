# LIB: Library Retrieval And Identifiers

**Status:** Draft foundation; no requirement or proposed case is approved.

## Purpose And Scope

Define retrieval, pagination, identifiers, and the meaning of library results.
Application-side account merging, persistence, and pruning are outside scope.

## Ownership

go-audible owns interpretation of Audible library responses and its exported
retrieval results. Callers decide how to use results, particularly before
making destructive changes based on potentially incomplete data. Audible
controls the upstream response.

## Requirements

### LIB-001: Library Retrieval

**Observed:** `GetLibrary` retrieves one page. `GetAllLibraryWithTotal` handles
pagination and returns the collected books, an API-reported total, and an
error. The total can exceed the number returned; zero does not distinguish an
unavailable total from an empty total. See
[library implementation](../../library.go).

**Open:** What completeness information should callers receive beyond the
reported total and error? Which options and cancellation guarantees apply to
the all-pages methods?

### LIB-002: Pagination And Partial Results

**Observed:** All-pages retrieval continues after short pages, deduplicates
items with identifiers, retains items without identifiers, and can return
collected items with an error. Repeated pages without new items can cause an
error. A successful response is not proof that Audible exposed every item.
See [pagination implementation](../../library.go).

**Open:** Which termination, ordering, deduplication, and partial-result
behaviors should be stable promises? How should callers distinguish a
confirmed complete result from a best-effort result?

### LIB-003: Book Identifiers And Eligibility

**Observed:** `BestID` chooses an available identifier; `Downloadable` uses
metadata hints. `CanDownload` may request license information but does not
probe the content URL. See [book and client implementation](../../library.go).

**Open:** What identifier formats and JSON round trips must be supported?
What may callers infer from either eligibility check?

## Dependencies

Depends on [CLIENT-001](client.md#client-001-credential-state-and-ownership)
and [CLIENT-002](client.md#client-002-refresh-and-persistence) for client
credentials and refresh. [LIB-003](#lib-003-book-identifiers-and-eligibility)
uses [DL-001](downloads.md#dl-001-license-information) for license information.
Applications consume these results for their own library policies.

## Acceptance Cases

Proposed for review, not yet approved:

- A short or duplicate-only page does not silently discard later results.
- A page error or cancellation exposes any partial results according to the
  agreed contract, without presenting them as confirmed complete.
- Each supported identifier survives the agreed JSON and retrieval flows.
- Metadata eligibility is distinguishable from a successful license request.

## Decisions

No library-specific owner decisions recorded. Completeness representation and
identifier serialization remain open.

## Verification

Evidence: [library and pagination tests](../../audible_additional_test.go) and
[book tests](../../audible_test.go). Real Audible response behavior and all
identifier round trips are not established by these references. No tests were
run as evidence for this draft.
