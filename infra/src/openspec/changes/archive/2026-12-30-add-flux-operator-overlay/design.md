## Decisions

Keep the install manifest and Kustomization together in the Bazel graph. Grant only the project package access to this file group. The license remains an updater output outside the render tree.

## Verification

The generated tests check upstream bytes. The consuming test renders the base from a staged workspace tree with default load restrictions.
