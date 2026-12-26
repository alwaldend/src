## Decision

Keep the Terraform resource, release name and namespace. Pass only
installation-specific values to the local package. Render its admission
policy with the same ports as the upstream chart.
