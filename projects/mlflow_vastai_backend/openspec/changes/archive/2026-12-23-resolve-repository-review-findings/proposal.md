## Why

- The MLflow worker rejects projects packaged by its own plugin
- No eligible rental leaves an MLflow run open

## What Changes

- Use canonical archive names and accept previously staged relative names.
- Close runs after definitive rejection while preserving uncertain submissions for reconciliation.

## Impact

Validate the affected entry points in projects/mlflow_vastai_backend with local checks.
