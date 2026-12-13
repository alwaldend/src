# RouterOS API writers

The [Vault writer group](../../vault/tf/approles_dns.tf)
`src_infra_mikrotik_api_writer` lists the AppRoles allowed to configure router1.
This root resolves its direct member entities and maintains one RouterOS login,
generated password and Vault KV v2 credential per AppRole. All logins use one
RouterOS group with the same name as the Vault group.

## Permissions

**Membership grants router-wide configuration write access.** RouterOS
cannot limit this group to a project's DNS records or firewall rules. A
compromised member can change other projects' records and network access.
Review every membership change as a grant of router administration privileges.
Separate accounts allow individual revocation, rotation and attribution.

The group grants `read`, `write`, `api` and `rest-api`. Router1 requires both
API permissions for REST authentication. The group excludes user and group
administration, sensitive-value access and interactive login permissions.
See [RouterOS user policies](https://help.mikrotik.com/docs/spaces/ROS/pages/8978504/User).

## Add or remove a writer

1. Edit the direct AppRole entity IDs in the Vault group. Use service
   identities only. Nested groups do not provision accounts.
2. Review and apply `//infra/vault/tf:tf.plan` and `:tf.apply` to update membership.
3. Review `//infra/mikrotik/accounts:tf.plan`, then use the interactive
   `:tf.apply` in that package. Check the exact names before approving removals.
   Run the plan again to verify reconciliation.

Membership changes take effect on the router **only after the accounts apply**.
For revocation, complete both applies. The second removes the login and
soft-deletes the current credential. Removing Vault membership alone leaves
an existing login usable. If an account is compromised, verify revocation
immediately.

## Credentials

Each AppRole reads its own `username` and `password` at
`secrets/alwaldend.com/vault1/shared/read/approle/<approle>/mikrotik`
through the standard AppRole policy. Set `writer_approle` on
`infra_mikrotik`, `infra_dns` or `infra_terraform_dns_config` to select this
credential. The website keeps its existing `src_projects_alwaldend_com_dns`
login. Other logins use the AppRole name.

A normal apply preserves passwords. Deliberately replacing one
`random_password.writer["<approle>"]` rotates that login and its Vault
credential. Passwords remain in protected Terraform state and Vault.
The `tf=accounts` wrapper uses the MikroTik AppRole, its `tf_backend/accounts`
backend and the administrator credential under
`secrets/alwaldend.com/vault1/approles/src_infra_mikrotik/routeros_admin`.
Only the provisioner needs to manage users and groups.

## Offline validation

```sh
bazel test //infra/mikrotik/accounts:tf_tests.{fmt,validate,membership}_test
```

The membership test uses mock providers and excludes the operational backend.
