## 1. Implementation

- [x] 1.1 Verify the existing grants and defer the three absent NAS shares.
- [x] 1.2 Apply and recheck the Flux template grant in isolation.
- [x] 1.3 Remove the selector and review the remaining full plan.

## Verification

The NAS plan showed that the shares for llama, vllm and static_site
still needed creation. No NAS or storage changes were made. The scoped
Xen Orchestra apply updated only the Flux template grant from Talos
1.14.7 to 1.14.8. The Flux setup then created the VM from that template.

The original XCP-ng configuration passed its tests after removing the
temporary selector. The full plan still showed unrelated storage, ACL
and OIDC changes. Those changes were left unapplied.
