## 1. Reuse published charts

- [x] 1.1 Remove the unused downloader and expose both mirror inputs to Flux.
- [x] 1.2 Verify the packages and check the published archive digests.

Both Forgejo downloads matched the existing chart inventory digests.
The Flux workload plan and apply packages contain the matching inventories
and the native MetalLB values. No chart was republished.
