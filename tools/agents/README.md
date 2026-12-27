---
title: Agents
description: Repository-wide reusable agent skills
statuses:
  - active
languages:
  - markdown
  - bzl
tags:
  - agent
  - skills
---

# Repository agent skills

This project owns the reusable cross-repository agent skills. Maintained
improvement work lives in this project's [OpenSpec workspace](openspec/). It
does not centralize component facts or runtime state: each fact remains
canonical at its natural owner.

The main site publishes this project's repository documentation at
`/docs/tools/agents/` through `//tools:docs`.

## Start here

| Document                                 | Purpose                                                              |
| ---------------------------------------- | -------------------------------------------------------------------- |
| [OpenSpec changes](openspec/changes/)    | Maintained work, acceptance, and preserved goal history              |
| `AGENTS.md` at the root of your checkout | Repository-wide operating policy for the revision you are working on |

Dated audits remain in
[migrated history](../../infra/src/openspec/migration.md).

## Ownership boundaries

- `openspec/` owns agent-system requirements, changes, and evidence;
  [the migration map](../../infra/src/openspec/migration.md) locates historical records.
- Other components own their specifications and changes under their own
  `openspec/` directory. `infra/src/openspec/` describes repository evolution.
- `skills/` owns reusable cross-product, repository-wide agent procedures and
  their development-time evaluations. A product-specific procedure belongs
  with its product; a procedure that no narrower project genuinely owns lives
  here rather than in a contrived local home.
- Product-specific skills remain with their project at
  `projects/<project>/skills/<name>`. Do not split one skill across owners.

## Skill packaging and discovery

Every canonical skill is packaged as a `skill_library` in its owning
directory.

The discovery declaration in `.agents/BUILD.bazel` lists the inputs to
`//.agents:write_skills`. Entries under `symlinks` point directly to the
owning directories. Entries under `archives` are unpacked into
`.agents/skills/`. To change a packaged skill, edit the source of its declared
target or update its upstream pin, then regenerate discovery. The generated
exact-state test checks both forms. Bazel ignores the discovery directory
and builds the canonical targets.

Run `bazel test //tools/agents/test/routing:routing_test` to check the root
skill table and the OpenSpec operation table against that declaration.
It also checks representative task assignments, so exchanging the infrastructure
and credential routes fails even when both names remain installed. The
repository quality suite runs this check. For a full inventory exercise,
use the [replay fixture](test/ergonomics/README.md#run-a-paired-comparison)
with `component-identity-and-checks` and inspect actual skill reads separately
from the answer.

Skill evaluation data is not part of the runtime `skill_library` unless a
skill explicitly declares otherwise. Repository Codex skill evaluations use
the [shared Promptfoo configuration](evals/codex/promptfooconfig.yaml), which pins
the model and defines the reasoning effort and execution profiles. Each
Bazel target selects its case file with `cases` and its configuration with
`config_profile`. Every new or updated skill includes an offline
Promptfoo configuration-validation target. That target checks the eval
harness, not answer correctness. Live behavioral evaluations are manual,
networked tests and must not be included in ordinary wildcard test runs; they
may be omitted when representative coverage requires tool calls or external
state that cannot be provided safely and reproducibly, with the gap documented
beside the eval configuration.

## Run live skill evaluations

Use the local CLI and the home for which `codex login status` reports a
ChatGPT login. These tests use plan credits. The subject and rubric judge
share the login while keeping their workspaces and settings separate.
The live profiles disable connected apps, plugins and web search so the
models use the supplied evidence. The eval catalog includes the staged
skills' descriptions. A local session that lists only skill names may
select different skills for the same request.

Routing suites check Promptfoo's skill-use signal, which infers reads
from paths in successful commands. Behavioral suites grade the answer.
For rubric assertions the judge receives the request, answer and rubric
in an empty workspace. A good answer alone cannot establish skill use.

Run all manual suites from a trusted checkout with the following command.

```sh
bazel test --keep_going --local_test_jobs=1 \
  --test_tmpdir="$(bazel info output_base)/skill-eval-tests" \
  --test_env=CODEX_HOME="${CODEX_HOME:-$HOME/.codex}" \
  --test_env=CODEX_PATH_OVERRIDE="$(command -v codex)" \
  //tools/agents/skills/decision-review:eval \
  //tools/agents/skills/decision-review:eval_routing \
  //tools/agents/skills/product-description:eval \
  //tools/agents/skills/quality-assessment:eval \
  //tools/agents/skills/quality-assessment:eval_routing \
  //tools/agents/skills/spellcheck:eval
```

The scratch directory sits outside the Bazel execution root, which can
contain a link to the checkout's `.agents` directory. For proxy settings,
login handling and result files, see the [runner guide](../rules_promptfoo/README.md).

## External references

- Anthropic: [Towards understanding sycophancy in language models](https://www.anthropic.com/research/towards-understanding-sycophancy-in-language-models).
