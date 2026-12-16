## Context

The role already updates the launch line and recovers after a failed restart.

## Goals / Non-Goals

Reuse that path for bounded numeric settings without accepting arbitrary shell arguments.

## Decisions

Match the active model repository. Replace the managed expert options as a group so changing the settings leaves one copy.

## Risks / Trade-offs

An oversized cache can exhaust GPU memory. Preserve the previous arguments for rollback.

The existing managed launch includes a thread count and cache size. Recognize
that form, the tuned microbatch and the bootstrap form. Manage the host
prompt cache separately from GPU expert caching so either can be disabled.

An idle service can report the requested context while running without
the requested expert cache. Allow an operator to reload a matching service
once after measuring this condition. Keep ordinary reruns idempotent.
