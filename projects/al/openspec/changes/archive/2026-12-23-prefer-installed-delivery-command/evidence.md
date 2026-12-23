# Guidance verification

The host command `al` resolves at `~/.local/bin/al` and the delivery skill
now prefers it. The canonical skill source was edited; `bazel run
//.agents:write_skills` refreshed the discovery projection (52 entries
reconciled) and `//.agents:write_skills_test` then passed. No discovery copy
was edited manually.

The skill package built through `skill_validation_aspect`, the offline
Promptfoo configuration including the new installed-command case passed
`//projects/al/skills/al-delivery:eval_config_test`, and the owner-local
OpenSpec workspace passed `//projects/al/openspec:validate_test`. The
offline tests verify staging and configuration loading, not live agent
behavior.

The related repository change in this delivery is
`infra/src/openspec/changes/archive/2026-12-23-update-minisign-2-0-0`; both records bind to
the same aggregate commit through their `OpenSpec-Change` trailers.

A direct shell invocation initially resolved the repository from an inherited
`BUILD_WORKSPACE_DIRECTORY` pointing at another workspace with a detached
HEAD, failing `inspect-publication` with "read attached branch: git exited
with 1". A traced `--git-cli` wrapper confirmed the foreign working
directory on every Git call. The skill now documents explicit `--repository`
selection for shell invocations, and this delivery passes `--repository
"$PWD"`.
