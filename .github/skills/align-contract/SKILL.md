---
name: align-contract
description: 'Assess or implement go-audible alignment against explicitly approved contract requirements. Use for authorized contract fixes and regression tests; preserve unresolved semantics and separate compliance from unverified behavior.'
argument-hint: '<approved requirement IDs> [assess-only]'
---

# Align Contract

Start with the [contract guide](../../../docs/contracts/README.md), the approved
requirement subset, dependencies and current source. Loading this skill or
approving a requirement is not by itself authorization to edit runtime code.

1. Establish authorization, scope and source revision. If intent is unsettled,
   use [refine-contract](../refine-contract/SKILL.md) before changing behavior.
2. Classify each scoped requirement as compliant, mismatch, unresolved or not
   verified. Link evidence; do not equate missing tests with a proven defect.
3. Trace shared implementations and affected exported APIs, examples and
   consumers. Keep SDK mechanics separate from consumer policy.
4. When authorized, make minimal coherent changes and focused regression tests
   covering observable outcomes, failures and relevant edge cases. Do not
   silently alter unrelated compatibility or unapproved semantics.
5. Update affected Go docs, examples and contracts. Run the smallest relevant
   tests, escalating when required; use race tests for concurrency changes.
   State mock, platform, marketplace and live-service coverage limits.
6. Record exact verification scope, commands, environment and results. Claim
   fulfillment only for the verified subset, not the whole draft.
7. Commit logical slices. Do not publish, tag, or change application dependency
   pins without authorization; SDK and consumer releases are separate work.
