## Context

The Galaxy lock includes transitive dependencies in addition to those
listed directly in `galaxy.yml`.

## Goals / Non-Goals

Keep both package labels and the installed dependency set stable. No
dependency refresh, deployment or Galaxy publication is required.

## Decisions

Match direct pins to the existing artifacts. Check actual versions through
Galaxy discovery so a transitive dependency can remain lock-only.
Use the declared license identifier and remove the missing license file reference.

## Risks / Trade-offs

A controller's global collections could mask missing dependencies. Limit
discovery to the packaged directory and check the returned location.
