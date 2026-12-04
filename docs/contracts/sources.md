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
