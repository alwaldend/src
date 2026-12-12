## Design

Keep each image's upstream pin, targets, and README in its definition
directory. Preserve the external repository names and fetched filenames.
Keep the Talos CLI toolchain with the third-party binary.

Move the publishing package and its Terraform root together.
Use the Images AppRole, folder and dedicated publishing state. Preserve
the old bucket and state separately during the transition.
