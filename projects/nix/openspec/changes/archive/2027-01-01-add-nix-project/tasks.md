## 1. Nix project

- [x] 1.1 Verify the flake exposes empty module and package sets offline.
- [x] 1.2 Register the project, generate the inventory and inspect the rendered pages.
- [x] 1.3 Package repo-nix and check discovery, routing and evaluation cases.

## Verification

An offline flake check passed. Nix metadata listed no external inputs.
Direct evaluation returned empty attribute names for both output sets.
The rendered landing page, project indexes, documentation, language
and status pages linked to the new project. The documented commands
matched the rendered example. Skill discovery and the offline Promptfoo
configuration test passed.
