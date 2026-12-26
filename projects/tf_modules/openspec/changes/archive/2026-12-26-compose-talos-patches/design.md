## Context

Talos composes strategic merge patches and generates the machine
configuration for both the NoCloud seed and later API updates.

## Decisions

Keep the installer reset and its replacement in separate patches. Load
static volume settings from YAML. Encode only dynamic host and NIC data
in Terraform. Use the existing node key as the default hostname.

The caller supplies lists of Talos documents for the cluster, each role
and individual nodes. Terraform passes each entry intact to Talos.

## Risks

An API hostname needs working name resolution at boot. Callers must also
set the cluster's intended firewall policy. Exercise both settings in
the usage example and offline provider tests.
