## Decision

Use the shared Helm fullname and label helpers. The release and chart
name override are both `discovery`, so the Role and RoleBinding are named
`discovery`. Prefix each configured suffix with that full name and reuse
the resulting names as binding subjects. Keep permissions in ingress.
