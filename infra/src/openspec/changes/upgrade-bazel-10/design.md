## Context

The previous pin was Bazel 9.3.1. Bazel 10.0.0rc4 provides opt-in shutdown
cleanup for short-lived worktrees.

## Decisions

Enable cleanup in the shared project configuration after four idle hours.
Leave the host configuration unchanged. Server replacement can also discard
outputs in this release candidate. The project accepts this rebuild cost.
Check module resolution and representative builds before publication.

## Risks

The release candidate can change dependency versions and action environments.
Revert the pin and lockfile together if validation fails.

## Verification

The signed Linux x86-64 binary removed a disposable output base after both
explicit shutdown and a five-second idle timeout. Workspace sources survived.
The root module now matches the resolved Java, C++ and Android rules.
Android rules use the approved libxml2 2.15.3 dependency for xmllint.

Generate the lockfile with the standard output base outside the source tree.
An output base inside the checkout caused Anki extension inputs to reference
local scratch paths. The regenerated lockfile passed strict validation without
those paths. All 33 selected tests and semantic lint passed.

The project startup probe reported 14400 idle seconds and deletion enabled.
Explicit shutdown removed the disposable output base and preserved sources.
