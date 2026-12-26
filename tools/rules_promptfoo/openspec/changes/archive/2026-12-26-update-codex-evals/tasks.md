## 1. Restore the Codex provider

- [x] 1.1 Reproduce the failure through a credential-free provider test.
- [x] 1.2 Refresh the pinned runner, SDK, CLI and distribution patches together.
- [x] 1.3 Verify the manual launch path and local Codex grading.

## 2. Verify the suites

- [x] 2.1 Check offline configuration, provider startup and runner isolation.
- [x] 2.2 Run every live skill suite and distinguish assertion failures from provider errors.

## Acceptance

The 57 offline checks passed, including 44 configuration tests, the real
SDK with a local fixture, and the TypeScript integration test. The first
full live pass scored 23/27. After disabling connected apps, plugins and
web search, all 27 prompts returned answers and all 17 rubric cases
received grades. Subject traces contained no app calls or web searches.

The isolated run scored 20/27 with no provider errors. Decision review
missed three rubrics covering the migration rationale, production
authorization and proportionality. Two quality-assessment routing cases
showed no skill read. Two spellcheck outputs missed the requested format
or inline code. These are skill results for the respective owners to
recheck with the same cases. No prompt or assertion was changed.
