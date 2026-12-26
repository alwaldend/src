## Decisions

Keep the remote Helm deployment and service account OIDC flows separate. Show administrative access only inside the destination cluster.

## Risks

The hub account stays unprivileged locally. Only trusted releases may use the remote administrator identity.
