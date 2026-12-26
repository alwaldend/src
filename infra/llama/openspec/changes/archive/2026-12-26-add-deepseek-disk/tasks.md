## 1. Rental storage

- [x] 1.1 Cover profile, direct repository and fallback selection in Terraform tests.
- [x] 1.2 Add the profile, scope disk sizing and document usage.
- [x] 1.3 Verify the mock rental tests and OpenSpec change.
- [x] 1.4 Scope the price increase and CPU expert offload to DeepSeek.
- [x] 1.5 Measure generation and CPU throttling on the same rental, tune expert placement, then verify the API and context.
- [x] 1.6 Reduce time to visible output on short and long requests, then recheck throughput and context.
- [x] 1.7 Disable the host prompt cache on DeepSeek and test compaction on the 262144-token rental.
- [x] 1.8 Diagram how the DeepSeek model uses the rental's disk, host RAM and GPU. Check both rendered themes.
- [x] 1.9 Distinguish Engram lookups, expert transfers and GPU working memory. Check the arrow directions and rendered labels.

## Current behavior at archive

deployment.json and model.tf apply DeepSeek storage, pricing and worker
arguments by profile or repository. Terraform fixtures cover both selectors.
