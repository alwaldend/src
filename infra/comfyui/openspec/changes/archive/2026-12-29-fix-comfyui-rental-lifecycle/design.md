## Context

The personal stack owns its web login. An evaluation can run longer than an AppRole token.

## Goals / Non-Goals

Keep delayed evaluations and restarts reliable without extending token lifetimes or changing the personal login.

## Decisions

Pass the component AL configuration to the evaluator for independent logins. Publish closed asset files with a same-directory hard link so a concurrent user file wins. Use a plan-time offer lookup and keep the contracted ID until replacement. Skip the lookup on release.

## Risks / Trade-offs

The worker filesystem must support hard links. An unavailable approved offer requires a new plan. An API outage can block renewal even though an empty market is acceptable.
