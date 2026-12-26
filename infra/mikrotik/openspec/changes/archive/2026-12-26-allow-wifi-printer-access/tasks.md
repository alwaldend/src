## 1. Configuration

- [x] 1.1 Add both global and local printer DNS views and verify the DNS linter accepts their ownership and view selection.
- [x] 1.2 Inline the guarded firewall lookup and retain named shared-credential wiring; verify pinned-provider schema validation and inspect the host-specific rule.
- [x] 1.3 Document operational prerequisites and Wi-Fi acceptance commands; verify documentation matches the actual targets and configuration.

## 2. Validation and Delivery

- [x] 2.1 Run owner formatting, schema validation, DNS validation, repository quality, semantic lint, and strict OpenSpec validation; record actual outcomes.
- [x] 2.2 Inspect live deployment prerequisites through the owning workflows and record deployment or the exact blocker; do not claim Wi-Fi acceptance without a client check.
- [x] 2.3 Under explicit live authorization, apply the scoped grants, global DNS, and firewall rule; verify converged plans, rule order, DNS, and actual Wi-Fi page access.

Publication and exact-candidate local review are tracked by the AL delivery
receipt and review record under ignored `out/printer-access/`, rather than a
checkbox committed before those operations finish. Deployment and Wi-Fi
acceptance are recorded in [verification.md](verification.md).

## Historical outcome

7e4ead1aa moved both DNS views and firewall rules to infra/printers with
dedicated credentials. move-printer1-infrastructure owns the replacement
contract.
