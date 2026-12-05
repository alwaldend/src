## Context

The development AppRole already signs temporary SSH identities, and the dev1
Ansible package owns the workstation's pinned public host key.

## Decisions

Share an OpenSSH configuration between the SCP and rsync targets. It selects
the workstation account and the AL-generated identity and uses a known_hosts
entry derived from the canonical pin. Both clients retain native options and
use `dev1:` for remote paths. The executable wrappers come from
`tools/scp` and `tools/rsync`.

## Risks / Trade-offs

Rsync requires its executable on the invoking host and on dev1.
