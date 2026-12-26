## Context

The launcher renders an app list persisted in DataStore. A package change
can leave a stale entry when the package query returns no activity.

## Decisions

- Use the same enabled-only package manager query for enumeration and
  individual package refreshes. Android evaluates the application and activity
  enabled settings, including overrides of their manifest defaults.
- Reconcile the stored list before composing the home screen. For package
  changes, update the row when a launcher activity resolves and remove the row
  otherwise. Handle callbacks for the current Android user for the activity's
  lifetime so changes in system settings can refresh the list.

## Risks / Trade-offs

A disabled package leaves the stored app list just as it does on a full
refresh. A manually hidden app can therefore reappear after Android re-enables it.
