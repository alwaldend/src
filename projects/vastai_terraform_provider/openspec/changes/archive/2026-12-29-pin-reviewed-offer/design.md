## Context

The marketplace can reorder valid offers between calls. Terraform invokes managed resource planning again as it applies a change.

## Goals / Non-Goals

Preserve the visible, reviewed offer across apply and allow maintenance in an empty market. Do not reserve GPU capacity during planning.

## Decisions

Use the offer data source to carry a known selection from plan to apply. Ignore offer changes on existing contracts. Reject a missing ID when Terraform plans creation or replacement. Skip the data source on release. Test with the pinned CLI and a loopback market that changes its ranking after the first search.

## Risks / Trade-offs

An offer may sell before allocation. Fail that request and let the next plan choose a new offer.
