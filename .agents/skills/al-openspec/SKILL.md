---
name: al-openspec
description: >-
  Integrate the pinned OpenSpec skills with this repository: select owner-local
  workspaces, invoke the Bazel CLI wrapper, preserve maintained work, and route
  operations to upstream skills. Use alongside the applicable upstream skill.
---

# Repository OpenSpec integration

`AGENTS.md` owns when a change record is required and the user's request owns
scope and authority. This skill owns repository integration; the upstream
`openspec-*` skills own operation and artifact procedures.

## Select the workspace and maintained work

Use `<owner>/openspec/` for the component that owns the affected behavior.
Read its README, `openspec/config.yaml`, and relevant existing specifications.
For example, parser work belongs in `tools/rules_docs_gazelle/openspec/` and
Vault module work in `infra/vault/openspec/`. `infra/src/openspec/` owns the
repository's shared evolution and contracts. Keep requirements with their
owners when work spans components.

Use the repository launcher's `list-work` command to find unfinished tasks
and existing evidence files in the selected owner. A fully checked task list
still requires an acceptance decision. Reuse a matching active change before
creating another. Resume from its tasks,
design, and linked evidence, then recheck mutable inputs. Keep task state and
acceptance evidence there; raw logs and caches belong under ignored `out/<task>/`.
For a record without a behavioral delta, set `skip_specs: true` in its
`.openspec.yaml` rather than inventing requirements. Legacy migrated history
is context, not a second writable task record.

## Invoke the pinned CLI

Run existing targets from the root Bazel workspace with `al-bazel`. Use
`repo-bazel` when changing build declarations or selecting validation scope.
Translate every upstream `openspec <arguments>` example into:

```sh
OPENSPEC_PROJECT=<owner> bazel run //tools/openspec -- <arguments>
```

`OPENSPEC_PROJECT` selects the owner's working directory without entering a
nested Bazel workspace. Keep it set for all operations in that workflow;
without it the wrapper defaults to `infra/src`. Use this wrapper instead of
installing or invoking a host-global CLI.

## Generate and run the workspace test

When adding an `openspec/config.yaml`, generate its Bazel declarations from the
repository root. For example, for the workspace owned by `tools/agents`:

```sh
bazel run //:gazelle -- -lang=openspec,enforce_transitive_visibility tools/agents/openspec
bazel test //tools/agents/openspec:validate_test
```

Gazelle declares the local `:source` workspace and `:validate_test` suite.
The suite checks current specs and active changes in strict mode and checks
task completion in archived changes. Use the local suite for structural
validation during implementation. Adding or archiving change artifacts
updates the suite's inputs through the workspace source glob.

## Select the upstream operation skill

Load the skill for the actual phase and follow its procedure through the wrapper:

| Operation                                         | Upstream skill                                            |
| ------------------------------------------------- | --------------------------------------------------------- |
| Investigate requirements or design                | `openspec-explore`                                        |
| Create a proposal and planning artifacts together | `openspec-propose`                                        |
| Start a change step by step                       | `openspec-new-change`                                     |
| Create the next artifact                          | `openspec-continue-change`                                |
| Generate all planning artifacts                   | `openspec-ff-change`                                      |
| Revise existing planning artifacts                | `openspec-update-change`                                  |
| Implement maintained tasks                        | `openspec-apply-change`                                   |
| Verify implementation against artifacts           | `openspec-verify-change`                                  |
| Sync delta specifications without archive         | `openspec-sync-specs`                                     |
| Archive one or several completed changes          | `openspec-archive-change`, `openspec-bulk-archive-change` |
| Guided workflow onboarding                        | `openspec-onboard`                                        |

User authority and repository policy continue to apply while following an
upstream procedure. Artifact generation grants no deployment authority or new
approval requirement. Passing CLI structural validation alone does not prove
implementation acceptance; use the owning checks against the actual candidate.
Use `al-delivery` for publication.

When planning is required to carry out an explicit implementation request,
complete the proportional planning artifacts and continue with
`openspec-apply-change` in the same task. Upstream instructions to stop after
planning or request a new implementation instruction do not revoke authority
already granted by the user. An explicitly planning-only request ends after
its requested artifacts; do not infer implementation or deployment authority.

## Preserve managed discovery

`//.agents:write_skills` owns discovery. The repository-specific skill lives
under `projects/al/skills/al-openspec`; upstream skills are generated unchanged
from the pinned archive in `third_party/org_fissionai_openspec/`. Do not run
OpenSpec tool-integration generation over `.agents/skills` or edit those
upstream projections. Update their owning pin and regenerate discovery instead.
