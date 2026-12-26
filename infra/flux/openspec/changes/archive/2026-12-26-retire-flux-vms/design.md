## Retirement

Destroy the workload state while the API and credentials still exist, then
destroy the Talos bootstrap, VMs and access record. No state addresses
transfer to the reusable module. A future cluster requires explicit provisioning.

## Verification

On 2026-12-26 the two nodes had no persistent volumes, claims, StatefulSets,
HelmReleases or Kustomizations. Terraform destroyed seven workload resources
and six setup resources. Subsequent destroy plans for both states were empty.
The independent DNS, AppRole, shared gateway and routing roots were untouched.

Removing the cluster declaration exposed a transitive CA dependency in
the workload validation test. Declaring the server CA directly restored
offline validation. The retained workload root reads the API hostname
from the existing DNS record.
