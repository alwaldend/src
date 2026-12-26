## 1. Authoring guidance

- [x] 1.1 Define regular diagrams in the Mermaid skill and add an offline evaluation case.
- [x] 1.2 Render the Forgejo push-mirroring diagram in that style.

## 2. Shared diagram declaration

- [x] 2.1 Add the `mermaid_diagram` macro and migrate maintained non-blog diagrams.
- [x] 2.2 Make the macro the default in the Mermaid skill and update its evaluation cases.
- [x] 2.3 Build all four Forgejo variants and validate migrated consumers and the skill.

## 3. Canonical diagram targets

- [x] 3.1 Remove the diagram aliases and site WebP wrapper, and verify the documented targets and blog asset.

## 4. Conversation preview

- [x] 4.1 Document the dark WebP default for inline previews and validate the added evaluation case.
- [x] 4.2 Require an inline render after a requested diagram edit and validate the skill.

## 5. Layout preservation

- [x] 5.1 Require user approval for additional layout changes and validate the skill.

## Diagram review

- [x] Document the site preset and reuse its rendered SVGs for WebP capture.

## Archive review

Mermaid guidance specifies LR diagrams, preview and approval. The infra/dev
package declares paired diagram targets.
