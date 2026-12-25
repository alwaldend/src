## Decisions

Use the public gateway's tunnel address and the DC1 host record. Reconcile
the control plane without rebooting. Keep discovery in a separate namespace
because Traefik watches Secrets and Flux stores Helm release data in Secrets.
Disable cluster lookups on future clients. Keep the existing NodePort path
until routing and credential rotation are configured.
