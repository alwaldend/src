## Context

The running mirror follows a replaceable Bazel output. Job status can lag
the browser process. Both are visible to users during live iteration.

## Goals / Non-Goals

Keep image pins usable for one session and preserve the one-Job rule.
Leave offline boot, persistent installations and browser focus out of scope.

## Decisions

Stage complete blobs before manifests in a private session directory.
Add versions before applying changes. Preserve deployed content across
failed updates and reuse the launcher's existing cleanup. Copy the
overlay before boot or apply. Check that the copied pins exist in the
session mirror so a rebuild cannot substitute an unavailable image.

Confirm a conflicting launch before consuming a click. Recognize exit
and cleanup separately from an active or pending Job. Re-read the current
template when retrying, preserving the existing ownership checks.

The guest test showed a terminated browser container in a Running pod
with a Ready Job. Check container status after a short Job recheck.
Select pods by the observed Job UID so a new launch with the same name
cannot be mistaken for the previous one. Inspect the same container
state before cancelling an obsolete pending launch. A running browser
can precede the Job controller's readiness update.

## Risks / Trade-offs

Retained layers consume host space until the VM stops. Rechecking a
conflict adds work on duplicate clicks. Only the trusted desktop service
account gains permission to list pods in the namespace. The helper keeps
the existing launch deadline. A click can still be coalesced if the
kubelet and the Job controller both report stale state for two seconds.
