## Verification

The packaged Ansible play selected the `codex_mlflow` tasks for dev1 and
installed the profile in a disposable local home. The home had mode `0700`
and its configuration and instructions had mode `0600`. Reapplication
reported zero changes. The same play rejected a symlinked profile home
before writing configuration.

Codex CLI 0.172.0 accepted the rendered TOML in strict mode. In two fresh
ephemeral sessions, a fixture Bazel command verified the Vault target,
arguments, and working directory and returned a dummy token. A loopback HTTP
fixture verified that Codex sent the token as a bearer header and selected
`openai-sol` on `/gateway/openai/v1/responses`. The first session completed a
text response. The second executed a harmless shell command and included its
result in the follow-up request.

Production inference awaits endpoint activation and the profile's Vault
credential. The fixture used neither a live Vault token nor a provider key.
