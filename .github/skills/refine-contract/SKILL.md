---
name: refine-contract
description: 'Refine go-audible behavioral contracts with the owner. Use for scenarios, specification ambiguities, contract questions, narrow approvals and amendments. Separate proposals, source-repository decisions, SDK approvals and verification without runtime changes.'
argument-hint: '<requirement IDs or connected workflow> | continue'
---

# Refine Behavioral Contracts

## Scope And Authority

Adapted from compose_plugin and go-compose-manager-plus on 2026-12-03; provenance
is in the [source register](../../../docs/contracts/sources.md). This is
owner-guided specification refinement, not implementation or transcription.
Scenario approval does not approve a whole contract or authorize runtime,
test or dependency changes.

Start with the [contract index](../../../docs/contracts/README.md),
[inventory and definition priorities](../../../docs/contracts/inventory.md),
relevant contracts and the source register.
The index owns status and ownership conventions. Use
[extract-contract](../extract-contract/SKILL.md) for missing evidence rather
than repeating its research workflow.

## Procedure

1. Recover the pending question, prior answers, stable IDs and exact scope.
   Read relevant evidence and enough callers to establish what exists.
   Do not ask the owner for discoverable facts.
2. Select one consequential decision. Prefer connected ordinary workflows,
   then failures and detailed edge cases before alignment. Do not exhaust one
   feature recursively. Define shared SDK effects before caller variants;
   preserve real differences without generalizing caller-only approval.
3. Separate observations, historical intent, proposals, source approvals,
   SDK approvals and verification. Source decisions do not transfer
   automatically. Distinguish standard/protocol constraints from SDK policy
   and consumer responsibilities.
4. Present a concrete scenario, supported current behavior, meaningful options
   and a reasoned recommendation. State what changes and what stays undecided.
   Avoid leading language, false dichotomies and claims that tests prove intent.
5. Ask one focused question using the applicable interaction instructions,
   then stop and wait. Do not answer on the owner's behalf.
6. Interpret answers only within the stated scenario. Tentative intuition,
   concerns, added context, silence and deferral are not option approval.
   Incorporate changed framing and reoffer meaningful options for the same
   decision. Clarify before recording consequential ambiguity; do not simply
   endorse the owner's tentative suggestion.
7. Record settled decisions with stable SDK ID, date, exact scope, rationale
   and approval status. Preserve source IDs and material supersession as
   provenance. Shared guarantees have one owner with reciprocal consumer links.
   Update index, source register or inventory only as facts change.
8. Validate links/anchors, ID uniqueness, frontmatter, counts and whitespace.
   Documentation-only decisions need no SDK suite. Commit coherent validated
   changes per repository rules; preserve unrelated work and do not push
   without approval.
9. Keep review moving after recording a decision or answering a sidebar:
   summarize briefly and offer the next question, or reoffer the pending one.
   Stop without a question for an owner-requested pause/redirection, completed
   scope or an explicit blocker.

## Question Pattern

- **Scenario:** concrete caller state, action and relevant inputs.
- **Current/source behavior:** supported evidence, not assumed intent.
- **Decision:** meaningful options, recommendation and reasoning.
- **Boundary:** what remains unchanged or undecided.
- **Question:** one focused decision, then wait using the required interaction.

Do not reopen settled decisions merely because another caller uses them.
Revisit for conflicting evidence, owner request or a genuine uncovered boundary,
explicitly identifying the earlier approval.

## Handoff To Alignment

Before [align-contract](../align-contract/SKILL.md), identify the approved subset,
unresolved dependencies and required final edge-case review. Do not require the
entire inventory or imply broad drafts authorize implementation. Skills guide
behavior; tests and actual outcomes supply verification, not approval.
