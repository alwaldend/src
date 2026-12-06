## Offline verification

Bazel validated the standalone AppRole, the shared Vault Terraform root,
the llama rental configuration, and both OpenSpec workspaces. The rental
fixture exercised the image pin and context input validation with a module
override because Terraform cannot mock the nested Vast.ai offer list.
The shared module has separate provider CLI acceptance coverage.

Live AppRole creation, credential installation, rental and inference are
pending operator authorization.

The HTTPS update passed the mocked Vault login and output assertions, the
standalone AppRole validation, and the shared proxy startup workload test.
