## Decisions

The manifest action reads the stable workspace status file for stamped
builds. The tool orders weekly version codes by ISO week and patch.
App targets supply their AppRoles. The signer uses Android SDK Build Tools
to generate APK signatures through the Android signing library's KMS
extension. The Vault Transit provider shares the request implementation
with F-Droid index signing. Each app supplies its original public certificate
and uses a separate Transit key for release signing.

The manifest rule appends `.nightly` to the application ID for AL's nightly
channel. Nightly codes use AL's `STABLE_NIGHTLY_DATE` as a `YYYYMMDD` integer.
The compiled component classes keep their existing namespace.
