## Decisions

Import the course app and tests from revision
`e09961cc317df567ac6890538d00ebda10fe58e6`. Preserve the request schema,
prediction feature order, and form behavior. Remove Russian comments and use
English source docstrings.
[Course source](https://mlops-rc.gitlab.yandexcloud.net/mlops-yandex-practicum/module-03/final-raw-taxi-app/-/tree/e09961cc317df567ac6890538d00ebda10fe58e6)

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
template. The test job calls `pytest.main` in the locked uv environment with
synthetic fixtures. On protected refs, the train job downloads the versioned
compressed CSV from S3 with boto3 and the configured AWS environment variables,
verifies its SHA-256 digest, and passes the file to the trainer. GitLab
collects the resulting `out/model.pkl` as a job artifact.
