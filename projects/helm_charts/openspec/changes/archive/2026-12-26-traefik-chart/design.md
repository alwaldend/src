## Decisions

Use the upstream dependency's HTTPS port values for the DaemonSet and
the admission checks. Include the release namespace in both cluster-wide
resource names and restrict the binding to that namespace. Keep the
namespace lifecycle outside the chart.

Require the caller's pinned image. Helm 4 can drop nested null defaults
when no dependency values are supplied, restoring the upstream HTTP
listener. Reject a populated `traefik.ports.web` in the wrapper schema.
