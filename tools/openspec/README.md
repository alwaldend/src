# OpenSpec

`openspec` is the pinned Bazel wrapper for the OpenSpec CLI. Its generated
agent skills are packaged from the pinned release archive declared in
`third_party/org_fissionai_openspec/` and written into `.agents/skills/` by
`//.agents:write_skills`.

Use `bazel run //tools/openspec -- --help` to discover available commands,
including the repository's `list-work` view. For example, run
`OPENSPEC_PROJECT=tools/agents bazel run //tools/openspec -- list-work`
to locate outstanding tasks and evidence in the agent tooling workspace.
For a known change, `summary <change-name>` combines progress, artifact
status and the next step. See the [launcher guide](../rules_openspec/README.md)
for the text and JSON views.

The repository-specific [al-openspec skill](../../projects/al/skills/al-openspec/SKILL.md) owns
repository integration: owner-local workspaces, the pinned CLI invocation, and
routing to the upstream operation skills. Its
discovery link is generated alongside the upstream skills by
`//.agents:write_skills`.
