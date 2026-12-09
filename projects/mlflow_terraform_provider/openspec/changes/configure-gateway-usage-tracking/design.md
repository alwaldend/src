## Context

MLflow exposes a usage tracking flag on create, read, and update. Enabling it associates a tracking experiment with the endpoint.

## Decisions

Treat the flag as optional and computed. Create with tracking disabled when omitted, and preserve an existing server setting on updates when omitted. Refresh the flag from MLflow so Terraform detects drift for explicitly configured endpoints. Enable tracking in the example.

## Risks

The gateway can store model input and output in traces, subject to the experiment's permissions and retention settings.
