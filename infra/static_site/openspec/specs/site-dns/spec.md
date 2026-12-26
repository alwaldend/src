# site-dns Specification

## Purpose

Manage authoritative DNS for the static site independently of hosting.

## Requirements

### Requirement: Alias the site to the instance group

The project SHALL alias `static-site.alwaldend.com` to a separate
public zone served by Yandex Cloud DNS.

#### Scenario: Prepare DNS before hosting

- **WHEN** the child zone is prepared with no running VMs
- **THEN** it requires no address lookup or manually managed A record

#### Scenario: Switch the public hostname

- **WHEN** the parent delegation moves to `yc.static-site.alwaldend.com`
- **THEN** the site CNAME points to that zone apex
- **AND** no NS record shares the alias name
- **AND** the origin is the only public zone managed by the site project
