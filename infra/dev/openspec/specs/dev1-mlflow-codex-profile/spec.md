# dev1-mlflow-codex-profile Specification

## Purpose

The dev1 MLflow profile sends Codex requests through the AI Gateway with a
token retrieved from Vault at runtime.

## Requirements

### Requirement: Dev1 provides an isolated MLflow Codex profile

The workstation deployment SHALL install a separate Codex home for MLflow and
select the MLflow AI Gateway's OpenAI Responses route. The home SHALL use the
workstation's managed Codex settings and instructions, and SHALL obtain its
MLflow bearer token at runtime from Vault through the existing development
AppRole.

#### Scenario: Start a Codex session through the gateway

- **WHEN** the dev1 user starts a new session using the MLflow Codex home and the configured endpoint and token are available
- **THEN** Codex sends Responses requests through MLflow using the selected endpoint and bearer token
- **AND** the session uses the MLflow home's conversation state
