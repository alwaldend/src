## 1. Translation

- [x] 1.1 Supply bounded historical matches and test trusted context.
- [x] 1.2 Preserve localized author credits and explicit overrides.
- [x] 1.3 Prioritize risky speaker changes without losing fidelity checks.
- [x] 1.4 Recover displayed work without advancing unread checkpoints.
- [x] 1.5 Finish bounded workers on current approvals and samples.

## 2. Verification

- [x] 2.1 Update the CLI guide, skill and exercises.
- [x] 2.2 Verify failure cases, replay the previous run and test the integrated workflow.

## Verification

- Focused tests exposed missing history and author credits, repeated dialogue warnings, unrecoverable unconfirmed displays and waits past the last sample. The corresponding tests pass with the changes.
- Replayed 21 earlier approved pairs in a local copy. Both workers finished on complete samples and stayed available with a withheld confirmation. A header inherited its matching localized author. Recovery left the checkpoint untouched and the original display could be replayed.
- Of 444 speaker checks, 82 routine alternating turns became optional hints. All 101 other findings remained. Examples are heuristic and can still include common phrases.
- The translation tests and the skill’s offline configuration test passed. The latter checks configuration and staging only.
