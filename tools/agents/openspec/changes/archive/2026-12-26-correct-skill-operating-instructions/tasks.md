## 1. Correct operating instructions

- [x] 1.1 Route Hugo deployments, DNS review, and shared theme edits to their owners.
- [x] 1.2 Verify the F-Droid wrapper passes arguments and the data directory to fdroid while keeping its cache under the workspace.
- [x] 1.3 Correct AL references and verify both archive-backed and linked discovery entries.

## 2. Check committed reviews and policy discovery

- [x] 2.1 Cover a local fix masking a committed regression in the review evaluation case.
- [x] 2.2 Identify the checkout-local policy path in the agent project README.

## 3. Check policy against the catalog

- [x] 3.1 Exercise a different checkout with local edits to callers and tests in the committed review scenario.
- [x] 3.2 Detect missing and stale routes, including indirect OpenSpec operations, and include the test in repository quality checks.

  `//tools/agents/test/routing:routing_test` identified four missing direct
  routes before the policy change. It passed with all 40 direct routes and
  12 delegated operations present. Renaming one skill from each table in a
  disposable catalog reported both missing names and both obsolete routes.

## Archive review

Repository quality includes the routing test. Its fixtures check missing and
obsolete instructions in direct and delegated routes.
