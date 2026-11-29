## Implementation

- [x] Import the service and tests from the recorded revision.
- [x] Verify app startup, prediction, lint, and the pytest CI job.
- [x] Verify that the GitLab configuration selects the Kubernetes runner.
- [x] Verify the class-based app and Gunicorn launcher.
- [x] Remove the course CSV from the checkout.
- [x] Publish and verify the compressed CSV and dataset archive.
- [x] Build the model through Bazel and serve a prediction with the output.
- [x] Verify the GitLab training command downloads the dataset and emits a model.
- [x] Verify that application startup fails when the model is missing.
- [x] Use Skylib's `run_binary` to build the model and verify the output digest.
- [x] Implement the async context manager on `TaxiApplication` and verify startup and shutdown.
- [x] Serve the FastAPI app through Gunicorn's Python API and verify its routes.

The locked CI command passed Flake8, Black, Ruff, and nine pytest cases,
including the independent app instances. GitLab CI Lint resolved all four
jobs with the `k8s` runner tag on protected `master`.

The train command checked the S3 dataset digest and produced `out/model.pkl`.
Gunicorn served the health, prediction, and form routes using the Bazel model.
The model built with `run_binary` matched the original model digest. The
application context released the model on shutdown and rejected startup
with a missing model path. The import quality check resolves Gunicorn's
application module using the same pinned dependency as the launcher.
