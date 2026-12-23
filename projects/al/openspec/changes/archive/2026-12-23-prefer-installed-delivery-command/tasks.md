## 1. Entry-point preference

- [x] 1.1 Prefer the installed host AL command in the delivery skill's
      entry-point section, keeping the root package target and the
      task-local launcher as fallbacks.
- [x] 1.2 Add the installed-command evaluation case and refresh the
      discovery projection.
- [x] 1.3 Validate the skill package, its offline evaluation configuration,
      and the owner-local OpenSpec workspace.
- [x] 1.4 Document explicit repository selection for shell invocations so
      an inherited `BUILD_WORKSPACE_DIRECTORY` cannot select another
      worktree.
