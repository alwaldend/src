## 1. Configure

- [x] 1.1 Declare Vault injection and proxy environment with local-domain bypass; verify rendering with dummy credentials.
- [x] 1.2 Package the loopback TLS socket and service, preserving certificate verification; validate unit structure and stream forwarding.
- [x] 1.3 Declare the missing zip prerequisite; build and syntax-check the packaged Ansible deployment.

## 2. Acceptance

- [x] 2.1 Validate proxy selection for external and local URLs and preserve runner defaults.
- [x] 2.2 After separately authorized policy and host deployment, verify downloads and direct forge access from the runner account.

## Archive review

The secure1 job environment sets both cases of proxy and no-proxy variables.
The socket service validates the remote TLS hostname and rollout evidence
confirms bypass.
