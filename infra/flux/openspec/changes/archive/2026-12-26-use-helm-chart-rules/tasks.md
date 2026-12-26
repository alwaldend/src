## 1. Flux charts

- [x] 1.1 Migrate both charts and verify the archive and directory renders.
- [x] 1.2 Check the workload root's offline inputs.

## Evidence

Helm lint and the Operator ingress test passed. The archive matched
`7e6460bd1` byte for byte. With two release names, Helm rendered the same
eight ingress resources and one FluxInstance per release as before.
Terraform runtime and test runfiles contained the two archives, both
metadata files and the instance sources. Offline format, validation and
Terraform tests passed.
