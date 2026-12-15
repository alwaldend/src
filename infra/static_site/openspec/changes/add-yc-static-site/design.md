## Context

The public site name is an alias for a dedicated Yandex origin zone.
The server image will be published separately.

## Goals / Non-Goals

Define a fixed group at zero capacity and storage for the server
configuration. Publishing the configuration, activating the site and
managing the public CNAME remain outside this root.

## Decisions

- Reserve one address in the subnet's zone. Terraform looks up the
  public origin by name in the site folder and publishes its A record
  from the reservation. The group controller needs no DNS permission.
  Only TCP 80 and 443 reach the server. The guest uses IMDSv2.
- Declare the buckets and guest grants separately. The guest can only
  read site content and versioned server configuration. Give the guest
  decryption access to the config key and keep config publishing separate.
- Use a separate Bazel target to copy `config.json` with rclone. The
  publisher uses the folder account through Vault. The guest reads
  the configuration at boot. Its image contains no site configuration.
- Allow the guest to update ACME data in the state bucket. Reuse the
  existing ACME key. Bucket names are immutable, so remove the unused
  ACME bucket and its grant after verifying the bucket is empty.
- Pin the image by ID and verify that it is ready and belongs to the
  site's folder and image family. Publishing another disk must not
  silently update the group. The address and storage can be staged
  independently. No load balancer or shared NAT gateway is needed.

## Risks / Trade-offs

Only one VM can hold the address. Replacing it interrupts service.
Verify the image, credential renewal, certificate recovery and HTTPS
on the first VM before serving traffic.
Verify that guest config reads and ACME updates succeed and writes
to config and content fail. Keep the config key available for old versions.
