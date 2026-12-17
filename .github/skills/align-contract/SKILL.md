---
name: align-contract
description: 'Align go-audible with explicitly approved SDK requirements. Use when authorized to assess compliance, implement alignment, fix confirmed deviations or add regressions. Trace shared owners and callers, preserve unapproved semantics and verify outcomes before claiming fulfillment.'
argument-hint: '<approved requirement IDs> [assess-only]'
---

# Align Implementation With Approved Contracts

## Scope And Entry Gate

Adapted from compose_plugin and go-compose-manager-plus on 2026-12-03; see the
[source register](../../../docs/contracts/sources.md). Read the
[contract index](../../../docs/contracts/README.md), relevant contracts,
[inventory](../../../docs/contracts/inventory.md) and repository instructions.
The index owns status and ownership conventions. Source-repository approvals
are not go-audible approvals.

Loading a skill, approving a scenario or requesting extraction/refinement does
not authorize implementation. Confirm mode and record revision, dirty-file
qualifications and requirement IDs:

- **Assess-only:** inspect/report compliance and gaps; no runtime/test changes.
- **Implementation:** requires explicit authorization for a bounded approved
  SDK requirement set. A clear request to align/fix those requirements supplies
  that authorization.

Never implement ambiguous draft intent or rewrite intent to fit code. Route
missing evidence to [extract-contract](../extract-contract/SKILL.md) and unsettled
policy to [refine-contract](../refine-contract/SKILL.md).

## Assess And Plan

1. State observable outcomes, prohibited effects, input/output shapes,
   failure/recovery, lifecycle/scope and intentional caller differences.
   Include dependency approval and evidence limits before claiming compliance.
2. Trace the authoritative owner and every relevant caller. Implement shared
   meaning once, separating effects from targeting/options/orchestration.
   For mutable/async state, enumerate readers, publishers, invalidators,
   acknowledgers, cleanup, external owners and deletion/recreation boundaries.
   Locks protect only participating paths; a fresh snapshot does not establish
   safety through the entire operation.
3. Classify requirements independently: already compliant, confirmed mismatch,
   unresolved intent or not yet verified, with supporting evidence. Missing
   tests do not alone prove a defect.
4. Separate confirmed defects from design concerns and residual limits. Inspect
   siblings only when evidence supports the same failure mode. Review ownership,
   maintainability, hot-path complexity, repeated I/O, resource bounds and races.
5. Choose the simplest complete correction at the shared boundary. Reuse prior
   art; do not add a facade over duplicated policy or speculative frameworks.
   Separate movement from behavior changes where practical.

## Implement And Verify When Authorized

1. Establish baseline behavior and outcome-focused regressions for approved
   scope. Exercise relevant callers and forbidden effects, not only new helpers.
   Prefer deterministic interleavings for refresh, cancellation, credential
   replacement, partial writes and state publication where applicable.
2. Preserve type safety, explicit errors and public compatibility. Stop for
   refinement rather than inventing additional lifecycle or destructive policy.
3. Run focused `go test` selectors while iterating and relevant race tests for
   concurrency changes. CI's root-package suite uses `go test -coverprofile=coverage.out ./.`
   and `go test -race ./.`; use `go test ./...` when examples/tools are affected.
   Live integration tests are opt-in and require separate authorization and
   protected credentials. Do not treat compilation or mocks as live coverage.
4. Recheck the end-to-end invariant across participants after fixes. A single
   passing wrapper does not verify its callers. Repair introduced failures;
   disclose baseline failures and residual external-service limits.
5. Update contracts, Go docs and examples with actual checks, revision/environment,
   results, skips and unverified gates. Do not promote whole-contract fulfillment
   from a partially approved or verified slice.
6. Commit coherent validated slices; preserve unrelated work. Do not amend,
   push, publish, tag or change consumer dependency pins without authorization.
   SDK and consumer releases remain separate work.

## Handoff

Report approved scope, per-requirement classifications, affected callers, executed
checks, skips/baselines, commits and uncertainty. Distinguish reproduced guarantees
from assumptions. If blocked by intent, return to focused refinement.
Skills guide work; tests and static checks supply evidence, not owner approval.
