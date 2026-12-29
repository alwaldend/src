## Decisions

Move the obsolete instance to a temporary Terraform address for retirement. Keep the existing lifecycle guard on the shared repository collection and remove the temporary address once the migration has applied.

## Verification

On 2026-12-29 the Docker Hub root created the public ComfyUI repository.
After the replacement manifest matched, a state-only move isolated the
former repository with zero remote changes. A second reviewed apply deleted
that repository alone. The shared lifecycle guard stayed in force. The
temporary address is gone, the full plan reported no changes and fresh
Docker Hub repository and tag requests returned 404 for the old name.
