# Project Guidelines

- Read the affected [behavioral contracts](../docs/contracts/README.md) before
  changing SDK behavior. Keep observations, proposals, owner decisions and
  executed verification distinct.
- Use the repository-local extract-contract, refine-contract and align-contract
  skills for their respective phases. Extraction or approval alone does not
  authorize implementation changes.
- Keep Audible protocol behavior in this SDK and application policy in its
  consumers. Do not introduce Audplexus-specific persistence, queues or UI policy.
- Preserve exported API compatibility deliberately; do not silently turn a
  draft or an implementation accident into a supported guarantee.
- Run focused Go tests for behavior changes. Documentation-only work requires
  link, ID and whitespace validation, not live account access or new dependencies.
- Never include real credentials, signing keys, license payloads, or private
  customer data in documentation, examples, verification records or commits.
