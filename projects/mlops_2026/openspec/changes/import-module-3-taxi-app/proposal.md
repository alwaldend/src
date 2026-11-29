## Why

Module 3 needs the course taxi fare service and tests in its GitLab
pipeline. The available Kubernetes runner selects jobs tagged `k8s`.

## What Changes

- Import the course service and preprocessing tests.
- Load the prediction model through a FastAPI application factory.
- Run the imported tests through pytest's Python API on the Kubernetes runner.
- Build the prediction model from the course dataset through Bazel.
- Supply the dataset through a pinned Bazel archive and fetch it from S3 in
  the GitLab training stage.

## Capabilities

### New Capabilities

- `module-3-taxi-service` provides the taxi fare HTTP service and its verification.

## Impact

The Module 3 uv project installs the service alongside its CI command.
