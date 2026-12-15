## Context

The public apex is a flattened alias to Download. The website owns both DNS views.

## Goals / Non-Goals

Serve the release render over trusted HTTPS. Preserve existing HTTP and www
redirects and isolate production storage from staging.

## Decisions

Use the existing image publisher, a dedicated guest and network, a dynamic
address and a retained disk from the unused ACME seed. Verify the origin over
HTTPS before changing the public alias. Leave the old server available.

## Risks / Trade-offs

Public ACME validates the apex and www only after DNS changes. Check issuance
immediately after the switch. Restore the former alias if validation fails.
