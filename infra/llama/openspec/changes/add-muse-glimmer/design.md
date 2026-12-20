## Decisions

Use the publisher's baked Q4_K_M text model without a separate adapter.
Select it with TF_VAR_model so future rentals keep their existing default.
Changing the bootstrap model on an existing rental requires replacement.

Select the checksum-pinned BF16 projector by the active Muse repository.
Reuse the role's vision verification and rollback without replacing the rental.

Use one b13528 release for the server, CUDA archive and UI. Terraform
provisions the rental with the native image. Ansible installs the same
Bazel-verified server archive for every profile, checks GPU detection
before activation and uses the image's CUDA libraries.
