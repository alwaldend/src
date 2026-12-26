# balanced-runner-proxy Specification

## Purpose

Use the yc1 Mullvad balancer for Secure1 runner HTTP and HTTPS downloads.

## Requirements

### Requirement: Route Secure1 job proxy traffic through the yc1 Mullvad balancer

The Secure1 runner's TLS forwarder SHALL target the dedicated load-balanced HTTP proxy on yc1.

#### Scenario: Fetch an external dependency

- **WHEN** a Secure1 runner job issues an external request through its configured HTTP or HTTPS proxy
- **THEN** its loopback forwarder connects to the authenticated, load-balanced HTTP proxy on yc1 using verified TLS
