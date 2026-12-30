## Decisions

Pin the seven images selected by the upstream Harbor chart with Trivy disabled. Check the inventory against that archive so the image publisher can be reviewed and built independently of the Flux release.

## Risks

A matching tag alone cannot prove digest equality. Compare the application render with these pins when validating the two changes together.
