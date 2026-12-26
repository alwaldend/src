## 1. Standalone installer

- [x] 1.1 Add the Bazel run target for Ubuntu and Fedora and document its invocation.
- [x] 1.2 Verify the run target and the resulting trust stores in isolation.
- [x] 1.3 Invoke sudo from the installer and verify the unprivileged entry point.

## Archive review

The data/ssl install_ca target and Go installer support privilege escalation,
Ubuntu and Fedora trust stores, refresh retries and rejection of unsupported
hosts.
