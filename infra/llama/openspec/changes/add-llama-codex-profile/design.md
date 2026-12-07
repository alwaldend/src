## Context

The rental module provides the public address after the provider observes the port mapping. The existing web login is generated before the rental starts and is already enforced by Caddy.

## Decisions

- Store the observed URL in a separate Vault entry managed with the rental. This avoids a dependency cycle with the web login.
- Export the profile inputs with a named Vault identity so the dev Ansible package can compose them with its own SSH identity.
- Start Codex through a llama-owned target that supplies Basic authentication and preserves T3's working directory and arguments.
