## 1. Use the root workspace

- [x] 1.1 Build and test the ruleset from the root workspace and verify that
      both ISO consumers resolve their existing generated targets.
- [x] 1.2 Regenerate and verify the root module lock and OpenSpec inventory.

## Archive review

76e0f3a85 moved tools/rules_iso into the root build. It remains in the root
wildcard used by the shared CI command.
