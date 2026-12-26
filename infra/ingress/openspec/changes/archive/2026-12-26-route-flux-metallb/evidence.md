# Offline verification

The route test rejected the old upstream at the control-plane address.
After switching the target, both tests in `bazel test //infra/ingress/ansible:all`
passed. The rendered configuration uses the dedicated Flux ingress
address on TCP 443, the Operator TLS name and client certificate
authentication. Live advertisement and connectivity remain unverified.
