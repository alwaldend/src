## 1. Socket activation

- [x] 1.1 Move Traefik HTTPS to an unprivileged loopback port.
- [x] 1.2 Package the host socket and proxy and document the cutover.
- [x] 1.3 Validate the rendered configuration and socket activation.
- [x] 1.4 Enable the socket role's HTTP port policy for the Flux host.

## Historical outcome

The c0d331260 socket belonged to the retired Ansible guest. Both ingress
gateways now forward HTTPS to the Talos worker NodePort.
