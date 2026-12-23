## Why

The `skills_write` macro generates a `<name>_test` check target for each
declaration, and the generated target is not declared in the consuming
`.agents/BUILD.bazel`. Finding `write_skills_test` therefore required a
package query. The convention belongs in the macro's owning documentation.

## What Changes

- State the convention in the `rules_skills` README: each `skills_write`
  declaration also generates a `<name>_test` check target that is not
  declared in the consuming build file.

## Capabilities

No software requirement changes; this is README documentation with
`skip_specs: true`.

## Impact

`tools/rules_skills/README.md`. The aggregate delivery commit for this task
also carries the delivery verification changes in the projects/al workspace
with their own change record.
