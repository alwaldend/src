## ADDED Requirements

### Requirement: Select projects from a pinned child

The rule SHALL use Repo group selection when a child declares default groups
and otherwise keep all projects. A project BUILD overlay SHALL target a
verified checkout path.

#### Scenario: Select a project by name

- **WHEN** a child selects one project by its name group
- **THEN** the lock includes only that project and sync skips unrelated projects
- **AND** an overlay for its path can expose files inside the project

#### Scenario: Unknown project path

- **WHEN** a project overlay names a path missing from the lock
- **THEN** checkout fails without writing the overlay
