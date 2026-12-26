# collection-planning Specification

## Purpose

Describe intended collection changes from editable configurations, captured native resources and stored path bindings without modifying any input or collection.

## Requirements

### Requirement: Planning uses supplied values without I/O

Planning SHALL accept desired configurations, a native snapshot and stored state, return a deterministic protobuf execution plan with a path-based report, and leave inputs unchanged. Callers MUST provide all three inputs and own their freshness.

#### Scenario: Backend already stopped

- **WHEN** the caller supplies captured native values and loaded configurations after closing its collection
- **THEN** planning returns the same plan on repeated calls without native or filesystem access

#### Scenario: Missing required input

- **WHEN** a required input is absent
- **THEN** planning returns an error and no partial plan

#### Scenario: Returned payload ownership

- **WHEN** a caller edits returned deck settings, note-type fields/templates and member IDs, note content, card assignments or binding messages
- **THEN** the supplied configs, native snapshot and stored state remain unchanged

#### Scenario: Plan changes to an existing database

- **WHEN** edited and new note declarations are planned repeatedly
- **THEN** each plan describes the same pending changes while database contents and bindings remain unchanged and no database copies are created

### Requirement: Planning preserves path ownership

Planning SHALL resolve explicit moves through stored bindings, report additions, updates, deletions and moves of managed resources, and reject requests that would damage unmanaged references. Untracked resources and resident filtered cards MUST remain unmanaged.

#### Scenario: Explicit note move

- **WHEN** a bound note is moved through a declaration
- **THEN** its report identifies the source and destination paths without deleting or recreating its native identity

#### Scenario: Untracked native resources

- **WHEN** native resources have no stored binding
- **THEN** omission from configs does not plan their deletion

#### Scenario: Empty deck targeted by an untracked template

- **WHEN** an untracked native note-type template targets a managed normal deck with no cards
- **THEN** planning rejects removal or conversion of that deck while leaving the unmanaged template unchanged

#### Scenario: Cross-note-type member move

- **WHEN** a move attempts to transfer a field or template to another note-type file
- **THEN** planning rejects the request without reusing a destination member's identity or ordinal

#### Scenario: Conflicting move

- **WHEN** a move targets another bound resource
- **THEN** plan and apply reject the request before resource or binding mutation and leave configuration sources unchanged

### Requirement: Native generation remains deferred

Planning SHALL compare declared content and existing normal-card destinations without applying native methods or simulating card generation and normalization.

Reports SHALL include known card-assignment changes and mark native generation as deferred without predicting exact generated-card counts. Native normalization and final template/generation validation SHALL remain with Anki during execution.

#### Scenario: New note

- **WHEN** a valid note is declared without an existing binding
- **THEN** the plan reports the new note and marks generated-card effects as deferred

### Requirement: Planning prepares execution data

The plan SHALL contain native operation payloads, resolved member mappings, desired bindings and expected stored state. Internal runtime models SHALL remain private to the planning package. Execution SHALL NOT require config resolution or native resource discovery.

#### Scenario: Detached plan

- **WHEN** the caller serializes and decodes a prepared plan
- **THEN** it contains the same ordered operations and binding references without the planning package's runtime models

#### Scenario: New referenced objects

- **WHEN** a note and a template reference a note type and deck created in the same plan
- **THEN** prepared references use configuration paths and proposed bindings contain no fabricated native IDs

#### Scenario: Converged collection

- **WHEN** desired values already match the supplied snapshot and stored bindings
- **THEN** the report and all native operation lists are empty

### Requirement: Native member drift preserves identity

Planning SHALL match stable native member IDs when available and original stored member names otherwise, without identifying current members through stale ordinals. Explicit member renames SHALL retain their source identity. Conflicting member mappings SHALL fail before returning a plan.

#### Scenario: Native member reordering

- **WHEN** fields or templates are reordered in Anki after their state is recorded
- **THEN** the plan maps desired members to their current native ordinals without exchanging their identities

#### Scenario: Removed stable member

- **WHEN** a saved stable member ID is absent from the supplied native type
- **THEN** its former ordinal does not claim another surviving member

#### Scenario: Resident filtered cloze cards

- **WHEN** a tracked cloze note has resident filtered cards at any cloze ordinal
- **THEN** planning rejects replacement or removal of its shared template, while permitting an explicit rename that preserves its original native template mapping

### Requirement: Empty namespace convergence

The planner SHALL treat absent and explicitly empty resource tables as the same empty binding set without mutating the supplied state.

#### Scenario: No declared resources in an empty namespace

- **WHEN** a native snapshot has only untracked resources, the desired configs declare no resources, and stored state has an absent or empty resources table
- **THEN** planning reports no changes and retains the original captured expected state

### Requirement: Tracked resource name reuse

The planner SHALL allow desired names vacated by tracked deck or note-type deletions or renames while protecting untracked native names.

#### Scenario: Replace a tracked note type at a new path

- **WHEN** a tracked note-type declaration is removed and a new unbound file declares the same name
- **THEN** planning releases the tracked name, deletes its old binding and prepares a new note type without claiming an untracked object

#### Scenario: Replace a tracked deck at a new path

- **WHEN** a tracked deck declaration is removed and a new unbound declaration uses its title
- **THEN** planning releases the tracked title and prepares a replacement without claiming an untracked deck

### Requirement: Case-insensitive deck dependencies

Prepared deck operations SHALL order every declared parent before its descendants using the same case-insensitive names as parent resolution.

#### Scenario: Mixed-case parent and child declarations

- **WHEN** a child references its declared parent with different letter casing
- **THEN** its parent is prepared first and native execution creates no duplicate parent

### Requirement: Required native decks retain their bindings

Planning SHALL reject deletion of a tracked native default deck with ID 1,
including after it has been renamed. Plan and apply SHALL reject the request
before native mutations or stored-binding changes and SHALL preserve input
configurations.

#### Scenario: Remove a tracked default deck declaration

- **WHEN** the configuration omits the tracked deck whose native ID is 1
- **THEN** planning and apply report that the required deck cannot be removed,
  without performing unrelated requested creations or discarding its binding
