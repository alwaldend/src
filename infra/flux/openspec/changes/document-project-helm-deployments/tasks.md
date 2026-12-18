## 1. Describe remote Helm deployments

- [x] 1.1 Document the project workflow and platform controls in the Flux
      README. Trace a chart revision to its remote namespace and check the
      example against the pinned controllers and Forgejo permissions.
- [x] 1.2 Check the rendered example and run the Flux OpenSpec validation
      suite to verify the documentation change.
- [x] 1.3 Illustrate how two project charts reach separate clusters through
      central Flux. Check both themes and the links on the rendered page.
- [x] 1.4 Verify the shared repository, Terraform bootstrap and Vault in both
      themes. Show each HelmRelease deploying to its app and OIDC connecting
      the central cluster to each target cluster.
- [x] 1.5 Trace the shared branch through the FluxInstance sync and each
      project's chart selection. Check ownership, namespaces and the two
      OIDC issuers against the guide in both themes.
