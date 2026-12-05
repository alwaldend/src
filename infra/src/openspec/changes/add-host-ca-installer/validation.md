## Trust-store verification

Ran `//data/ssl/alwaldend.com:install_ca` through Bubblewrap with the host
filesystem read-only and writable trust-store directories under ignored
workspace scratch. The Ubuntu fixture used the updater from Ubuntu's
`ca-certificates_20240203_all.deb` package. The Fedora fixture used the host's
`update-ca-trust extract`.

- Both updaters produced a system CA bundle containing the root and server
  certificates. OpenSSL verified both anchors against each bundle.
- The installed files matched the first PEM certificate from each source and
  had mode 0644. The checks passed after a second run on both distributions.
- The installer rejected an unsupported distribution.
- A simulated Fedora updater failure propagated to Bazel. A rerun with the
  native updater succeeded with the certificate files already installed.
- The unprivileged installer invoked a stand-in for `sudo` with the executable
  and both certificate paths as absolute paths. The stand-in ran the installer
  as root in the Fedora fixture, and both anchors verified. Simulated sudo
  denial propagated to Bazel.
