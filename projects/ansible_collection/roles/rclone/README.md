---
title: Rclone
description: Mount a configured remote read-only with systemd and FUSE
---

`alwaldend.main.rclone` runs one persistent, read-only mount per service
on Linux x86-64. The host must provide FUSE, findmnt, systemd-creds and
the local account. Supply a unique service basename, a dedicated empty
mount point and a named remote. Use simple paths without whitespace.
The packaged client runs in the foreground and signals mount readiness.

```yaml
- name: Mount the artifact archive
  ansible.builtin.import_role:
    name: alwaldend.main.rclone
  vars:
    rclone_mount_name: artifacts
    rclone_mount_path: /srv/artifacts
    rclone_mount_user: builder
    rclone_remote: archive:releases
    rclone_config: "{{ archive_config }}"
    rclone_mount_before: [worker.service]
```

The caller supplies the complete configuration from its secret provider.
The role encrypts it with the host key and systemd exposes it to the service
at runtime. Kernel permissions restrict reads to the named account and
root. Reconcile the role after rotating credentials. A changed client,
configuration or unit restarts the mount. Optional service ordering lets
a worker wait for the initial mount attempt without making it a hard
dependency.
