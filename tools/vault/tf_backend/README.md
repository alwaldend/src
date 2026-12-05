---
title: Tf backend
description: Http terraform backend backed by Vault
languages:
  - go
tags:
  - terraform
  - vault
---

The plugin tracks each running backend for shutdown, including backends created
before a later call fails. Shutdown drains HTTP requests and releases any lock
acquired by that backend before revoking its invocation-owned Vault credentials.
The lock record identifies the acquiring backend, and a version-checked write
protects concurrent lock changes. If the drain deadline expires, the plugin
forcibly closes connections and reports the timeout. Normal HTTP server
closure is not an error. Vault requests use their incoming request context. The HTTP listener accepts
state and lock payloads of up to 32 MiB and returns HTTP 413 for larger bodies.
The limit matches the [default Vault TCP listener request limit](https://developer.hashicorp.com/vault/docs/configuration/listener/tcp#max_request_size).
A new Vault record is initialized with a create-only write.

Use `vault_tf_backend(path = ..., labels = ...)` from `:defs.bzl` to construct
an `al_config` plugin-call dictionary. The helper owns the plugin binding and
the default `secrets` mount; callers own their backend path and selection labels.
Optional `vault_auth`, `vault_conn`, and `mount` select other named inputs.
The shared `//tools/al:config` registers the executable and propagates runfiles.
