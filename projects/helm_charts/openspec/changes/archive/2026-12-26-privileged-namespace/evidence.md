# Offline verification

The empty chart failed the new render test. After adding the template and
schema, `bazel test //projects/helm_charts:all` passed. The packaged chart
rendered one retained Namespace each for `traefik` and `metallb-system`
with only enforcement overridden. Missing, invalid, reserved and release
namespace names failed rendering. No cluster was contacted.
