## 1. DNS

- [x] 1.1 Verify the staging origin and apply the staging-only record change.
- [x] 1.2 Verify DNS and HTTPS after propagation.

On 2026-12-13 the local resolver and a public resolver returned the same
staging CNAME and current guest address. The final plan reported no changes.

## 2. Website ownership

- [x] 2.1 Separate apex routing from shared apex services in lint.
- [x] 2.2 Transfer five production and four staging bindings and check both roots.

From revision `24389c1f4` on 2026-12-13, the operator paused competing
applies. Repository workflow inspection found no direct scheduled applies
for these two roots. External schedules were outside that inspection.
The original nine website IDs matched in project state after import.
All 42 remaining bindings matched shared state. Both DNS plans were clean.
The separately retired Pages A and AAAA returned NXDOMAIN on both
authoritative servers. The apex and staging returned 200 and www returned 301.

- [x] Allow DNS consumers to select their own API writer login.

- [x] Document the production website routing and separate DC1 guest.

## Archive review

DNS lint separates address and alias conflicts from mail records across files.
The website DNS points www-staging at host1.yc.website-staging in all views.
