# module-3-taxi-service Specification

## Purpose

Module 3 trains and deploys a taxi fare model for batch predictions and an
interactive prediction form.

## Requirements

### Requirement: Taxi fare prediction service

The Module 3 application SHALL provide the existing health, batch prediction,
and prediction form routes.

#### Scenario: Start independent instances

- **WHEN** two applications start with separate predictors
- **THEN** each instance loads and uses its own predictor

### Requirement: Module 3 runner and tests

Each Module 3 pipeline job SHALL select the `k8s` runner tag, and the test
job SHALL propagate the result from pytest.

#### Scenario: Run the test job

- **WHEN** GitLab starts the test job
- **THEN** the locked CI command runs the Module 3 suite through the pytest Python API with synthetic data

### Requirement: Taxi model build

Bazel SHALL train the fare model from the pinned course dataset archive and
supply the build output to the service.

#### Scenario: Evaluate the trained model

- **WHEN** the trainer runs from Bazel or the GitLab train job
- **THEN** it makes a deterministic train/test split of valid trips, fits on training rows, and logs RMSE, MAE, and R² from predictions on held-out rows

#### Scenario: Launch through Bazel

- **WHEN** Bazel builds and runs the service
- **THEN** the application loads the model produced by the training target

#### Scenario: Missing model

- **WHEN** the application starts without a model at the configured path
- **THEN** startup fails and reports the required model path

### Requirement: GitLab training dataset

The GitLab train job SHALL download the pinned dataset from the configured S3
bucket on protected branches and publish the resulting model to that bucket under
`module_3/models/$CI_COMMIT_SHA/model.pkl` through a create-only S3 request.

#### Scenario: Train on a protected branch

- **WHEN** GitLab starts the train job on a protected branch
- **THEN** the job verifies the downloaded CSV digest before training and uploads the model to the commit-specific key

#### Scenario: Model already exists

- **WHEN** S3 rejects the write because the commit's key already exists
- **THEN** the train job preserves and reuses the existing object

#### Scenario: S3 upload fails

- **WHEN** the upload fails for a reason other than the object already existing
- **THEN** the train job fails

### Requirement: Release deployment

The build job SHALL publish a source archive with
`uv.lock` as a GitLab artifact. On protected branches, the manual deploy
job SHALL use that artifact from the same pipeline after the train job succeeds.
Ansible SHALL install the app, its locked runtime dependencies, and the
commit's S3 model on the configured VM. It SHALL use
the pinned SSH host key, serve the release through
systemd, and retain the Ansible log regardless of the job outcome. The
pipeline SHALL complete without waiting for a manual deployment.

#### Scenario: Build the source archive

- **WHEN** the build job succeeds
- **THEN** GitLab retains the source archive containing `uv.lock` for deployment

#### Scenario: Activate a healthy release

- **WHEN** Ansible starts the service with the new release
- **THEN** the deploy job succeeds after the local HTTP health endpoint responds
- **AND** the deploy log contains the status of `mlops-module-3.service` and the JSON response from a sample prediction request

#### Scenario: Activation fails

- **WHEN** the new service fails to start or becomes unhealthy during deployment
- **THEN** the deploy job fails and GitLab retains the Ansible log

#### Scenario: Restore the previously installed release

- **WHEN** activation fails after switching from an existing release
- **THEN** CI restores the previous symlink target, restarts the service, and checks its health using the installed venv and model
- **AND** the deploy job returns the original failure
