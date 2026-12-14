---
title: Vast.ai
date: 2026-11-04
description: Account, team, and rental infrastructure with Vault authentication
---

This project manages Vast.ai through a dedicated [Vault AppRole](approle/README.md)
and three independent Vast.ai Terraform roots.

| Root                                  | Credential                      | Owns                                           | State suffix  |
| ------------------------------------- | ------------------------------- | ---------------------------------------------- | ------------- |
| [Account](tf/README.md)               | Personal account key            | Team identities, account settings and SSH keys | `tf`          |
| [Alwaldend](alwaldend/README.md)      | Operator-provided alwaldend key | Full-access team keys and team settings        | `alwaldend`   |
| [Rental test](rentals_test/README.md) | Generated alwaldend rental key  | One test GPU contract                          | `rental_test` |

[config.json](config.json) defines environment settings once. The account and
alwaldend roots both read that section because teams do not inherit account
variables. ENABLE_HTTPS, WEB_ENABLE_HTTPS and WEB_ENABLE_AUTH are all true.
The account root currently declares only alwaldend. Two former imported teams
remain tracked pending credential recovery for deletion; the managed test team
and its test objects have been deleted. See the [live evidence](openspec/changes/enable-team-gpu-rentals/validation.md).

## Authentication

### Check remaining credit

Image-generation rentals charge the alwaldend team. Read its current prepaid
credit without printing the rest of the account response:

```sh
bazel run //infra/vastai/alwaldend -- --raw show user |
  python3 -c 'import json, sys; print("USD {:.2f}".format(json.load(sys.stdin)["credit"]))'
```

The `credit` field is the remaining prepaid amount in USD; the separate `balance`
field is not that amount. The command reads live data through the existing Vault
injection and does not rent capacity or change the account. Use the team target
above for these rentals; `//infra/vastai` selects the personal account instead.
Retained instances continue to consume credit until released.

### Credential ownership

The component uses the `src_infra_vastai` Vault AppRole declared in
[the project AppRole root](approle/main.tf). Secret references use
the `secrets` mount and its existing component namespace. Credentials are
injected into process environments; they are not command-line arguments or
persistent CLI key files.

| Vault path below `alwaldend.com/vault1/approles/src_infra_vastai/` | Owner                                  |
| ------------------------------------------------------------------ | -------------------------------------- |
| `vastai`                                                           | Operator-provided personal account key |
| `vastai/alwaldend`                                                 | Operator-provided root team key        |
| `vastai/alwaldend/rentals`                                         | Team root's generated rental key       |

The [alwaldend root](alwaldend/README.md) issues a dedicated full-access key
to each direct entity in the [rental group](approle/group_vastai_rentals.tf).
Each consumer reads its own `vastai` entry. Follow the
[membership rollout order](approle/README.md#membership-changes) when adding
or removing consumers.

Each entry stores field `api_key`. The team root preserves its own seed key.
New API keys inherit the issuer's current account. The pinned CLI has no team
selector for `create api-key`; its team help directs operators to select an
existing team in the console and create its initial key there. Configure each
provider with the appropriate credential rather than switching API-key context.

The following one-time bootstrap command writes only the root team key and
keeps it out of shell history and process arguments:

```bash
(
  set +x
  unset vastai_team_key
  IFS= read -r -s -p 'Alwaldend team key: ' vastai_team_key || exit 1
  printf '\n'
  [ -n "$vastai_team_key" ] || exit 1
  printf '%s' "$vastai_team_key" |
    bazel run //infra/vastai:vault -- kv put -mount=secrets \
      alwaldend.com/vault1/approles/src_infra_vastai/vastai/alwaldend api_key=-
)
```

The user authorized this operator bootstrap; IaC contains only its reference.
The [pinned CLI](../../tools/vastai/README.md) can verify each context:

```sh
bazel run //infra/vastai -- show user
bazel run //infra/vastai/alwaldend -- show user
```

The HTTP backend stores each root's lock and state under its configured
`tf_backend/STATE_SUFFIX` entry. The team backend owns the component keys and their Vault entries.
Building or testing these targets does not authenticate or change live infrastructure.
