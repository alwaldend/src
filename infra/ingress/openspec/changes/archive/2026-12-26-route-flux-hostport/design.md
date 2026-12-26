## Decision

Keep the existing WireGuard route and the per-service TLS transport.
Ansible combines the control plane address from Flux DNS with the shared
`hostPort`. The client-facing hostname remains the TLS server name.
