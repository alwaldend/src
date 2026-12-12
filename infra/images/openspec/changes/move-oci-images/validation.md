# Offline verification

Verification used the publication rules and independent mirror inputs
from [PR #272](https://forgejo.alwaldend.com/alwaldend/src/pulls/272).

Compared the four inventories with the original packages. All 15 OCI
repository, tag and digest triples and all four Helm records matched.
The Flux Terraform launcher contains the four image inventories and the
three chart inventories the workload root reads.

The eight chart commands and four OCI publication rules separate Helm
and ORAS. An offline AL substitute exercised each OCI executable with
both adjacent runfiles and an explicit runfiles directory. The launchers
forwarded arguments and propagated a nonzero exit status. The Forgejo
configurations select the Images AppRole for OCI and the existing
third-party role for charts. Only the Forgejo login and package writer
groups reference the new service entity. Flux and Vault passed offline
Terraform validation. The Forgejo launcher builds with the existing
direct entity lookup.

The rendered Images page lists the four packages and is linked from the
chart and workload documentation.

No permissions were deployed and no registry uploads were attempted.
