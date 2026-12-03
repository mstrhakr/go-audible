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
