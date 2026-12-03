---
name: extract-contract
description: 'Inventory SDK contracts and recover intended behavior for go-audible. Use when enumerating contract candidates, extracting a contract, recovering specifications, defining invariants, reviewing completeness or updating coverage. Compare code, callers, tests, docs and historical evidence without treating implementation or another repository approval as standalone specification.'
argument-hint: 'inventory | extract <candidate ID or capability> | refresh <contract>'
---

# Recover Behavioral Contracts

## Scope And Authority

Adapted on 2026-12-03 from compose_plugin's workflow and its Go adaptation in
go-compose-manager-plus. See the [source register](../../../docs/contracts/sources.md)
for revisions. Preserve the evidence-first workflow, not Compose/Unraid policy,
UI concerns, inventory counts or application-specific validation commands.
Work in this repository unless additional scope is explicitly authorized.
Default to documentation-only research; extraction does not authorize runtime,
test, dependency or execution-policy changes.

Start with the [contract index](../../../docs/contracts/README.md),
[inventory](../../../docs/contracts/inventory.md),
[source register](../../../docs/contracts/sources.md) and
[contract template](./assets/contract-template.md).
The index owns status labels, format and ownership conventions.

Recover intended guarantees, not a transcription of code. Code, tests, docs,
merged PRs and historical statements are evidence, not individually authoritative.
Another repository's approvals do not automatically apply here.
Use [refine-contract](../refine-contract/SKILL.md) for owner decisions and
[align-contract](../align-contract/SKILL.md) for authorized compliance work.

## Protocol And Consumer Evidence

Separate documented Go/HTTP/cryptographic semantics from observed unofficial
Audible behavior and library policy. Prefer primary, revision-qualified evidence.
An upstream protocol example or mock fixture does not establish a universal
marketplace guarantee. Report evidence gaps instead of inventing normative
Audible specifications or treating another client implementation as authority.

Keep account merging, storage backends, queues, UI and file organization in
applications. Trace consumers when needed to understand relied-on guarantees,
not to convert Audplexus policy into a universal SDK requirement.

## Inventory Mode

1. Read current contracts and repository instructions. Record date, revision,
   dirty-file qualifications and scope examined.
2. Enumerate exported APIs, options, serialization, auth, request paths, streaming,
   callbacks, mutable state, persistence, examples, tools and delivery surfaces.
   Separate implemented surfaces from proposals.
3. Use docs, entry points, test names and provenance for breadth discovery,
   not exhaustive tracing of every candidate.
4. Give candidates stable IDs, bounded responsibilities, evidence pointers and
   status. Shared invariants have one owner; consumers reference that owner.
5. Record gaps, uncertain boundaries and split/merge provenance. Keep discovery,
   draft, approval and verification counts separate; explain denominator changes.
   If a rough discovery estimate is useful, label its date, rationale, broad
   range and low confidence separately from measured known-scope counts.

## Extraction Mode

1. Select one bounded capability, purpose, non-goals, dependencies and pending
   decisions. Recover shared semantics before caller variants; keep effects,
   targeting, options and orchestration distinct.
2. Trace the implementation and relevant readers, writers, acknowledgements,
   failures and cleanup. Inspect siblings when evidence points to the same
   invariant. Identify absent enforcement rather than implying it exists.
3. Compare tests, Go docs, README and examples without assuming tests encode
   desirable behavior. Include inputs/outputs, aliasing, nil/zero cases,
   partial results, cancellation, sensitive data and resource bounds.
4. Follow relevant history, issues and PR discussions using the source register.
   Prefer primary sources and fixed revisions; refresh relevant evidence instead
   of downloading everything. Paginate before claiming complete retrieval.
   Distinguish retrieval, screening, detailed inspection and verification.
5. Preserve source requirement IDs and approval qualifications in provenance.
   Report unavailable evidence without bypassing restrictions or silently
   substituting an older branch. Never record real credentials or license data.
6. Separate Observed, Documented intent, Proposed, Approved and Verified.
   Route consequential choices to refinement, one question at a time; do not
   ask for discoverable facts or resolve policy by copying implementation.
7. Use the template selectively: pre/postconditions, permitted/forbidden effects,
   failure/recovery, compatibility and resource bounds. For mutable/async state,
   enumerate readers, publishers, invalidators, acknowledgers and external
   owners; cover identity changes and deletion/recreation boundaries.
8. Give requirements stable SDK IDs, acceptance cases, enforcement evidence and
   gaps. Prefer outcome checks and deterministic interleavings over
   wrapper/source-string assertions.
9. Update the index, inventory and source register only where facts change.
   Stop at a reviewable draft; extraction is not whole-contract approval.

## Refresh And Handoff

Preserve IDs and material superseded wording. Compare new evidence and decisions
without weakening intent to fit code. Record access gaps and exact research scope.
Validate local links/anchors, Markdown/frontmatter, stable IDs, counts and
whitespace. No contract checker currently exists here; do not claim a template's
`make check-contracts` command is available.

Follow repository validation and commit rules. Documentation-only research
needs no SDK suite or live credentials. Missing-tool skips and historical tests
are not executed verification. Do not push without approval.
Keep raw research in session artifacts rather than large committed API dumps.
Skills guide work; they are not deterministic enforcement or implementation evidence.
