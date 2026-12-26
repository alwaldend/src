## Context

The four upstream packages mixed OCI image pins and chart archives.

## Goals / Non-Goals

Keep each OCI inventory and publication target in its Images definition.
Keep upstream versions, digests and registry paths unchanged.

## Decisions

Group the 15 images by upstream release under defs. Use the existing ORAS
mirror and Images AppRole. Put the Forgejo login configuration directly in
forgejo/. The executable OCI rule stages and publishes the selected group.
Each definition passes the Forgejo AL configuration to the shared OCI
publication rule. Keep charts and their publisher in third_party. Remove
the ORAS dependency from the chart macro when moving the image pins.

## Risks / Trade-offs

The publication rules and independent mirror inputs must land on master
first. Publication requires the Images Forgejo package grant. Validate offline
without publishing or provisioning access.
