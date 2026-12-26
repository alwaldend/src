## 1. Provide SSH forwarding

- [x] 1.1 Implement the forwarding resource and document its configuration.
- [x] 1.2 Verify forwarding, failure, isolation, and shutdown through the AL launcher.

## Archive review

ssh_forward uses a host CA and client certificate, checks the remote endpoint
and closes the owned listener.
