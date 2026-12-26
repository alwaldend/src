## 1. Repo integration

- [x] 1.1 Exercise manifest selection, synchronization and failure handling.
- [x] 1.2 Implement the repository rule and verify the external checkout.
- [x] 1.3 Document GrapheneBook usage and validate the workspace.

The local checkout fixture reproduced a failed self-fetch with the packaged
client. The archive patch skips Git checks for the absent client repository.
The fixture then verified the linked source, resolved revision and failure
on a missing project. The full GrapheneOS tree was not fetched.

## 2. Reproducible fetch

- [x] 2.1 Test two independent fetches, branch movement and invalid locks.
- [x] 2.2 Validate the lock, verify checkout revisions and strip metadata.
- [x] 2.3 Compare outputs and report reproducibility only after validation.

The cache-disabled fixture compared two repository outputs after a branch
advance and checked the pinned content, link, copy and absence of metadata.
Standalone initialization also exposed a write to the packaged client's
trace path. Disable Repo tracing so the client archive stays read-only.

## 3. Native configuration

- [x] 3.1 Test native submanifests, revisions, and rejection of stale locks.
- [x] 3.2 Generate a standalone lock with the shared extension and Repo.
- [x] 3.3 Verify the lock check and the independent fetch fixture.

The fixture changed the child manifest commit. Fetch rejected the stale
lock before sync and returned the new source after regeneration.

## 4. Lock target

- [x] 4.1 Expose the resolved manifest, updater and freshness test through repo_lock.

## 5. Patched checkout

- [x] 5.1 Apply patches after revision verification and expose a cache input covering the lock and patches.

The consumer fixture verified a shallow checkout and changed patches
against an unchanged manifest. A separate local consumer applied both
GrapheneBook patches to the release files and matched the expected contents.

## Archive review

repo_repository checks expected revisions and stale manifests and emits
checkout.lock with patch contents.
