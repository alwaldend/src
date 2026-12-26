## 1. Verified cutover

- [x] 1.1 Verify local publication and the mirrored public site through download-owner evidence before changing DNS.
- [x] 1.2 Review and apply saved plans containing exactly eight Pages apex deletions followed by one download CNAME creation; preserve every unrelated record.
- [x] 1.3 Verify authoritative/public DNS, trusted apex/www HTTPS and redirects, unchanged mail/local routing, and a no-change follow-up plan.

## 2. Delivery

- [x] 2.1 Update the owner runbook and evidence, pass declaration/OpenSpec/lint/quality checks, and publish the final candidate.

## Historical outcome

3453adb35 verified Download over HTTPS. The website DNS now aliases the public
apex to yc.static-site.alwaldend.com and keeps Download only as fallback.
