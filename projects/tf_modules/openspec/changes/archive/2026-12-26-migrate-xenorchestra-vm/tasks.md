## 1. Module adoption

- [x] 1.1 Provide static lifecycle variants for first-boot keys, Talos seeds and destruction protection.
- [x] 1.2 Verify the packaged Terraform configuration offline.
- [x] 1.3 Revalidate against master after the module merges, before publication.

## Verification

After PR #393 merged at 3dd8b95fc, all ten VM roots passed offline checks.
Terraform mock runs verified the first-boot identity and template policies.
A forced replacement of the Download VM in a mock plan failed with
`Instance cannot be destroyed` as required.

The migration probe used Terraform 1.14.8 and the Bazel provider mirror. For
each VM definition, load the old configuration at 3dd8b95fc as an alternate
test module and mock every provider. Exclude real backends, credentials and
unrelated operations. Share a Terraform test state key between a mock apply
of the old module and a plan of the new one. Compare guest IDs, labels, CPU,
memory maximums, MACs and ordered disk names and sizes. All 13 configured
instances matched. The four dynamic floors and nine fixed allocations
matched their intended sizes. The Flux cluster ID stayed stable during
the move. No live plan or deployment ran.
