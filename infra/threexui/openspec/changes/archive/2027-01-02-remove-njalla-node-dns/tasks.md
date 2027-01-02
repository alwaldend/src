## 1. Retire the Njalla node

- [x] 1.1 Remove the address pair and verify all other declarations are unchanged.
- [x] 1.2 Remove the node module and registration from Terraform, Ansible and documentation.
- [x] 1.3 Verify the DNS plan for both views.
- [x] 1.4 Forget the decommissioned node and registration in state and remove its provider.
- [x] 1.5 Apply the DNS removal and verify both views.

## Verification

Comparing the JSON with the original minus the Njalla key preserved every other
record. DNS lint and configuration tests passed. The DNS plan showed only four
deletions, one A and one AAAA record per view.

After confirmation that the node was gone, the state dry run selected only
the Njalla module and its registration. Terraform removed 21 entries. A fresh
listing showed only yc1 and shared panel settings. State removal does not
delete a remote panel entry.

The DNS apply deleted both address types from Cloudflare and MikroTik.
The follow-up plan reported no changes.
