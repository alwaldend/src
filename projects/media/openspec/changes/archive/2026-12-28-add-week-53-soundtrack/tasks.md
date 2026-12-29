## 1. Soundtrack

- [x] 1.1 Store the supplied recording under the week 53 production and document retrieval and credits.
- [x] 1.2 Verify the downloaded bytes and decoded audio, and check that the existing scenes still stand alone.

## Verification

The standalone target initially failed to resolve. After the manifest
update it returned the original 9,211,396 bytes. Both full stereo
decodes produced the same SHA-256 over 32-bit floating-point PCM.
Both Blender scene tests passed and the four scene and still files
matched the previous versions.
