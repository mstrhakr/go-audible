---
name: extract-contract
description: 'Extract go-audible behavioral contracts from current SDK code, tests and documentation. Use for contract discovery, ownership mapping, evidence recovery and breadth-first contract drafting, without changing runtime behavior.'
argument-hint: '<SDK boundary or API> | breadth pass'
---

# Extract Contract

Start with the [contract guide](../../../docs/contracts/README.md) and its
inventory. It owns shared status, ownership and evidence conventions.
This skill adapts go-template's contract guide for a reusable Go library;
it is not a copied template skill.

1. Establish the source revision and worktree state. Inspect exported APIs,
   implementation, options, call sites, tests and public documentation.
   Search history or issues when a specific ambiguity needs that evidence.
2. Discover breadth first: separate independent behavioral owners rather than
   creating one contract per file or one giant contract for the whole library.
   Include success, failure, cancellation, sensitive data and caller duties.
3. Keep Audible protocol interpretation in the SDK. Application account
   merging, storage backends, UI, queues and file organization remain consumers'
   policy. An example is a consumer, not a new SDK requirement.
4. Record observations with exact source links and named test evidence.
   Label documented intent, proposals, unknowns and explicit decisions separately.
   Tests describe evidence, not automatic owner approval.
5. Give requirements stable IDs, one behavioral owner and reciprocal
   requirement-level dependency links. Preserve existing IDs. Record overlaps,
   uninspected boundaries and limitations instead of claiming completeness.
6. Add reviewable acceptance scenarios. Do not promise unsupported platforms,
   marketplaces, concurrency, retries or completeness based only on mocks.
7. Update the inventory and index. Prioritize which definitions to deepen
   separately from which implementation gaps to fix.
8. Validate links, anchors, unique IDs and whitespace. Record the scope and
   actual commands/results; do not claim tests were executed merely because
   they are linked. Do not use real credentials for documentation extraction.

Stop at a useful connected review checkpoint. Do not turn extraction into
runtime alignment, releases, an unrelated audit or blanket approval.
Use [refine-contract](../refine-contract/SKILL.md) for intent decisions and
[align-contract](../align-contract/SKILL.md) only for authorized alignment.
