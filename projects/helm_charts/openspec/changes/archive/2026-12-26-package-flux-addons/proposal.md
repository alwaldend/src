## Why

The two new shared charts still assemble archives by hand after the
default library moved to the repository Helm rules.

## What Changes

Package the privileged namespace and MetalLB layer 2 charts with
`al_helm_chart_package`. Use the default library as a chart dependency.

## Impact

Keep the existing target labels, Terraform inputs and rendered resources.
