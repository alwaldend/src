## Decisions

Reuse the workload backend and the Flux AppRole. Pass the OIDC token as an ephemeral sensitive input used only in the provider configuration. Read the API name from the same DNS inventory as cluster setup.

Stage the existing overlay and base as a directory tree so Kustomize retains its load restrictions. Use the provider's priority groups to order the resources. The operator owns no Git sync until a FluxInstance is supplied separately.

## Verification

Test the actual renderer offline with Kubernetes writes intercepted. Check the resource groups, deployment readiness setting and image, and keep validation independent of backend access.
