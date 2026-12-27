## Context

Mail and GlobalSign verification currently share a DNS backend.

## Decisions

Use the standard Vault AppRole and DNS policy modules. The administrative
identity provisions the Email role. The Email role reads the existing
provider credentials and manages its own DNS state. Keep shared group
memberships unchanged.

## Risks / Trade-offs

A fresh state would propose creating existing records. Document the
transfer from DNS and test both views with mocked providers. Preserve
each record's key and check that GlobalSign stays with DNS.
