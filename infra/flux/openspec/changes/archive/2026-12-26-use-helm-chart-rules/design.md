## Decisions

Package Operator ingress with its library. Expose FluxInstance as sources
because Terraform installs it from a directory. Retain the existing filegroup
as the boundary for runtime and test data.
