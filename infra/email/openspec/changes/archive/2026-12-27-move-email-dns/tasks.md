## 1. Own email DNS

- [x] 1.1 Move only mail records and compare both files with the original inventory.
- [x] 1.2 Declare the independent AppRole and verify credential and backend selection.
- [x] 1.3 Check Email's DNS addresses in both views and verify the rendered cutover links.

The 20 mail entries and one DNS verification entry combine to the same
JSON values as `d86fcb219`.
The generated configuration selects the Email AppRole and its DNS state.
The administrative root uses Vault's separate AppRole backend. Mocked
provider tests matched 40 mail addresses and two GlobalSign addresses
against the original inventory. The rendered pages link to the partial
transfer procedure.

## 2. Live transfer on 2026-12-27

- [x] 2.1 Deploy the Email AppRole and transfer the existing mail bindings.

The transfer used DNS revision `d86fcb21903f` and Email revision
`16a0c1e9463c`. The Vault administrative root created nine resources for
`src_infra_email`. Its follow-up plan showed no changes.

Both roots were reserved for the transfer. No competing writer appeared
in local processes, repository workflows, host timers or accessible cron
configuration. External schedulers and invocations on other hosts were
outside the inspection.

The original DNS plan was clean and the Email backend was empty. A dry
run matched exactly the 40 mail addresses. The previous DNS state version
remained recoverable after removal. Email imported the original 20
Cloudflare IDs and 20 RouterOS static row IDs. Both GlobalSign IDs stayed
in DNS. The two sets of managed addresses were disjoint.

All 74 Cloudflare records and 93 enabled static RouterOS rows matched the
pre-transfer inventories. All 15 record sets returned unchanged answers
on each of the two authoritative nameservers and the DC1 resolver.

The reviewed refresh-only apply removed the 40 stale address entries
from the DNS output. It added, changed and destroyed zero resources.
At 10:51 UTC both full plans were clean. Only the split configuration
should run against these states.
