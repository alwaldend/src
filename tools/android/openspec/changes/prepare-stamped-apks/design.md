## Decisions

The manifest action reads the stable workspace status file for stamped
builds. The tool orders weekly version codes by ISO week and patch.
App targets supply their AppRoles. Local signing retrieves each existing app
key through AL and invokes Android SDK `apksigner`.

The manifest rule appends `.nightly` to the application ID for AL's nightly
channel. Nightly codes use AL's `STABLE_NIGHTLY_DATE` as a `YYYYMMDD` integer.
The compiled component classes keep their existing namespace.
