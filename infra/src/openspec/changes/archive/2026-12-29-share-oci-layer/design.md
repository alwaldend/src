## Decisions

Wrap `pkg_tar` and reuse the compressor from the registered OCI toolchain. Check actual tar contents for all modes and compare the three worker manifests against the pre-migration build at `649bb7f6b`. Keep image publication with `infra/images`.
