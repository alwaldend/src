## 1. Prepare Router1 NTP automation

- [x] 1.1 Declare Router1 NTP configuration and package its Terraform workflow.
- [x] 1.2 Verify Terraform formatting and provider schema.

## 2. Verify live synchronization

- [x] 2.1 Review and apply the scoped plan and verify Router1 selects a synchronized upstream.
- [x] 2.2 Verify synchronized NTP replies from the LAN.

## Archive review

ntp/main.tf selects three upstreams and disables local clock fallback. The
December 5 verification records Chrony accepting stratum 2.
