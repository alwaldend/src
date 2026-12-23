## Decisions

Set Git's initial branch in the checkout step environment so the setting has
the same scope as Git initialization. Preserve existing Bazel runtime and
platform attributes when reconciling Gazelle output. Resolve the NanoVMs
import to the repository's existing pin.

Use commit-and-line approvals for historical false positives. Bind the JSON
catalog approval to its full checkout content. Mark reviewed matches inline
in formats that support comments.
