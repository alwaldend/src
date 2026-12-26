## Decisions

Use the shared seeded Xen Orchestra VM module with fixed memory and its
20 GiB boot disk. Give every node separate disks for EPHEMERAL and LOG,
plus ETCD on control planes or CRI on workers. Keep kubelet on EPHEMERAL.
Use the same sizes for VM disks and Talos selectors. Exclude the system
disk so a control plane can use 20 GiB for both boot and etcd.

## Risks

The disks share a storage repository. Separate filesystems bound guest
usage while the host still needs enough physical space. Track the log
filesystem independently because kubelet can miss usage on extra mounts.
Changing volume backing on provisioned guests requires reprovisioning.
