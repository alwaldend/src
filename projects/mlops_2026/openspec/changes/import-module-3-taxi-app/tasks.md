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
- [x] Publish the CI model to its commit-specific S3 key and verify retries preserve the existing object.
- [x] Set uv to copy files on the Kubernetes runner and validate the GitLab pipeline definition.
- [x] Wire the Vault-backed deployment credential and pin the VM host key.
- [x] Verify that the source archive includes `uv.lock` and stages the release virtual environment.
- [x] Verify Ansible activation, health check failure, and CI-triggered symlink rollback against a local fixture.
- [x] Verify that the test-stage build publishes the source archive and the deploy job uses it.

The locked CI command passed Flake8, Black, Ruff, and nine pytest cases,
including the independent app instances. GitLab CI Lint resolved all four
jobs with the `k8s` runner tag on protected `master`.

The train command checked the S3 dataset digest and produced the model.
Gunicorn served the health, prediction, and form routes using the Bazel model.
The model built with `run_binary` matched the original model digest. The
application context released the model on shutdown and rejected startup
with a missing model path. The import quality check resolves Gunicorn's
application module using the same pinned dependency as the launcher.

Pipelines 12005 and 12006 passed with uv's copy fallback. GitLab CI Lint
accepted explicit copy mode on protected `master`. The train command
uploaded the Bazel-equivalent model to a test S3 endpoint at the
commit-specific key, preserved the existing object on retry, and failed
when the endpoint denied the upload.

The Vault and GitLab applies added the deployment key, its read grant, and
the four protected variables. GitLab CI Lint resolved `deploy` as an
optional manual job and `build` in the `test` stage. The replacement VM
accepted the Vault deployment key with its host key pinned, and the
`ubuntu` account passed the passwordless sudo check.

In the local deployment fixture, the deploy entry point consumed the
build artifact with the exact `uv.lock`. The playbook installed uv from
PyPI, provisioned Python and the venv, and activated the healthy release.
The unhealthy deployment failed after CI restored and checked the previous
symlink target. Rollback reused the installed model. The Ansible log
omitted the signed model URL.

The pinned full uv deploy image contains `ssh`, `scp`, and `sftp`. The
shared CI command selects `dev` for the standard jobs and `deploy` for the
manual deployment through `MODULE_3_CI_GROUP`.
