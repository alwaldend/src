# injector-dictionary-configuration Specification

## Purpose

AL injector calls group named resources by type and evaluate dependencies in
the order each resource declares.

## Requirements

### Requirement: Named injector resources

Each built-in injection group SHALL expose `res` as a dictionary keyed by resource name. Resource configuration values, including env, SHALL remain structured objects.

#### Scenario: Named environment injection

- **WHEN** AL selects an injection group containing named KV and environment resources
- **THEN** the injector evaluates the selected resources and supplies the expected environment to the child without fetching unselected groups

### Requirement: Ordered dependency references

The injector SHALL evaluate dependencies in the declared dependency list order, independently of resource dictionary insertion order.

#### Scenario: Last dependency selection

- **WHEN** a resource lists dependencies in reverse lexical order and uses Last in its template
- **THEN** Last selects the final declared dependency

### Requirement: Flat named resource-type maps

`al_inject` SHALL derive each resource type from a `res_<type>` map suffix.
It SHALL preserve ordered `deps` and generic `data` separately and retain
provider-specific settings in `args`. It SHALL reject duplicate resource names
and non-dictionary settings. The group name SHALL default to its Bazel target
name unless `config_name` overrides it.

#### Scenario: Resource metadata and typed names

- **WHEN** a consumer builds flat groups containing ordered dependencies, Vault metadata and typed process/OIDC names
- **THEN** Vault settings remain in each resource’s arguments, dependency order is preserved and typed name fields remain inside their type settings

#### Scenario: Duplicate or scalar entries

- **WHEN** two type maps use the same resource key or an entry is a scalar
- **THEN** package loading rejects the invalid declaration with a specific diagnostic

#### Scenario: Resource namespace and call attributes

- **WHEN** a caller supplies res_<type> maps alongside labels, extends or substitutions
- **THEN** the macro derives each resource type from its attribute suffix and forwards the other call attributes without consuming them
