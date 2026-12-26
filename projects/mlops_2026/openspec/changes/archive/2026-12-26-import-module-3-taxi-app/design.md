## Decisions

Import the course app and tests from revision
`e09961cc317df567ac6890538d00ebda10fe58e6`. Preserve the request schema,
prediction feature order, and form behavior. Remove Russian comments and use
English source docstrings.
[Course source](https://mlops-rc.gitlab.yandexcloud.net/mlops-yandex-practicum/module-03/final-raw-taxi-app/-/tree/e09961cc317df567ac6890538d00ebda10fe58e6) <!-- trufflehog:ignore GitLab group namespace in the course source URL. -->

`TaxiApplication` registers its methods as routes and implements FastAPI's
async lifespan context manager. It loads the model on entry and releases it
on exit. `main.py` creates the app through the factory and passes it to
Gunicorn's `BaseApplication` API. The native ASGI worker runs with lifespan
enabled.
`gunicorn>=24` is required for that worker. Tests inject a model through the
factory. The imported preprocessing tests exercise the implementation in the
training module.

The download service publishes an immutable course CSV archive. Bazel fetches
that archive and runs the trainer in a sandbox through Skylib's `run_binary`.
The service receives the resulting model through `MODULE_3_MODEL_PATH`. Run
both steps with `bazel run //projects/mlops_2026/module_3:serve`. Application
startup requires the model file.

The `k8s` tag selects a Kubernetes runner for jobs inheriting the shared
template. GitLab mounts the checkout separately from uv's cache, so jobs
set `UV_LINK_MODE=copy`. The test job calls `pytest.main` in the locked uv
environment with synthetic fixtures. On protected branches, the train job
downloads the versioned compressed CSV from S3 with boto3 and the configured
AWS environment variables, verifies its SHA-256 digest, and passes the file
to the trainer. The train job uploads the resulting model to
`module_3/models/$CI_COMMIT_SHA/model.pkl` in the configured bucket. S3
rejects attempts to overwrite the key, and later runs reuse the model.

All jobs share the `jobs` stage. The test and build jobs depend on lint,
and train waits for both. The
build job publishes a source distribution with `uv.lock`. The optional
manual deploy job waits for train, downloads the same pipeline's build
artifact, and runs
`module_3/playbook_deploy.yaml` over SSH from the Kubernetes runner on
protected branches. It selects the `deploy` dependency group through the
shared CI command and runs in the full uv image with OpenSSH.
Ansible installs uv from PyPI in a tools venv and unpacks the archive into a
pipeline-specific directory. uv installs a managed Python runtime and
creates the release venv. The locked sync installs the app and its runtime
dependencies. Ansible fetches the model using a
short-lived S3 URL. The systemd service uses the local model and listens on
loopback. Ansible switches the release, restarts the service, and checks
its HTTP health endpoint. Before switching releases, Ansible records the
previous target for the CI job. On failure, CI runs the rollback tasks to
restore that target if the failed release is still selected. Rollback
restarts and health-checks the installed release using its existing venv
and model. CI returns the original deployment failure and GitLab retains
`out/ansible.log`.

Terraform stores the dedicated Ed25519 client key in Vault and supplies
its masked encoded form to protected jobs for the `module-3` environment.
The operator read policy covers the exact Vault record. The deployment
uses the VM's pinned ED25519 host key.
