## 1. Provision the website guest

- [x] 1.1 Add the HTTPS Nanos profile and persistent mount guard.
- [x] 1.2 Add the project Terraform stage and scoped XO provisioning.
- [x] 1.3 Validate the packaged provisioning workflow and boot the HTTPS image with the persistent volume in an isolated guest.
- [x] 1.4 Match the embedded site archive layout and verify that the homepage is present at startup.
- [x] 1.5 Provision the permanent VM, verify both site names over HTTPS, and retire the temporary VM and its disks.
- [x] 1.6 Remove the preview retirement declaration, helper, and Terraform state entry. Verify a no-change plan for the permanent VM.

The cleanup apply removed only the completed `terraform_data` entry. The final
website plan reported no changes, and both site views returned HTTP 200.

## 2. Separate image releases from provisioning

- [x] 2.1 Add Bazel commands for building and releasing boot VHDs independently of Terraform.
- [x] 2.2 Verify initial deployment, replacement, repeat deployment, and preservation of the state disk in an isolated XO fixture.
- [x] 2.3 Reuse the verified VHD converter for the boot image build, state disk creation, and XO template imports.
- [x] 2.4 Replace the website VHD shell wrapper with a Bazel-built Go command.

## 3. Document the deployment

- [x] 3.1 Render and publish a diagram with separate views of the boot image build and the XCP-ng VM, including its actors.

## 4. Manage the boot image through Terraform

- [x] 4.1 Publish verified boot VDIs through Bazel and select the image by digest in Terraform.
- [x] 4.2 Have Terraform attach both disks and start the VM. Verify updates preserve the existing VM and state disk.
