## Context

The retired dedicated cluster has no live Operator to migrate.

## Decisions

Keep the Operator CNAME, existing verified NodePort backend and Vault OIDC.
Use the public route from both views until another local route is designed.

## Risks

DC1 clients will require a client certificate. No new cluster is provisioned.
