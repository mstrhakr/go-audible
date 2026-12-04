# Contract Source Register

## Workflow Provenance

Inspected on 2026-12-03 without modifying either source repository:

- `compose_plugin`, local `dev` revision
  `9c2901bf866ad7fcb0069b06e15d00627719ecbc`: original extract-contract,
  refine-contract and align-contract skills and extraction template, read with
  `git show dev:.github/skills/...`. These files were absent from the checked-out
  `main` branch; branch absence was not evidence that the skills did not exist.
- `go-compose-manager-plus`, checked-out `main` revision
  `ac11fc8c91b05ae54459b9d438c691a7e59d23a1`: the three adapted skills and template.
  Its working tree was clean. The SDK adaptation follows this version's
  section/requirement format while retaining the original evidence-first workflow.
- `go-template`: the contract guide previously inspected informed the initial
  foundation. Its inspected checkout and current upstream `main` tree contained
  no contract skill files. The provisional SDK skills in `d34a523` were authored
  before the existing skills were located and are superseded by this adaptation.

Source files are identified by repository, revision and path rather than links
that might imply unpublished local commits are available on GitHub.
Reused workflow is not adoption of Compose policy, product approvals, inventory
counts, UI behavior or application-specific test/release infrastructure.

## SDK Extraction Baseline

