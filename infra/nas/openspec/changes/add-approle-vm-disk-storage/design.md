## Design

The shared NAS root creates each namespace from the canonical Vault `approles` group. It supplies the existing NAS account's resolved username and grants the XCP-ng account traversal. The development NAS project already owns its namespace and grants traversal, so it remains the owner.

The NAS VM disk storage stage creates `default/encrypted/approles/<approle>/vm_disks` for each AppRole. It keeps the `<approle>_vm_disks` export name consumed by XO and the default 64 GiB quota. The existing XCP-ng SMB account owns the child dataset and its share ACL entry. TrueNAS requires each share ACL principal to be SMB-enabled. Current AppRole data and runner-cache paths retain their state and ACLs.
