# Behavioral Contracts

These documents are the working source for go-audible's observable behavior
and ownership boundaries. They support review and testing; they do not replace
exported Go documentation or tests.

All contracts below are **drafts**. Observations describe the implementation
at the time of writing, not approved guarantees. Open questions and proposed
acceptance cases are not promises. A passing test does not approve a contract,
and approval does not prove that the implementation satisfies it.

## Contract Map

| Contract | Owns | Status |
| --- | --- | --- |
| [CLIENT](client.md) | Client credential state, refresh and persistence boundaries | Draft foundation |
| [LIB](library.md) | Library retrieval, pagination and book identifiers | Draft foundation |
| [DL](downloads.md) | License information and download writer lifecycle | Draft foundation |

Further discovery is needed for authentication and device registration,
marketplaces and request signing, shared errors and diagnostics, metadata and
activation bytes, security helpers, and compatibility and releases. These
topics are not necessarily missing features or separate future documents.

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
