## Why

Dev1 needs a dedicated Codex home for sessions routed through the MLflow AI
Gateway. The profile lets a new session use the gateway with its own settings
and conversation state.

## What Changes

- Manage an isolated `~/.codex-mlflow` home for the dev1 workstation user.
- Use MLflow's OpenAI Responses route and default to the `openai-sol` endpoint.
- Read an MLflow bearer token from Vault through Codex command authentication.

## Capabilities

### New Capabilities

- `dev1-mlflow-codex-profile`: An opt-in Codex home that uses the MLflow AI Gateway.

### Modified Capabilities

## Impact

The dev1 Codex configuration gains a `codex_mlflow` deployment tag. Usage
requires an enabled gateway endpoint and a Vault-backed MLflow access token.
