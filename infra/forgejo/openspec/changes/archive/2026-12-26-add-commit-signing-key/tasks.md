## 1. Bootstrap and wiring

- [x] 1.1 Implement in-memory key bootstrap with create-only Vault storage; verify isolated CLI and Terraform acceptance.
- [x] 1.2 Wire setup provisioning, Vault injection, and SSH signing configuration; verify packaging and Terraform formatting.

## 2. Deployment and delivery

- [x] 2.1 Implement optional pair installation in the shared role; verify actual Forgejo signing and unchanged deployment in the role fixture.
- [x] 2.2 Document operator sequencing and limitations, run repository quality and semantic lint, and prepare the reviewed source-only candidate for publication.

## 3. Correct command ownership

- [x] 3.1 Consume the neutral Vault SSH key tool and keep the provisioner acceptance fixture under infra; verify its actual Terraform execution and packaged runfiles, then refresh documentation and candidate checks.

## 4. Publish the public signing key

- [x] 4.1 Declare public-only publication alongside the private key bootstrap, including backfill for existing installations.

## Archive review

The signing fixture covers cache refusal and public-key publication. Ansible
checks existing key identity and forgejo.ini enables SSH signing.
