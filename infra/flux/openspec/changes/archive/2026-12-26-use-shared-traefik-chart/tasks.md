## 1. Switch the workload root

- [x] 1.1 Test the packaged chart and installation inputs.
- [x] 1.2 Remove the inline Terraform policy and verify equivalent rendered behavior.

The previous configuration failed both new Terraform assertions. The
packaged chart rendered identical Traefik resources. The policy and
binding gained release labels and namespace-qualified names. Their
admission checks were unchanged.
