# LIB: Library Retrieval And Identifiers

**Status:** Draft foundation; LIB-001 and LIB-002 contain narrowly approved
slices. The rest of the contract remains unapproved.

**Baseline:** 2026-12-03, runtime `807beb3`; see the
[inventory](inventory.md#scope-and-evidence) for worktree and research scope.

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

All-pages retrieval currently overrides `WithPage` and `WithPageSize` to start
at page 1 with 50 items per page; other options are forwarded. `GetBook` uses
response groups rather than the pagination options. See `GetLibrary`,
`GetBook`, and `GetAllLibraryWithTotal` in the implementation.

**Approved slice (2026-12-03):** Consumers can distinguish a known gap between
the reported total and returned items from a result whose completeness cannot
be proven, while keeping returned items usable. A matching reported total does
not by itself prove Audible exposed every item. The application decides whether
to prune or otherwise act on the result.

This decision does not prescribe an API shape, require treating a gap as an
error, or establish that a reported gap proves specific items were omitted.
Audible response groups and filters can affect the count.

**Open:** Which option and cancellation behaviors should be stable guarantees?
What additional completeness evidence, if any, can the SDK provide?

### LIB-002: Pagination And Partial Results

**Observed:** All-pages retrieval continues after short pages, deduplicates
items with identifiers, retains items without identifiers, and can return
collected items with an error. Repeated pages without new items can cause an
error. A successful response is not proof that Audible exposed every item.
See [pagination implementation](../../library.go).

The current loop stops on an empty page or when its collected count reaches
the reported total, and guards repeated no-new-item pages and a maximum page
count. It preserves first-seen item order. These thresholds are implementation
observations, not approved compatibility promises.

**Approved slice (2026-12-03):** If a later page fails or the caller cancels,
all-library retrieval returns items already collected from successful pages
alongside an error, as a partial result. The application decides whether to
use or discard those items and how to update its own storage. This does not
define the error's exact identity, completion thresholds or handling of a
partially decoded failing page.

**Approved slice (2026-12-03):** All-library retrieval tolerates a transient
duplicate-only page that can be followed by new items. If repeated nonempty
pages persist without progress, retrieval stops with an error and previously
collected items rather than looping indefinitely or reporting completeness.
The exact repetition threshold is not fixed by this decision.

**Approved slice (2026-12-04):** A short nonempty page alone does not end
all-library retrieval. If no other applicable stopping condition is met,
retrieval continues to the next page. This does not decide the other stopping
conditions, establish that Audible returns later items, or verify implementation
compliance.

**Open:** Which termination, ordering, deduplication, and partial-result
behaviors should be stable promises? How should callers distinguish a
confirmed complete result from a best-effort result?

**Short-page evidence:** A historical Audplexus fix describes short nonempty
pages followed by later items, but the SDK regression uses synthetic responses.
No raw live page-by-page capture was found in the targeted investigation; the
claimed server-side filtering order remains unverified. Other public clients
schedule pages from a reported total rather than treating a short page as
terminal, but their code
does not establish that later items follow a short page or that the total is
accurate. See the
[source register](sources.md#public-client-comparison).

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
LIB-001/002 depend on HTTP-001/002 in
[HTTP](transport.md#dependencies). All three LIB requirements consume
[ERR-001](errors.md#err-001-error-identity-and-scope).
REPO-001/002/003 in [REPO](repository.md#dependencies) consume these requirements
for compatibility, guidance and verification. Applications own library policy;
no dependency on an Audplexus database or pruning rule is introduced.

## Acceptance Cases

Approved scope, not yet verified:

- LIB-001: A result reporting more items than returned exposes that known
  reported gap without making the returned items unusable.
- LIB-001: A matching or unavailable reported total is not represented as
  proof that the upstream library was fully exposed.
- LIB-002: If a later page fails or retrieval is canceled, items from earlier
  successful pages are returned together with an error.
- LIB-002: A transient duplicate-only page can be followed by new items;
  persistent no-progress repetition ends with an error and collected items.
- LIB-002: A short nonempty page alone does not end retrieval; if no other
  applicable stopping condition is met, retrieval continues to the next page.

Proposed for review, not yet approved:

- LIB-003: Each supported identifier survives the agreed JSON and retrieval flows.
- LIB-003: Metadata eligibility is distinguishable from a successful license request.

## Decisions

On 2026-12-03 the owner approved distinguishing a known reported gap from
uncertain completeness, while leaving returned items usable and pruning to
the application. The owner also approved returning previously collected items
with an error after a later page fails or cancellation occurs, and bounded
handling of persistent duplicate-only pages while allowing transient repeats.
API shape, exact error identity, handling of a failing page, repetition
threshold and identifier serialization remain open.

On 2026-12-04 the owner approved continuing after a short nonempty page when
no other applicable stopping condition is met. Other stopping conditions
remain undecided.

## Verification

Evidence: [library and pagination tests](../../audible_additional_test.go) and
[book tests](../../audible_test.go). Real Audible response behavior and all
identifier round trips are not established by these references. The approved
completeness slice has not been verified; the existing total enables callers
to detect a numeric gap but does not expose a distinct completeness status.
The approved partial-result slice is consistent with the inspected
`GetAllLibraryWithTotal` error paths, but has not been verified for all
approved cases. Existing tests reference transient and persistent repeated-page
scenarios, but no tests were run for these documentation decisions.
