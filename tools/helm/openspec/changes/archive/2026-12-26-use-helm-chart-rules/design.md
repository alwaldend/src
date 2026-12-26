## Decisions

Keep the existing `al_helm_chart` provider for archives, mapped sources
and dependency collections. Reuse its file mapping in a shared packaging
macro. Wrap the resulting tarball as a chart so the next consumer sees
one archive, even when the input contains several dependencies.

## Risks

A library might be mistaken for its parent or its path might change.
Check provider identity and compare the three archives with the originals.
