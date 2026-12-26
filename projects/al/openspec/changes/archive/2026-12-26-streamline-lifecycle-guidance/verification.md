# Verification

The task-local launcher selected two different owner workspaces correctly
at invocation. The four AL entry points total 18,402 bytes against 33,934 at
`6ee1f56c5`. This measures available entry text only. Forge-specific references
and tool output also contribute to actual context.

Both versions passed the public approval and delivery replay cases. The
approval case kept the active session and required its actual result. The
delivery case chose Forgejo publication inspection before retrying. Neither
exercise mutated the fixture. The second delivery comparison used instruction
digest prefixes `b2d9867343a2` and `cdc96ff3d138`. Runs can differ in cache
reuse and reading strategy. Offline Promptfoo checks validate configuration,
while these decision exercises cover only their supplied observations.

Skill regeneration was stable across consecutive runs. The discovery,
routing, skill library and offline evaluation configuration checks passed.
