## 1. Site integration

- [x] 1.1 Add site graph companion targets and inspect Mermaid, SVG, and WebP
      outputs generated from the actual site root.
- [x] 1.2 Register the analyzer landing and documentation; build the site and
      inspect its landing, reference page, project index, and Bazel taxonomy.
- [x] 1.3 Run site and DNS validation with local delivery checks and record
      evidence in the analyzer's verification report.

## 2. Diagram scope and dark raster

- [x] 2.1 Check the displayed nodes and edges against Bazel's independent DOT
      output and identify why the initial view stopped before site content.
- [x] 2.2 Expand the site overview to depth eight, expose a dark WebP companion,
      and document the remaining graph filters.
- [x] 2.3 Inspect the rendered dark image, validate the candidate, and prepare
      the updated change for repository delivery.

## 3. Non-tool build inputs

- [x] 3.1 Verify that the updated analyzer retains build inputs, excludes tools,
      and supports a local external-leaf preview without changing the site's
      default external visibility. Publication was initially withheld and subsequently authorized.

## 4. Ownership mindmap companion

- [x] 4.1 Reuse the existing depth-eight site JSON capture for an explicitly
      grouped mindmap and shared-palette SVG/dark WebP companion targets.
- [x] 4.2 Build and inspect the candidate outputs and site documentation, naming
      the mindmap's ownership semantics. Hand the completed revision to the authorized repository delivery workflow.

## Archive review

The site BUILD defines depth-eight companion diagrams and reuses the captured
graph for the ownership mindmap without adding a site dependency.
