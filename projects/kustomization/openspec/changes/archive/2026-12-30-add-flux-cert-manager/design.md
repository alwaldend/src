## Decisions

Use the local upstream base. Rewrite the three Deployment images with Kustomize and guard the positional patch for the ACME HTTP-01 solver argument against upstream changes. Keep trust and issuer configuration with the consuming cluster.
