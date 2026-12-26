# Offline verification

The new Terraform test failed before the namespace release existed.
`bazel test //infra/flux/tf:all //infra/flux/tf_setup:all` passed after the move.
The packaged plan and apply targets include both charts in the workload
root. The setup root no longer consumes the ingress inventory.

Rendering the packages with the Terraform values produced one retained
Namespace. Its name matched the Traefik DaemonSet, Service and admission
binding selector. Terraform orders Traefik after the namespace release.
No live install, migration or uninstall was performed.
