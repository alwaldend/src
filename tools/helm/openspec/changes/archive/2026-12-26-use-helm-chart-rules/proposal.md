## Why

Three chart owners repeat archive setup. A chart with dependencies can also
report the last dependency as its own package.

## What Changes

- Compose the existing chart rule and deterministic tar packaging.
- Keep the chart's own archive separate from bundled dependencies.

## Capabilities

### New Capabilities

- `chart-packaging` provides a reusable offline chart archive target.

## Impact

Bazel callers can supply a chart directory and dependency labels. Existing
external chart imports continue to use the same provider.
