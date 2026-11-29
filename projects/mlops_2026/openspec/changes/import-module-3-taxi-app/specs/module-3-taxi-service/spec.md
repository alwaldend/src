## ADDED Requirements

### Requirement: Taxi fare prediction service

The Module 3 application SHALL provide the existing health, batch prediction,
and prediction form routes.

#### Scenario: Start independent instances

- **WHEN** two applications start with separate predictors
- **THEN** each instance loads and uses its own predictor

### Requirement: Module 3 runner and tests

Each Module 3 pipeline job SHALL select the `k8s` runner tag, and the test
job SHALL propagate the result from pytest.

#### Scenario: Run the test stage

- **WHEN** GitLab starts the test job
- **THEN** the locked CI command runs the Module 3 suite through the pytest Python API with synthetic data

### Requirement: Taxi model build

Bazel SHALL train the fare model from the pinned course dataset archive and
supply the build output to the service.

#### Scenario: Launch through Bazel

- **WHEN** Bazel builds and runs the service
- **THEN** the application loads the model produced by the training target

#### Scenario: Missing model

- **WHEN** the application starts without a model at the configured path
- **THEN** startup fails and reports the required model path

### Requirement: GitLab training dataset

The GitLab train job SHALL download the pinned dataset from the configured S3
bucket on protected refs and publish the resulting model as a job artifact.

#### Scenario: Train on a protected ref

- **WHEN** GitLab starts the train job on a protected ref
- **THEN** the job verifies the downloaded CSV digest before training and saves the model as a job artifact
