# Offline verification

The new Terraform assertions rejected the old host port values and
namespace setup. The workload and DNS tests passed after the move.
Both plan and apply packages contain the namespace and L2 charts, the
mirror inputs and the Flux DNS declaration.

Rendering the four releases with the evaluated Terraform values confirmed
that only MetalLB receives a privileged namespace. Its speaker ignores the
control-plane exclusion and has no gossip port. The pool advertises only
the private ingress /32, with allocation limited to Traefik. The non-root
Deployment and LoadBalancer Service expose HTTPS on 443 to 8443 without a
host port or NodePort. The offline Ansible test verified the new backend
and TLS settings. Live address availability, ARP and HTTPS remain unchecked.
