---
title: Ansible collection
description: Ansible collection alwaldend.main with Bazel source packaging
statuses:
  - maintenance
tags:
  - ansible_collection
---

`alwaldend.main` is the repository's Ansible collection. Bazel packages its
Ansible source for reuse in repository automation.

## Links

- Source code: https://github.com/alwaldend/src/tree/master/projects/ansible_collection
- Docs: https://docs.ansible.com/ansible/latest/collections_guide/index.html

## Bazel packages

Build both mappings with `bazel build //projects/ansible_collection:collection //projects/ansible_collection:collections`.
The singular target contains Galaxy metadata, the README, playbooks, plugins
and roles under `alwaldend/main`. The plural target places the collection
and locked Galaxy dependencies under `collections/ansible_collections` for
packaged playbooks. See the [collection rules](../../tools/ansible/README.md#collections).

Keep the direct versions in `galaxy.yml` aligned with the artifacts pinned in
`ansible_lock.json`. The lock also includes transitive
dependencies. Run `bazel test //projects/ansible_collection/test/packaging:collection_test`
to check the mapped paths and list the packaged collections with Ansible Galaxy
without contacting a managed host.

## Galaxy

{{< readfile file="galaxy.yml" code="true" lang="yaml" >}}
