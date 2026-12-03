# <ID>: <Capability>

**Status:** Draft / awaiting owner review

**Baseline:** <date, revision, worktree qualifications and research scope>

## Purpose And Scope

<Observable purpose, boundaries, non-goals and related owners. Distinguish SDK
guarantees from upstream protocol observations and application policy.>

## Ownership

<One authoritative owner per shared guarantee; consumers reference it. Separate
observable guarantees from current mechanisms. For mutable/async state, name
readers, publishers, invalidators, acknowledgers, cleanup and external owners;
include credential/identity changes and deletion/recreation boundaries.>

## Requirements

### <ID>-001: <Independently Decidable Guarantee>

<Specific observable promise, inputs/outputs, pre/postconditions, permitted and
forbidden effects, error/recovery, compatibility and relevant resource bounds.>

**Approval:** Proposed. <Record exact approved scope/date only after a decision.>

**Source provenance:** <Source IDs, fixed revision or qualified local evidence;
another repository's approval is not SDK adoption.>

**Enforcement:** <Current mechanism or not implemented; evidence and gaps.>

<Preserve existing uppercase alphabetic owner prefixes and three-digit numbers.
No automated checker currently enforces this format here. Do not reuse IDs.>

## Dependencies

<Depends on and Consumed by, with reciprocal requirement references for real
dependencies. Label unextracted/unapproved dependencies instead of inventing
guarantees. Keep SDK effects separate from caller policy and orchestration.>

## Acceptance Cases

<Map observable normal, failure, forbidden-effect and concurrency/recovery
scenarios to requirement IDs. Include nil/zero inputs, partial results and
resource ownership where relevant. Do not invent unsupported guarantees.>

## Decisions

<Date, concrete scenario, exact owner decision/scope and rationale. Keep proposals,
approval, supersession, implementation mismatches and open questions distinct.
Neither passing tests nor a merged change approves a requirement.>

## Verification

<Actual checks, revision/environment, results, skips, access gaps and residual
limitations. Distinguish inspected tests from executed checks, mocks from live
Audible behavior, and configured marketplaces from verified coverage.
No implementation or compliance is implied by a draft or an approved scenario.>
