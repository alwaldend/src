## 1. Configuration and offline validation

- [x] 1.1 Configure canonical Forgejo URLs and local Git redirection; verify rendered templates and isolated Traefik responses.
- [x] 1.2 Document hostname and unchanged public routing; verify source and package checks.

## 2. Architecture documentation

- [x] 2.1 Update the diagram and README for XCP-ng, canonical and legacy routing, and Vault login; render both site themes and inspect the result.
- [x] 2.2 Shorten labels while retaining host, port, storage, and routing details; inspect both rendered themes.

## Archive review

Ansible sets the canonical HTTP and SSH domain to forgejo.alwaldend.com. The
recorded proxy fixture verifies the legacy redirect.
