## 1. DNS ownership

- [x] 1.1 Test distinct apex TXT ownership and reject conflicts in overlapping views.
- [x] 1.2 Verify DNS retains only GlobalSign in both views and document the partial transfer.

The new linter cases failed under the old rule and passed with the updated
ownership checks.
The mocked root rejected the combined inventory in the ownership test.
After the split it retained just the two GlobalSign addresses. The
rendered transfer instructions scope removal to the 40 mail bindings.

## 2. Live transfer on 2026-12-27

- [x] 2.1 Verify the source retains both GlobalSign bindings after transferring mail.

The previous DNS root released only the 40 reviewed mail addresses.
Both GlobalSign provider IDs stayed in the original state. See the
[Email deployment receipt](../../../../../email/openspec/changes/archive/2026-12-27-move-email-dns/tasks.md#2-live-transfer-on-2026-12-27)
for the writer audit and inventory comparison.
