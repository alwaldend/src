## 1. Rules and packaging

- [x] 1.1 Implement Bend execution and checks with isolated, declared inputs.
- [x] 1.2 Package the rules as a standalone module and register their project page.

- [x] 1.3 Resolve Bend through target- and execution-platform toolchains.
- [x] 1.4 Pin and register the approved Bend 2.0.40 Linux x86-64 distribution.

## 2. Verification

- [x] 2.1 Exercise argument forwarding, check-only invocation, missing imports, and compiler failures.
- [x] 2.2 Validate the OpenSpec record, inventory, and rendered project documentation.
- [x] 2.3 Run the upstream executable and verify a Bend program and source check.
- [x] 2.4 Validate the project specification through its owner-local Bazel test.

## Archive review

Bend 2.0.40 lock and separate execution and target toolchains remain.
bend_action stages declared sources, invokes check-only or forwards arguments,
and propagates errors.
