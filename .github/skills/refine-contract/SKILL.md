---
name: refine-contract
description: 'Refine go-audible contract intent with the maintainer using concrete SDK caller scenarios. Use for unresolved behavior, narrowly scoped approvals and contract amendments without runtime changes.'
argument-hint: '<requirement IDs or connected workflow> | continue'
---

# Refine Contract

Read the [contract guide](../../../docs/contracts/README.md), inventory and
affected contracts. Follow [extract-contract](../extract-contract/SKILL.md)
when evidence is missing rather than asking the owner discoverable code facts.

1. Recover pending questions and prior decisions. Prefer ordinary caller
   workflows before rare edge cases, following dependencies across owners.
2. Present a concrete scenario, current behavior, meaningful alternatives,
   recommendation and exact scope. Distinguish protocol constraints from
   library choices and application policy. Do not invent a false binary choice.
3. Ask one focused decision at a time using the applicable interaction tools,
   then wait. Silence, deferral and approval of a different scenario are not
   approval. Do not reopen settled decisions without new evidence.
4. Record only the decision actually made: stable requirement ID, date,
   scope, rationale and supersession where relevant. A narrow approval is not
   approval of the entire document or authorization to change code.
5. Update reciprocal dependencies, acceptance cases and inventory status where
   affected. Validate documentation and commit logical documentation slices.
6. Summarize the recorded decision and continue to the next unresolved scenario
   unless the user pauses or the bounded review is complete.

Hand off an approved, bounded requirement set to
[align-contract](../align-contract/SKILL.md) only when implementation is
authorized. Skills guide work; they do not enforce behavior automatically.
