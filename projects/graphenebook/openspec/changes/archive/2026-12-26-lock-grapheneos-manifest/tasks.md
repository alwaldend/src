## 1. Lock GrapheneOS

- [x] 1.1 Generate the release lock and document explicit updates.
- [x] 1.2 Verify a second refresh leaves the lock unchanged.

Two updater runs produced identical XML. Repo initialized the standalone
manifest and listed all 1,062 projects without syncing the OS tree.

## 2. Shared update command

- [x] 2.1 Replace the project updater with a native manifest and a pinned submanifest.
- [x] 2.2 Verify the checked-in lock is current and preserves the release layout.

The shared updater preserved all 1,062 project definitions and file mappings.
The freshness test failed after editing the lock and passed after the update
target restored the original bytes.

## 3. Lock target

- [x] 3.1 Build the resolved lock and verify that only the update command writes the source.

Building with a stale lock preserved the edit. The freshness test failed,
then passed after the updater restored the original SHA-256 digest.

## 4. Local manifest name

- [x] 4.1 Use `repo.xml` locally and verify that the remote manifest and lock stay unchanged.

## Archive review

All 1,062 lock entries use full commit IDs. The pinned submanifest, freshness
test and update-only regeneration are documented and match the current build.
