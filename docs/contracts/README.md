# Behavioral Contracts

These documents are the working source for go-audible's observable behavior
and ownership boundaries. They support review and testing; they do not replace
exported Go documentation or tests.

All contracts below are **drafts**; individually approved slices are identified
in their owning documents. Observations describe the implementation at the time
of writing, not necessarily approved guarantees. Open questions and proposed
acceptance cases are not promises. A passing test does not approve a contract,
and approval does not prove that the implementation satisfies it.

## Contract Map

| Contract | Owns | Status |
| --- | --- | --- |
| [CLIENT](client.md) | Client credential state, refresh and persistence boundaries | Draft; fourteen narrow slices approved |
| [LIB](library.md) | Library retrieval, pagination and book identifiers | Draft; completeness, partial-result, repeated-page and short-page slices approved |
| [DL](downloads.md) | License information and download writer lifecycle | Draft foundation |
| [AUTH](authentication.md) | Sign-in inputs, registration profiles and deregistration | Draft extraction |
| [HTTP](transport.md) | Marketplaces, endpoint routing and request transport | Draft extraction |
| [ERR](errors.md) | Error identity, denial reasons and sensitive diagnostics | Draft; one narrow slice approved |
| [META](metadata.md) | Chapter retrieval/formatting and date parsing | Draft extraction |
| [ACT](activation.md) | Activation retrieval, caching and extraction | Draft extraction |
| [CRYPTO](crypto.md) | Public crypto helpers and protocol encodings | Draft extraction |
| [REPO](repository.md) | Compatibility, examples and delivery evidence | Draft extraction |

The [discovery inventory](inventory.md) maps inspected surfaces, definition
priorities and remaining gaps. This is a first breadth pass, not an exhaustive
specification or a percentage estimate of completeness. All ten owners and
their 24 requirement IDs remain draft or partially approved; no whole-contract
approvals or fulfillment claims are made.

## Repository Skills

- [extract-contract](../../.github/skills/extract-contract/SKILL.md): evidence
  and ownership discovery without runtime changes.
- [refine-contract](../../.github/skills/refine-contract/SKILL.md): concrete
  caller scenarios and narrowly scoped owner decisions.
- [align-contract](../../.github/skills/align-contract/SKILL.md): assess or
  implement against approved requirements when authorized.

The skills adapt the existing compose_plugin workflow and its Go adaptation
in go-compose-manager-plus. The [source register](sources.md) records exact
revisions, paths and deviations. The
[extraction template](../../.github/skills/extract-contract/assets/contract-template.md)
provides a standard format without requiring every optional concern to become
a speculative guarantee.

## Format And Change Workflow

Each contract records purpose and scope, ownership, numbered requirements,
dependencies, acceptance cases, decisions and verification. Requirement IDs
are stable: do not silently reuse, remove, or change the meaning of an ID.
Give a shared guarantee one owner and link its consumers in both directions.
Only record actual dependencies; cross-repository consumers may link to the
specific SDK requirement without transferring ownership to the application.

When changing behavior, identify affected requirements and consumers. Resolve
unsettled intent with the maintainer rather than rewriting the contract to
match an incidental implementation. Update contracts, public Go documentation,
acceptance cases and tests together as appropriate.

Record owner decisions separately from observations, and record verification
with its scope, command, environment and gaps. Link to evidence without
claiming a test ran in this documentation change. There is currently no
automated contract or cross-link checker; review IDs and links when editing.
