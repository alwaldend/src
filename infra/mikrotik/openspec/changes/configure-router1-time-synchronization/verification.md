# Deployment verification

On 2026-12-05, the initial LAN probe received leap indicator 3, stratum 0,
and reference ID `INIT`. The two-resource NTP apply configured the client and
server. A follow-up apply changed only the client's upstream list to Cloudflare,
VNIIFTRI, and MSK-IX after those endpoints returned valid time.

After the final apply, the RouterOS client reported `synchronized` with
`ntp.ix.ru` at stratum 1. The server initially replied at stratum 2 with
leap indicator 3, which Chrony rejected.

At 18:16 UTC on 2026-12-05, a follow-up LAN probe received leap indicator 0
and stratum 2. A read-only Chrony query accepted Router1 and measured an
absolute clock offset of 3 ms. The listener stayed enabled throughout.
