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

## Original verification

The original mocked tests covered delegation without an address lookup and an
opt-in A record pointing at a fixture address. The DNS linter identified
this component as the sole owner of the global site delegation.

## CNAME change

The initial mock plan created two zones. After removing the old site
zone, the empty-state mock plan creates only `static-site-origin`.
The test checks the public alias and both nameservers without an address
lookup. The DNS linter checks the distinct record owners. This revision
has not been applied. The original delegation remains live.
