## Context

Existing packages stage chart archives and OCI images together. The
transfer command can also serve callers that supply a single artifact type.

## Goals / Non-Goals

Support independent chart and image inventories in the shared mirror.
Keep upstream versions, digests and registry paths unchanged.

## Decisions

Keep the command compatible with combined inventories and reject empty
ones. Package only the relevant tools for each owner. Isolate OCI login
from chart publication. Allow an image push to stage its inputs first and
keep the local and destination digest checks. Preserve separate pull
and push commands for callers that stage their inputs in advance.

## Risks / Trade-offs

Reject empty inventories and corrupt staged artifacts before registry
login. Exercise chart, image and combined inputs using offline fixtures.
