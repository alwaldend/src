## 1. Common assets

- [x] 1.1 Relocate the shared assets and update Hugo, application, and Mermaid consumers.

## 2. Forgejo

- [x] 2.1 Generate and package the Forgejo theme with its existing mobile diff rules.
- [x] 2.2 Verify the affected builds and representative output.
- [x] 2.3 Package and verify the canonical monogram at both Forgejo SVG icon URLs.
- [x] 2.4 Match and verify site navigation, button, prose-link, focus, and footer styling.

The Hugo source archive includes the common Sass partials and monogram at their
public asset paths. The native Mermaid renderer, diagram snapshots, and site
tests pass. Forgejo 17.0.1 served the packaged header after the built-in theme.
Chromium confirmed the palette, typography, and radii in explicit Light and
Dark and in Auto with both preferences. A narrow viewport confirmed wrapping
and horizontal diff scrolling styles.

The packaged Ansible branding tasks installed the same SVG at both public icon
paths. A running loopback Forgejo served both files byte-for-byte and linked
them from the page without a restart. Chromium confirmed the navigation
weight and rounding, primary fill, keyboard focus outline, prose underline
offset, and footer border.

## 3. Shared keyboard focus

- [x] 3.1 Apply the shared focus outline to release accordion headings and verify keyboard navigation in both color modes.

Chromium keyboard navigation through the rendered release partial showed a
2px outline with a 3px offset on expanded and collapsed headings in light
and dark modes. Removing the accordion selector reproduced the missing outline.

## 4. Control and navigation contrast

- [x] 4.1 Strengthen search and Forgejo input outlines and distinguish current navigation from hover.
- [x] 4.2 Bind light web surfaces explicitly and strengthen Mermaid group frames.
- [x] 4.3 Verify both modes and refresh affected generated diagrams.
- [x] 4.4 Let the right table of contents scroll with the document so all links are reachable through the page scrollbar.

Chromium confirmed the search border, Forgejo input variables, active navigation
styles and surface colors in both modes. Current navigation uses semibold text
and a subtle background without bars or underlines. The gallery flowchart uses the guide
color for group frames. The blog pipeline image was regenerated from its source.

## Archive review

The Forgejo header template maps light, dark and auto modes to shared tokens.
The deployment playbook installs the same SVG as favicon and logo.
