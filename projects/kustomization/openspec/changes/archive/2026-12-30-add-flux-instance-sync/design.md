## Decisions

Give each Kustomization its own manifest target and restrict visibility to its consumers. The server CA base generates a ConfigMap from a local projection of the public certificate in the data project. Bazel checks this copy because Kustomize disallows file references outside the base.

Keep the root package for documentation. The Flux project owns the bootstrap and references both bases by relative path.
