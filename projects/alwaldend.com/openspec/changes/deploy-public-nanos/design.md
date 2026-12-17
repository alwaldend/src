## Context

The website owns the public apex and www alias. DC1 uses public resolution.

## Goals / Non-Goals

Serve the release render over trusted HTTPS. Preserve existing HTTP and www
redirects and isolate production storage from staging.

## Decisions

Publish a Hugo release separately from the static site guest image. The
group has one reserved IPv4 address. Configure www as a canonical redirect,
verify the origin before switching the public alias and keep the previous
Yandex guest available for rollback.

## Risks / Trade-offs

Public ACME validates the apex and www only after DNS changes. Check issuance
immediately after the switch. Restore the former alias if validation fails.
