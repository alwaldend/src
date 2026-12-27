---
name: repo-secrets
description: >-
  Handle credential input, storage, injection and rotation. Use for tokens,
  private keys, Vault policy, sensitive Terraform values, Ansible secrets
  and secret-bearing configuration. Use repo-secret-scan for scanning Git.
---

# Handle credentials

## Follow the repository trust boundary

- Store secret values in Vault, never in Git, Terraform source, Ansible vars,
  command history, test fixtures, ordinary logs, screenshots, or PR text. An
  unavoidable secret-bearing raw artifact follows the task-private temporary
  handling below and is not durable evidence.
- Commit only secret **references**: Vault mount/path, environment variable name,
  plugin label, policy, role, or non-sensitive metadata.
- Treat checked-in `infra/` source as public repository content while
  preserving its repository-internal target visibility, artifact-publication,
  and production-build dependency boundaries. Decrypted, generated, or live
  artifacts are not a separate confidentiality class, but inspect them before
  disclosure because they can contain secrets or personal information.
- Treat an unexpected credential already in the tree as compromised. Do not
  repeat it in output. Stop exposing it, preserve evidence minimally, and tell
  the user it needs revocation/rotation.

## Reuse the injection flow

1. Trace the command's `configs` in the component's `BUILD.bazel`. Compose
   small targets with `al_config` and the [shared AL configuration](../../../al/README.md).
   Component `al_vault_auth` extends `//tools/al:auth`. Use explicit `extends`
   for overrides. Aggregate order has no effect. Limit the AppRole to the
   required paths and capabilities. For placement, bootstrap and KV writes
   follow the [Vault procedure](../repo-infra/references/vault.md).
2. Select calls with the wrapper's `plugin_labels` dictionary. For example,
   `{"tf": "main"}` matches a specific value and `{"ansible": ""}` matches
   any value for that key. Reserve `run_args` for other AL options.
3. Use a component helper or declare named `res_<type>` maps with `al_inject`.
   Give each entry structured settings, ordered `deps` and any required
   `vault_auth` or `vault_conn`. Environment and file templates read local
   `data` through `.Data`, the final dependency through `.Last.Data` and
   named results through `.Res`. Preserve dependency order.
4. The [built-in injector](../../../../projects/al/pkg/injector/README.md)
   evaluates named `inject` groups separately from plugin calls. The shared
   config supplies the Vault provider and its runfiles. Avoid duplicating
   binaries in command data. For generic `al_plugin` calls use `args` and
   override `config_name` or `plugin` only when it differs from the target name.

## Prevent disclosure while working

- Do not print secrets or personal information. Do not print whole environment
  dumps, rendered templates, Terraform state, Vault responses, token files, or
  generated credentials without review; select or structurally summarize only
  fields proven not to contain prohibited content.
- Use placeholders in examples. Prefer stdin or `@file` input over a literal
  value on a command line. Keep temporary secret files outside tracked or
  committable source. When a file is unavoidable, use ignored task-private
  `out/<task>/` storage with restrictive permissions, minimum lifetime, and
  explicit cleanup; never stage it or promote it as evidence.
- Do not run Vault writes, token generation, unseal, apply, or deployment merely
  to test a code change.
- Review diffs with `git diff --check` and a targeted search for newly introduced
  private keys, literal passwords/tokens, and suspicious high-entropy values.
  Do not use a scan that echoes suspected values into the final response.

## Interactive Bash credential input

When a user requests a pasteable command that prompts for a token, read it
silently at runtime instead of putting the value in the command. Use
`IFS= read -r -s -p` to preserve spaces and backslashes and suppress terminal
echo. Print a newline after the hidden prompt. Stop on failed input or an empty
value before invoking the consumer.

Use a subshell to scope the temporary variable and preserve the consumer's
exit status. Disable automatic export and tracing with `set +ax`, then unset
the variable to clear any inherited export attribute. Quote the expansion
and use a fixed `printf` format. Adapt the final newline to the consumer's
stdin contract. This example assumes a line-oriented input.

```bash
(
  set +ax
  unset secret_input
  IFS= read -r -s -p 'API token: ' secret_input || exit 1
  printf '\n' >&2
  [ -n "$secret_input" ] || exit 1
  printf '%s\n' "$secret_input" | consumer --token-stdin
)
```

The literal token stays out of shell history and process arguments. Do not
substitute an argument such as `--token "$secret_input"`, export the variable,
or echo the value for confirmation. Subshell exit removes the shell variable;
it does not guarantee memory erasure or control how the consumer stores login
credentials. If stdin authentication is unavailable, use the tool's documented
secure input mechanism and describe any necessary storage. Check prompt,
input-failure, consumer-failure and cleanup behavior with dummy values; never
use a real credential as a fixture or run a login merely to test the example.

## Validate structure

Build or test the narrow Bazel targets that package the changed configuration.
Keep live authentication and writes separate from validation. Follow the
[root authority rules](../../../../AGENTS.md#authority-and-scope) for every
environment. Preserve the exact operation, target and scope already authorized.
