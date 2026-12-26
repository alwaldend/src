## MODIFIED Requirements

### Requirement: Installed application discovery

The launcher SHALL enumerate enabled launcher activities for the current
Android user through the package manager and store each eligible package's
label. The launcher SHALL refresh its application list when Android reports
package additions, removals, changes, or shortcut changes.

#### Scenario: Install or remove a package

- **WHEN** Android reports an added, removed, or changed package for the current user
- **THEN** the launcher SHALL add, drop, or refresh that package's row without
  a restart.

#### Scenario: Disable a package or its last enabled launcher activity

- **WHEN** a package has no enabled launcher activity when the launcher opens
  or when Android reports a package change
- **THEN** the launcher SHALL omit that package even when Show hidden apps is enabled.

#### Scenario: Re-enable a launcher activity

- **WHEN** Android reports that a package again has an enabled launcher activity
- **THEN** the launcher SHALL make the package available on the home screen without a restart.
