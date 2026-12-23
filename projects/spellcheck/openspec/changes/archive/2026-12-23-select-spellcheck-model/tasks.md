## 1. Model picker

- [x] 1.1 Cover the settings flow on Android.
- [x] 1.2 Add the picker and explain mirroring.
- [x] 1.3 Verify model file management, the editor and selection workflows.

## Verification

The previous APK lacked Settings. On Android 15 the smoke test covered the
system file picker, adding a sample twice, selecting it, reopening Settings,
removing it, restoring No model and returning to the unchanged draft.
The editor and selection actions passed. A force-stop and relaunch retained
the selected file. Removal left the seven-byte sample intact in Downloads.
The sample tests file management only.
