# AppRole storage projects

Each `<approle>/` directory is a standalone Terraform root with its own state
and plan/apply targets for project-specific storage. The
[shared NAS root](../truenas/README.md) owns accounts, canonical AppRole
namespaces, and appliance-wide settings. The development root retains its
existing namespace ownership. The
[VM disk storage stage](../xcp_ng_vm_storage/README.md) owns the `vm_disks`
child in each namespace.

Projects use the NAS operator identity, the shared connection injector and a
separate backend under that identity's `tf_backend/approles/<approle>` path.
This separates state and lifecycle; it does not restrict TrueNAS administrator
API permissions to a dataset path. The consumer AppRole receives only its own
NAS account credential, not the provisioning key.

Apply the shared NAS prerequisites first, then the selected AppRole storage
project. The [development project](src_infra_dev/README.md) owns its namespace
and runner cache. VM provisioning consumes the resulting Xen Orchestra storage
repository through its own development identity.