See the [inventory](inventory.md#scope-and-evidence) for inspected SDK revision,
surfaces and gaps. Each owning contract links current implementation and named
test evidence; tests were not run merely to extract documentation.

No comprehensive history/issue/forum sweep was performed. Consult targeted
history when a requirement needs its rationale recovered, preserving revision
and source approval qualifications. Never commit raw responses containing
credentials, private customer data or license secrets.

## Library Pagination Evidence

Investigated 2026-12-03, scoped to the pending LIB-002 short-page question.
No live Audible request was made and no raw response capture was located in
the inspected sources.

- Audplexus commit
  [`deb6ff8149dd49e3ec1fb897381e0010ff26bc86`](https://github.com/mstrhakr/audplexus/commit/deb6ff8149dd49e3ec1fb897381e0010ff26bc86)
  describes observed missing library items and diagnoses short nonempty
  pages preceding later items, attributing them to filtering after paging.
  This is a historical maintainer diagnosis; the commit does not include
  page-by-page raw response evidence or establish the filtering mechanism.
- Audplexus commit
  [`e52bfe22429141fdfc2c67400c4c3c61b294750e`](https://github.com/mstrhakr/audplexus/commit/e52bfe22429141fdfc2c67400c4c3c61b294750e)
  reports a separate missing-title investigation and adds a comparison of
  minimal and full response groups. Its filtering explanation is a hypothesis
  to investigate, not proof of a universal Audible rule.
- Audplexus [issue 16](https://github.com/mstrhakr/audplexus/issues/16)
  contains user reports of missing titles; [issue 37](https://github.com/mstrhakr/audplexus/issues/37)
  reports legacy identifiers missing from a scan. Neither issue establishes
  that a short page was the cause of those reports.
- go-audible commit `7608620683be02c3a1330d0ee7aec3a8325761cc`
  changed the SDK's short-page stopping rule and added
  `TestGetAllLibraryContinuesAfterShortPagesAndDeduplicates`. The test uses
  synthetic `httptest` responses, not a recorded Audible exchange; it verifies
  SDK handling of that simulated scenario, not that Audible produces it.

The public issue titles were screened for library/pagination relevance;
issues 16 and 37 and the above commits were inspected in detail. This is not a
complete issue, history, marketplace or protocol survey. Evidence for empty
pages followed by later items, total accuracy, and the exact server-side
filtering order remains unverified. More reliable field evidence would consist
of privacy-reviewed per-page counts and query settings across representative
accounts, without credentials, book identifiers, titles or raw payloads.

## Public Client Comparison

Investigated 2026-12-03 using public source and selected issue discussions, not
authenticated requests. These clients target an unofficial, non-public API;
their source code shows what they send and how they interpret responses, not
an Audible compatibility guarantee.

### Provenance And Independence

- Python [Audible](https://github.com/mkb79/Audible/tree/430a404796796694da437ac1832e6c0cb81e68d6)
  and [audible-cli](https://github.com/mkb79/audible-cli/tree/274539eba80a63ddccb79a9ec4f59b2fe911e232)
  are one ecosystem: the CLI [depends on Audible](https://github.com/mkb79/audible-cli/blob/274539eba80a63ddccb79a9ec4f59b2fe911e232/pyproject.toml#L24-L27).
- C# [AudibleApi](https://github.com/rmcrackan/AudibleApi/tree/51b1e0465cfe171795d0c2c3feb43fa6bd79f013)
  explicitly [credits Python Audible and audible.cr as references](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/README.md#L12-L17).
  [Libation](https://github.com/rmcrackan/Libation/tree/678e2354af7e82686c41724658e7344dc0576ce3)
  uses an [AudibleApi package](https://github.com/rmcrackan/Libation/blob/678e2354af7e82686c41724658e7344dc0576ce3/Source/LibationFileManager/LibationFileManager.csproj#L7-L10);
  the inspected SDK revision is not asserted to be that package's exact source.
  go-audible's registration code also credits the Python implementation.
  Similar requests across these projects are therefore not independent
  discoveries, although the implementations and reports provide useful context.
- The separately maintained [jvatic downloader](https://github.com/jvatic/audible-downloader/blob/80bf161617ed95a85582e8712e9c78ee20754d72/audible/library.go#L104-L140)
  follows links in the Audible website's HTML library, not the mobile
  `/1.0/library` API. Its pagination cannot establish behavior for that API.

### Findings And Limits

- **Library requests and totals:** The Python CLI reads the `Total-Count`
  header and starts at page 1, calculating the number of pages from that
  count and the requested page size; it fetches remaining pages concurrently.
  [Source](https://github.com/mkb79/audible-cli/blob/274539eba80a63ddccb79a9ec4f59b2fe911e232/src/audible_cli/models.py#L651-L702).
  C# AudibleApi also starts at page 1 and schedules pages based on the
  header-derived count; it yields nonempty completed pages and does not
  stop scheduling solely because one page is short.
  [Source](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/AudibleApi/Api.Library.cs#L398-L505).
  Neither strategy demonstrates that a short page was actually followed by
  items, nor proves the count or page-size arithmetic is reliable.
- **Reported limits and anomalies:** A CLI maintainer
  [described a 1000-entry maximum](https://github.com/mkb79/audible-cli/issues/50#issuecomment-1010661010)
  after a user reported a library cut off at 1000. This supports investigating
  pagination but is not a controlled, current, marketplace-wide limit.
  An AudibleApi source comment
  [reports odd behavior around page 400](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/AudibleApi/Api.Library.cs#L466-L480);
  the comment provides no raw exchange or general explanation.
  A Libation user [reported a large missing date range](https://github.com/rmcrackan/Libation/issues/1289)
  and later [copied an existing database as a workaround](https://github.com/rmcrackan/Libation/issues/1289#issuecomment-3033919573).
  The cause was not established; neither report proves short-page termination,
  a fixed server cap, or a filtering order.
- **Authentication:** Python
  [registration](https://github.com/mkb79/Audible/blob/430a404796796694da437ac1832e6c0cb81e68d6/src/audible/register.py#L36-L70)
  and C# [registration](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/AudibleApi/Authorization/OAuth2.cs#L35-L93)
  use device metadata, an authorization code and verifier, and request bearer
  and device-related token types. Their refresh requests use the same
  source-token and requested-token fields:
  [Python](https://github.com/mkb79/Audible/blob/430a404796796694da437ac1832e6c0cb81e68d6/src/audible/auth.py#L43-L62),
  [C#](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/AudibleApi/Authorization/Authorize.cs#L116-L156).
  This supports the interoperability of those request shapes, subject to
  shared ancestry and device/marketplace variation; it does not establish
  exact token lifetimes or SDK concurrency guarantees.
- **Refresh ownership:** Python's authenticator
  [coordinates ordinary concurrent refreshes](https://github.com/mkb79/Audible/blob/430a404796796694da437ac1832e6c0cb81e68d6/src/audible/auth.py#L898-L942).
  This is client policy, not a server requirement, and does not by itself
  establish safe credential replacement, cancellation, or persistence semantics.
  Existing [CLIENT approvals](client.md#client-002-refresh-and-persistence)
  remain independently scoped.
- **Licenses and downloading:** Python CLI
  [requests a content license and handles denial and missing download URLs](https://github.com/mkb79/audible-cli/blob/274539eba80a63ddccb79a9ec4f59b2fe911e232/src/audible_cli/models.py#L366-L450);
  C# [requests a license and includes a legacy fallback](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/AudibleApi/Api.Download.cs#L132-L203)
  and [distinguishes denial](https://github.com/rmcrackan/AudibleApi/blob/51b1e0465cfe171795d0c2c3feb43fa6bd79f013/AudibleApi/Api.Download.cs#L301-L310).
  Request options and error/fallback policies differ. The Python downloader
  also [checks status, media type and downloaded size](https://github.com/mkb79/audible-cli/blob/274539eba80a63ddccb79a9ec4f59b2fe911e232/src/audible_cli/downloader.py#L185-L285),
  but those checks are client choices, not proof of universal server behavior.
  These observations are relevant to [DL-001 and DL-002](downloads.md),
  not approvals to copy fallback, retry or storage policy.

This targeted comparison is not exhaustive and does not establish official
protocol documentation, universal limits, total accuracy, termination safety,
or behavior across devices and markets. The owner subsequently approved a
narrow short-page behavior; see [LIB-002](library.md#lib-002-pagination-and-partial-results).
