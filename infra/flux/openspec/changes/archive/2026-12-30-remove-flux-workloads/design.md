## Decisions

Retire only the workload root. The VM, Talos configuration, DNS, issuer record, Vault identities and external gateway belong to other roots. Keep their inputs and shared chart and image packages. The workload state must be empty before removing its configuration.

## Authorized cleanup exception

Helm retained six namespaces and 35 custom resource definitions. The user authorized a one-time kubectl cleanup on the Flux cluster. Verify the API, namespace identities, contents and custom resources before deletion. Delete only `cert-manager`, `flux-system`, `harbor`, `infra-ingress-traefik-discovery`, `metallb-system` and `traefik` and the retained Flux Operator, cert-manager and Traefik definitions. This includes one FluxReport and three Secrets. The Harbor cluster is separate.

Removing the release declarations and both charts reconciles source with that cleanup. No imperative step is required on future runs.

## Impact

The Operator URL has no backend. Harbor still trusts the reserved service account identity. Keep its namespace and account under administrator control when restoring discovery. No target cluster is modified.
