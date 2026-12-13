# Printer DNS

This DNS-only root manages the canonical [printer declaration](dnsconfig.json)
through the shared DNS module. Printer1 retains `printer1.dc1.alwaldend.com`,
its private IPv4 address, and both dc1 and global DNS views. Public resolution
does not provide a route to the printer. Records remain unproxied.

The `tf=dns` wrapper uses the printers AppRole and its `tf_backend/dns`
backend. It uses Cloudflare for public DNS and the same dedicated
[API writer login](../../mikrotik/accounts/README.md) as the firewall for DC1.
DNS management defaults to enabled to
preserve the existing records adopted through the completed
[state transfer](../docs/state-migration.md). Both views retain their original
provider identities.

Run offline formatting, pinned-provider schema validation and declaration checks:

```sh
bazel test //infra/printers/dns:tf_tests.fmt_test \
  //infra/printers/dns:tf_tests.validate_test //infra/dns:config_test
```

Operational targets use `//infra/printers/dns:tf.<operation>` and require explicit
live authority. Expected reconciliation after adoption is no DNS changes.
