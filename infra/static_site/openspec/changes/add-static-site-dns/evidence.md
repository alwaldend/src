## DNS rollout on 2026-12-15

The AppRole apply added one read policy and attached it to the static
site role. The Yandex DNS root created one public zone. Both Yandex
servers answered authoritatively before the parent apply created the
two global NS records. No other records changed.

At 15:25 UTC both Cloudflare authorities returned the NS pair with a
300-second TTL. Google Public DNS returned both Yandex nameservers and
the child zone SOA. Both child servers returned the SOA without an
address for A queries. This delegation does not publish a website.

The follow-up plans for all three roots showed no changes. The Yandex
provider version check was unreachable, but zone operations succeeded.

## Offline verification

The mocked tests cover delegation without an address lookup and an
opt-in A record pointing at a fixture address. The DNS linter identified
this component as the sole owner of the global site delegation.
