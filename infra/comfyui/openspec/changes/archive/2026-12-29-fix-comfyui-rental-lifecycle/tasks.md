## 1. ComfyUI rentals

- [x] 1.1 Test failed seed writes, retry and preservation of edits. Advance the worker release.
- [x] 1.2 Supply a component Vault command and remove the personal login from both evaluation targets.
- [x] 1.3 Verify the approved offer survives apply and certificate retries require no spare capacity.

## Verification

The worker test forced a partial write and verified a clean retry. Staging covered 18 profiles and 259 workflow placements. The network-disabled CPU smoke check reached 690 nodes and verified SSH. The local release inventory matched the manifest for 0.44.0-8. Both evaluation launchers built without personal login injection. The real Terraform CLI fixture kept offer 17 during renewal, selected 29 on replacement and made no search on release.
