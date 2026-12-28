## Context

Jsonnet reads the port, arguments and model directories. The evaluator hashes
the entire runtime file when checking whether it can reuse a retained worker.

## Decisions

Keep one runtime file beside the deployment configuration and pass it to both
consumers. Preserve the original bytes, including fields Jsonnet ignores.
Trimming fields would change the fingerprint and reject compatible workers.

## Risks

The legacy wrapper still reads its own defaults. It can evolve independently
until removal. Check the full image_gen dependency graph for any remaining
edges to the instance modules.
