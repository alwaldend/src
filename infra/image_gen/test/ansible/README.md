# Profile workflow installation

`bazel test //infra/image_gen/test/ansible:assets_test` runs the real packaged
deployment playbook with the `workflows` tag against a disposable local-only
inventory for every configured profile. NoobAI, Ming-Image, MOSS-Image-heal and Qwen-Image-2.1
also exercise model installation with small local downloads, packaged first-party node
sources, and a fixture API and restart command. NoobAI uses a local Git
repository for its external node pack. Python dependency
installation and Vulkan discovery are disabled only in this fixture. It verifies that the installed native
JSON and App contents exactly match their generated sources, and emits a
`profile-workflows.json` receipt. For Anima and both MOSS profiles it
compares all 92 installed OpenPoses files with their packaged contents and
checks that the deployment preserves an existing upload.
Workflow-only cases skip model downloads and service operations. All cases run
offline without Vault. The shared role's separate local
fixture covers model destinations, Git pins, source updates and idle protection.
