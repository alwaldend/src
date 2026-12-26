## 1. Review and measurement

- [x] 1.1 Test and implement opt-in local repair review with safe fallback and fresh approval.
- [x] 1.2 Test and preserve original drafting measurements through repairs.
- [x] 1.3 Document and exercise source verification, concise review, bundled feedback and full-cycle metrics in the skill and book workflow.
- [x] 1.4 Validate command behavior, skill packaging and specifications.
- [x] 1.5 Support explicit reopening of unpublished approvals for late findings from the blind check.

## Verification

- Focused negative tests reproduced full replay after a single correction, loss of prior range timings, stale receipts after reverting a source, and incomplete coverage of the measurement window. Checked cancellation, partial drafts, changed titles, moved text, missing evidence and unresolved findings.
- Replayed 15 saved repairs in isolated workspaces against the prior manifest entries. Each command displayed exactly the changed blocks and immediate neighbors. The 141 changes in the saved drafts required 381 of 4,510 pairs. All 43 original timing records survived and no prior submission or approval remained active. This measures the local display behavior for the selected inputs.
- All 12 book test targets, both specification suites, skill validation, offline evaluation configuration, discovery and Buildifier passed. The offline checks exercise packaging and configuration.
- The live run held a rolling buffer of verified originals. Two missing stops in one 386-block chapter required six pairs in the revised display. All four original measurements survived the repair. Rechecked the entire pair independently. A later blind check exposed a missing correction path after approval. Reproduced the refusal, added an explicit reopening operation and verified four late requests through it. The last translator handoff also showed that an agent wait could miss a CLI correction, so the skill now directs readers to the CLI through final approval.
- Additional regressions cover interrupted restaging after publication, switching confirmed repairs back to a full read and recovering a damaged timing receipt. All three failed before correction and passed afterward.
- Reproduced concurrent approval withdrawal and source repair between receipt verification and pin replacement. Both now fail safely during publication. A separate regression verifies that a new glossary finding permits reopening without acknowledging it, while stale evidence and publication remain blocked.
