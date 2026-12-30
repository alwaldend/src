## Decisions

Keep the ServiceAccount, Deployment and Service in the reusable base. Only the image comes from the Forgejo mirror. The Service forwards port 443 to an unprivileged listener on 8443. Keep probes internal.

Use an explicit IngressClass. Allow cluster-wide discovery of Nodes and IngressClasses. Limit Secret reads to namespaces with an explicit RoleBinding.
