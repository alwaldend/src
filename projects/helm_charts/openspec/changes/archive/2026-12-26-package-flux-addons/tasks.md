## 1. Package shared charts

- [x] 1.1 Migrate both chart targets and remove redundant archive mappings.
- [x] 1.2 Verify the packages, offline renders and Terraform inputs.

The rebased build failed to load the old archive declarations. The chart,
Helm rule, Terraform and Buildifier tests passed after migration. Both
charts, the bundled default library and the rendered manifests matched
the pre-rebase build at `ba9704c19` byte for byte. Verified the chart
and version inputs in the Terraform plan and apply packages.
