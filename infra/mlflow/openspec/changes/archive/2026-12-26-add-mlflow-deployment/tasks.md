## 1. Provisioning and deployment

- [x] 1.1 Declare the VM and HTTPS ingress using the existing AppRole and DNS.
- [x] 1.2 Package and deploy MLflow and the Vast.ai coordinator with persistent state.
- [x] 1.3 Document credential bootstrap, deployment, and project submission.
- [x] 1.4 Validate the deployment artifacts and exercise the local tracking and plugin paths.
- [x] 1.5 Provision and verify dedicated storage for tracking, artifacts, the coordinator, and Traefik.
- [x] 1.6 Replace the shared tracking login with Vault OIDC for people and bearer authentication for workloads.

## Current behavior at archive

Tracking keeps four dedicated mounts and Vault authentication. The coordinator
is now opt-in through ansible.coordinator, so the baseline distinguishes that
mode.
