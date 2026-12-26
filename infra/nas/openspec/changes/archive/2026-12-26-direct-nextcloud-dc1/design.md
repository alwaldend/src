## Context

TrueNAS 25.10.6 uses DHCP on enp3s0. Router1 reserves 192.168.1.209 for
that host and supplies 192.168.1.1 as gateway and DNS. The UI binds all IPv4
addresses. Nextcloud 2.3.60 serves HTTPS on 30027.

## Decisions

Adopt the interface, global network settings and UI through Terraform.
Keep the reserved address static and add 192.168.1.9 outside the DHCP pool.
The installed middleware stores the first address as primary and skips it
when DHCP is enabled. TrueNAS only offers static addresses for the UI.
Apply the management address alone before restricting the UI, then add
the alias. The app
update replaces the network section, so retain its certificate reference
and non-secret settings. Leave other sections on the appliance.

## Risks

Network changes affect API reachability. Verify the reservation, console
access and address availability before deployment. An app restart interrupts
HTTPS until the public backend and DNS are switched.
