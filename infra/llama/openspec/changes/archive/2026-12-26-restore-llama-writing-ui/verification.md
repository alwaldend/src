## Verification

The deployed b13019 build returned 404 for the authenticated root URL.
The same endpoint reported 131,072 context tokens and completed an API request.

Bazel verified the release digest and passed the packaged Ansible syntax
check. The packaged playbook installed the upstream archive on an isolated
fixture, preserved the existing model arguments, and recovered when the
running service still needed a restart. A second healthy run reported zero
changes.

The approved in-place installation restarted the llama service and returned a
healthy model. Verified HTTPS requests matched the root HTML and 14 referenced
assets against the pinned archive. Unauthenticated requests to the UI and API
returned 401. An authenticated chat completion succeeded at 131,072 context
tokens.
