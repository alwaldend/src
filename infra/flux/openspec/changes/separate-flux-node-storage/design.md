## Context

The Talos NoCloud template is cloned onto the boot disk. Talos determines
system-volume placement during initial provisioning.

## Decisions

Keep the 20 GiB system disk and attach separate 24 GiB Talos data and
32 GiB Kubernetes node data disks to each VM in the existing Xen Orchestra
storage repository. Select the data disks by their distinct provisioned
capacities, excluding the system disk and read-only or optical devices.
The capacity match makes selection independent of the order in which the
guest discovers the data disks.

Use the Talos data disk for `EPHEMERAL` and the node data disk for
`KUBELET`. On the control plane, limit `KUBELET` to 8 GiB and `ETCD` to
20 GiB so either volume can be provisioned first. The worker's `KUBELET`
volume uses its node data disk's available capacity.

## Risks and trade-offs

The two replacements interrupt the cluster. Xen Orchestra manages these
disks with their VMs, so later VM replacement also discards its node data.
The disks share a storage repository and its failure domain.

## Migration plan

Review the setup plan with both VM replacements requested and keep the
existing cluster secrets. Bootstrap an empty etcd on the new control
plane, verify the mounted volumes and Kubernetes nodes, then reconcile
the workload root. Verify that both Terraform roots converge.
