## Decisions

Reuse the Operator-generated GitRepository for remote releases. Keep the hub Kustomization limited to reviewed platform resources and let the existing release supply the public CA.

## Risks

Writes to the sync root can change the management cluster. Review its full Kustomize inputs. The Git fetch uses anonymous HTTPS and a CA-only Secret, so no Git password is needed.
