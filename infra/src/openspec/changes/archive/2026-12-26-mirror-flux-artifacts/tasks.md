## 1. Add artifact transfer

- [x] 1.1 Declare pinned upstream charts and images and verify their digests.
- [x] 1.2 Build both targets, verify the staged chart archives and a copied multi-platform image index, and verify that push rejects missing inputs before contacting Forgejo.

## 2. Support independent artifact transfers

- [x] 2.1 Accept chart-only and image-only inventories alongside combined inventories.
- [x] 2.2 Exercise both inventory types and rejection of empty and invalid inputs.
- [x] 2.3 Support staging and publishing images in one invocation and check preflight failures.

## Archive review

Both Flux chart packages and the flux and flux_operator OCI image definitions
have separate publication rules and scoped AppRoles.
