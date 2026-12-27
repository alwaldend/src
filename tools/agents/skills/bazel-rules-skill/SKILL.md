---
name: bazel-rules-skill
description: >-
  Add or update repository skills packaged by the rules_skills Bazel rules and
  checked by its validation aspect. Use for canonical project-owned skill
  content, .agents discovery links, and skill BUILD.bazel declarations in this
  monorepo.
---

# Add or update a repository skill

## Create the skill

1. Read the root `AGENTS.md`, use the host's bundled `skill-creator` for
   authoring guidance, and inspect the closest existing repository skill.
   Edit the repository skill at its canonical source. Leave the host copy
   and generated discovery files to their owners.
2. Use [project-layout](../project-layout/SKILL.md#choose-the-owner) to
   choose the owner. Keep the directory name in
   `<owner-project>/skills/lowercase-hyphen-name` identical to the
   frontmatter name.
3. Add only resources the skill needs. Put product metadata in
   `agents/openai.yaml`; its `default_prompt` must mention
   `$lowercase-hyphen-name`.
4. Do not create nested Bazel packages inside the skill. A recursive Bazel glob
   stops at package boundaries and would omit those files from the library.

## Package every skill file

Add `<owner-project>/skills/lowercase-hyphen-name/BUILD.bazel`:

```starlark
load("//tools/rules_skills/skill:defs.bzl", "skill_library")

skill_library(
    name = "skill",
    srcs = glob(
        ["**"],
        exclude = [
            "BUILD",
            "BUILD.bazel",
            "evals/**",
        ],
    ),
    visibility = ["//.agents:skill_discovery"],
)
```

The library exposes the skill files through `DefaultInfo` and `SkillInfo`.
The `skill_discovery` package group grants the owning `//.agents`
discovery target access while keeping the canonical skill unavailable to
other packages.
Excluding both conventional BUILD filenames keeps repository build metadata
out of the runtime skill bundle. Keep Promptfoo configurations, cases, and
eval documentation under `evals/` and exclude them as well; they test the skill
but are not part of the instructions delivered to an agent. Ensure every
referenced script, icon, asset, and metadata file remains inside the glob.

## Register discovery and routing

For an addition or rename, update both owners.

1. In the root [skill table](../../../../AGENTS.md#when-to-load-a-skill),
   add a concrete task trigger and the skill name in backticks. Use the
   [operation table](../../../../projects/al/skills/al-openspec/SKILL.md#select-the-upstream-operation-skill)
   for upstream `openspec-*` skills. Keep each route in just one table.
   Remove obsolete names and check neighboring triggers for ambiguity.
2. In `.agents/BUILD.bazel`, add the canonical `:skill` label to the
   `symlinks` list of `write_skills`. Use `archives` for materialized
   skills. For example, a route for database backups would select
   `database-backup` and use this declaration.

```starlark
load("//tools/rules_skills/skill:defs.bzl", "skills_write")

skills_write(
    name = "write_skills",
    discovery_dir = ".agents/skills",
    symlinks = [
        # Existing canonical skill targets...
        "//projects/storage/skills/database-backup:skill",
    ],
    archives = ["@org_fissionai_openspec//:openspec-propose"],
    workspace_marker = "//:AGENTS.md",
)
```

The updater derives link names and relative targets from `SkillInfo`.
Keep discovery in the Bazel declaration and leave generated files to the
updater. Run it from the root workspace.

```sh
bazel run //.agents:write_skills
```

The [validation steps](#validate-through-the-aspect) check both generated
files and routing. Add a focused case for a trigger that could select the
wrong procedure.

## Add Promptfoo coverage

For a change prompted by a failed session, turn the smallest useful
decision into a sanitized case. Preserve the constraints that made a
plausible answer wrong. Give the rubric an observable reason to reject
that answer while allowing other sound approaches. Keep the intended
solution out of the request.

Every new or updated repository skill must include checked-in Promptfoo cases
and an offline `promptfoo_validate_test` for each configuration it uses.
Keep cases under `evals/` and reuse the shared configuration for Codex skill
evaluations. Declare additional referenced files in `data` and stage the skill
through `skills = [":skill"]` when the config tests skill discovery.
Offline validation proves that Bazel can
stage the skill and that Promptfoo can load the complete configuration without
credentials or model calls; do not describe it as evidence that the skill's
answers are correct.

```starlark
load(
    "//tools/rules_promptfoo/promptfoo:defs.bzl",
    "promptfoo_test",
    "promptfoo_validate_test",
)

promptfoo_validate_test(
    name = "eval_config_test",
    cases = "evals/cases.yaml",
    config = "//tools/agents/evals/codex:promptfooconfig.yaml",
    config_profile = "offline",
    skills = [":skill"],
)
```

Add a manual `promptfoo_test` for behavioral coverage when the suite can run
safely and meaningfully with the available provider. An online test is
optional when representative behavior requires tool calls or external state
that the eval cannot safely and reproducibly provide. When omitting it,
document the missing tool surface and the resulting coverage gap in
`evals/README.md`; the offline validation target remains required. Never make a
credentialed or billable live eval part of ordinary `//...` execution.

For live coverage, include a no-skill or previous-version control when it can
support the claimed improvement, keep quality and skill-routing assertions
separate, and treat model-judge results as regression evidence rather than
proof. Use the `rules_promptfoo` README for credential isolation, local-only
execution, result privacy, and target-tag requirements.

## Validate through the aspect

The root Bazel configuration registers `skill_validation_aspect` and requests
its `skill_validation` output group. Build the library to execute validation:

```sh
bazel build //<owner-project>/skills/lowercase-hyphen-name:skill
bazel test //<owner-project>/skills/lowercase-hyphen-name:eval_config_test \
  //.agents:write_skills_test //tools/agents/test/routing:routing_test //:buildifier_test
```

The aspect validates the `SKILL.md` frontmatter and body, checks that the name
matches the package directory, and validates optional `agents/openai.yaml`
metadata. Fix the underlying skill instead of suppressing the aspect.
