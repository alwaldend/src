## Why

A Forgejo delivery remote fails an adapter delivery command with a transport
endpoint error: the delivery constructor validates captured Git endpoints
before it resolves the forge, and the SSH diagnostic directs the caller to
`--git-transport gh`, which only GitHub accepts. The forge resolver reports
the generic unrecognized-host error otherwise, with no indication that
Forgejo publication has its own workflow.

## What Changes

- Resolve the forge adapter before validating captured Git endpoints in the
  delivery constructor, so the Forgejo diagnostic takes precedence over the
  transport endpoint error.
- Report a Forgejo-specific refusal for hosts recognized by publication
  inspection: delivery forge adapters recognize GitHub hosts only, and
  Forgejo delivery uses the compatibility workflow (the `provider` and
  `inspect-publication` commands, exact-lease Git publication, and the `fj`
  CLI).
- Document the refusal in the delivery skill's Forgejo compatibility
  reference and the delivery documentation's forge adapter section.

## Capabilities

No software requirement changes; this is a diagnostic ordering and message
change with `skip_specs: true`.

## Impact

`projects/al/internal/delivery` (constructor ordering, resolver diagnostic,
constructor integration test), the AL delivery skill's Forgejo reference, the
delivery documentation, and the generated `.agents` discovery projection. The
Minisign 2.0.0 toolchain update and the installed-command preference reached
master through pull request 227; this change joins the Codex launcher
environment fix in the follow-up delivery.
