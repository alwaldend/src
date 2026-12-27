# DNS declarations in this repository

Canonical DNS declarations remain in each owner's `dns/dnsconfig.json`. Read the
[DNS README](../../../../../infra/dns/README.md) for linting, owner-local
Terraform roots, and the cutover procedure. The shared
[`dns_records` Terraform module](../../../../../projects/tf_modules/dns_records/README.md)
owns the schema, normalization, and provider resource mapping.

## Declare and package records

1. Read the owner's existing declarations and Terraform stage before editing.
2. Keep records in the owning source file. Each logical record key may contain
   multiple supported type members (`A`, `AAAA`, `CNAME`, `NS`, `MX`, `TXT`)
   and a `dsp` list selecting `global`, `dc1`, or `all`. Follow the shared
   module's schema; Cloudflare records remain unproxied.
3. Prefer a component-owned `dns/` Terraform root with separate state. Use
   the [DNS package helpers](../../../../../infra/dns/terraform/README.md).
   `infra_terraform_dns` packages the local `:dnsconfig` and shared module.
   `infra_terraform_dns_config` selects the component AppRole, backend and
   DNS credentials independently of VM provisioning. For existing combined
   roots, scope migration separately. Moving source alone leaves state in
   its original root.
4. Run the offline checks:

   ```sh
   bazel run //infra/dns:lint
   bazel test //infra/dns:config_test
   ```

The linter discovers raw `dnsconfig.json` files in the current workspace at
runtime, including nested project workspaces, and prints the declarations as
a table. There is no central source registry to update. `config_test` runs
the offline linter unit suite and checks every current checkout declaration;
run `:lint` to inspect the declaration table.

Follow the [DNS ownership rules](../../../../../infra/dns/README.md#inspect-and-lint-declarations),
including the zone apex exceptions. Keep independent verification records
with their owners. Resolve conflicts at the source and keep every declaration
in runtime discovery.

## Operational prerequisites and migration

Before a live operation, establish deployed AppRole and backend access.
Check the whole root's `dnsconfig.json` and the Terraform package. Each
`dsp` selects record views, and [`all` expands to both `global` and `dc1`](../../../../../projects/tf_modules/dns_records/normalize/main.tf).
An enabled root with even one `global` or `all` declaration needs Cloudflare
access. For `dc1` records, check that `infra_terraform_dns` includes RouterOS.

Compare those requirements with the credentials selected by
[`infra_dns`](../../../../../infra/al_config.bzl) in the owner's AL configuration.

- `global_records = True` selects the Cloudflare token. Enabled global records
  resolve the zone by name when the optional zone ID is empty, requiring
  zone-list and zone-read access.
- `dc1 = True` selects the RouterOS username and password. DNS and ingress
  share the configured RouterOS endpoint.

For example, [Harbor's records](../../../../../infra/harbor/dns/dnsconfig.json)
are all `dc1`, so its [AL configuration](../../../../../infra/harbor/BUILD.bazel)
can omit the Cloudflare token. Setting `global_records = False` tells AL
to omit Cloudflare credentials. Terraform still manages any enabled global records.
Resolve mismatches against the intended views before running the root.
Disabling record management alone leaves selected credential injection and
provider configuration in place.

Source implementation does not establish live adoption. Follow the DNS
README's [state transfer procedure](../../../../../infra/dns/README.md#transfer-from-service-state)
to freeze old writers and source revisions, review non-destructive removal
and import plans, and verify adoption before enabling writes. Preserve
independent endpoint recovery and rollback. Follow the
[live Terraform procedure](terraform.md#review-and-apply-interactively)
for plans, imports, applies and state operations within the user's exact scope.

## Scopes and landing sites

`dc1` selects site-local router records, `global` public Cloudflare records,
and `all` both views. Follow the owning component's ingress convention when a
service needs both local and public names. Public DNS reachability does not
remove an ingress service's authentication requirements.

For project landing names and targets, follow the DNS README and the project's
existing declarations. Keep apex and shared hosting records with their
declared owner instead of copying them into project files.

For a service with direct LAN access and shared ingress that uses public DNS,
declare three records in the service's `dnsconfig.json`.

| Name                          | `dsp`        | Type  | Destination              |
| ----------------------------- | ------------ | ----- | ------------------------ |
| `<service>.alwaldend.com`     | `["global"]` | CNAME | `ingress.alwaldend.com.` |
| `<service>.alwaldend.com`     | `["dc1"]`    | A     | Guest's private address  |
| `dc1.<service>.alwaldend.com` | `["global"]` | A     | Guest's private address  |

Public and LAN clients use the service hostname. Shared ingress uses the
`dc1.` hostname as its Traefik `target`, so it can resolve the guest's private
address through public DNS. Verify the upstream answer and the private route
from ingress. See the [ingress configuration](../../../../../infra/ingress/README.md)
and the [VictoriaMetrics records](../../../../../infra/victoria_metrics/dns/dnsconfig.json).
