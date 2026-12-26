## Decisions

Let Talos own the binding. Keep namespace creation and release history with the future registry deployment. This avoids an additional Terraform stage and a second Kubernetes login.

## Risks

The identity can deploy cluster-wide. Changes to charts using it require the same review as cluster administration.
