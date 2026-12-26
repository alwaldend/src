## 1. Isolate video rendering

- [x] 1.1 Exercise a render with a relative asset and verify decoded video output.
- [x] 1.2 Implement the sandboxed action and document the build interface.
- [x] 1.3 Verify the production workflow, failure handling and absence of source writes.
- [x] 1.4 Run repository, OpenSpec and affected lint checks.
- [x] 1.5 Keep production targets in their own packages and document recursive discovery.

## Archive review

The renderer now lives under tools/hyperframes. Its render fixture verifies
relative assets, decoded output and source isolation, and media packages use
the rule.
