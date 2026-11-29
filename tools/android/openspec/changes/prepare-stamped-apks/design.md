## Decisions

The manifest action reads the stable workspace status file for stamped
builds. The tool derives the Android version code from the ISO week and the
nightly date or release patch. App targets supply their AppRoles. Local
signing retrieves each existing app key through AL and invokes Android SDK
`apksigner`.
