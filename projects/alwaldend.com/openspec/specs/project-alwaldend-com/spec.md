# Alwaldend.com Specification

## Purpose

Describe the main Hugo and Docsy site, local preview, production publication
through the static site guest, and the separate Pages fallback.

Sources: [project README](../../../README.md),
[site targets](../../../BUILD.bazel), and
[Hugo dependencies](../../../include.MODULE.bazel).
Original baseline source revision: `550d7e79b1f5fdbc2b6017b75178471d6914082f`,
observed 2026-09-08. This specification describes source behavior, not a live
deployment observation.

## Requirements

### Requirement: Build packaged repository documentation

The `site` target SHALL render the packaged repository documentation tree with
the configured Hugo, Docsy, Bootstrap, and local layouts and assets. Packaged
`README.md` documentation SHALL be renamed to Hugo `_index.md` pages. The
rendered site SHALL also package project landing content declared by registered
projects, so the published output contains both the repository documentation
tree and the `/projects` landing section.

#### Scenario: Build the main documentation site

- **WHEN** the `//projects/alwaldend.com:site` target is built
- **THEN** it produces rendered site output from declared documentation and
  asset inputs, with the release configuration using `https://alwaldend.com`.

#### Scenario: Build the site with project landing content

- **WHEN** the site is built while a registered project declares landing content
- **THEN** the rendered output contains both the repository documentation tree
  and that project's landing page

#### Scenario: Render the site without project landing content

- **WHEN** the site is built while no registered project declares landing
  content
- **THEN** the build succeeds and the rendered output contains the repository
  documentation tree

### Requirement: Resolve links relative to documentation sources

The site SHALL resolve Markdown links and images relative to their source
directory, map packaged documentation pages and resources to published URLs,
and preserve unknown internal destinations rather than silently redirecting
them to GitHub. Resolution behavior SHALL remain defined by the site layout,
not by a generated-output link test.

#### Scenario: Documentation contains an unresolved internal link

- **WHEN** a Markdown destination has no matching packaged page or resource
- **THEN** it remains unresolved in the rendered output rather than being
  silently redirected to GitHub

### Requirement: Preserve distinct anchors in combined print pages

Print rendering SHALL scope document IDs and their fragment and control
references to the source document so that combined documents retain distinct
anchors.

#### Scenario: Two printed documents contain the same heading anchor

- **WHEN** the documents are combined into a print page
- **THEN** their scoped IDs and references remain distinguishable.

### Requirement: Separate preview and publication

`site_serve` SHALL serve built content on `127.0.0.1:1313`. Building or
previewing the site SHALL NOT publish it. Production publication SHALL use
the release render and the static site publisher for `alwaldend.com`.
The separate Pages fallback SHALL include the apex CNAME in its archive,
write `.nojekyll` and push changed output to its configured Pages branch.
The rendered site SHALL use the shared canvas stylesheet.

#### Scenario: Preview a local candidate

- **WHEN** the local `site_serve` target runs
- **THEN** the rendered site is available on the loopback preview address without executing a deployment target

#### Scenario: Publish the production site

- **WHEN** the release directory is published for the apex through the static site publisher
- **THEN** the static site guest serves the selected release after verifying its index
- **AND** the staging and Pages copies remain independent

#### Scenario: Render the shared canvas

- **WHEN** the apex site is built
- **THEN** its assets package declares the shared canvas styles and the rendered pages use the common background and foreground palette

### Requirement: Shared minimalist monochrome presentation

The homepage, blog, documentation, and project pages SHALL share a neutral
light/dark palette, flat interface surfaces, subtle borders, and consistent
typography. Prose links and keyboard focus SHALL remain visually identifiable.
Theme changes SHALL preserve responsive navigation and search.
Scrollbars SHALL use thin, muted thumbs, with rounded thumbs where browser
styling supports them. Taxonomy links SHALL use subtle rounded labels without
arrow shapes, including on the project index. Sidebar taxonomy items SHALL wrap compactly beneath distinct group headings,
with counts next to their labels. Documentation sidebars, headings, search
fields, code blocks, tables, and callouts SHALL use the same grayscale palette
and restrained typography. Sidebar group headings SHALL be visually distinct
from their item links, and page actions SHALL use plain rows without icons or
underlines, with visible hover and keyboard-focus states.
Project landing pages SHALL display their title.

#### Scenario: Read pages in either color mode

- **WHEN** a visitor selects light or dark mode
- **THEN** the shared canvas, text, navigation, and controls use a readable
  grayscale palette without decorative gradients or shadows

#### Scenario: Read documentation and project pages

- **WHEN** a visitor opens documentation, a code example, or a project landing
- **THEN** headings and controls share the site's typography, code follows the
  selected color mode, and sidebar links have subtle hover and active states
- **AND** project landing pages display their title before their description

#### Scenario: Navigate with a keyboard on a narrow viewport

- **WHEN** a visitor tabs through navigation and quick links on mobile
- **THEN** focused controls have a visible outline and content fits the viewport

### Requirement: Homepage navigation panel

The homepage SHALL display one bordered panel below the site header with
four sections titled Site, External, Projects, and Infra. The sections SHALL
form a two-column grid when space permits and stack in one column on narrower
screens. Site and the shared header SHALL list Projects, Infra, Blog, and Docs
in that order. External SHALL link to the Alwaldend
namespace pages on GitHub, GitLab, Docker Hub, and Hugging Face. Projects and
Infra SHALL link to their respective indexes and list their entries by creation
date, newest first. All four sections SHALL use the same link row styling.
Each row SHALL display its destination beside the title on desktop and below
it on small screens.

#### Scenario: Browse projects from the homepage

- **WHEN** a visitor opens the homepage
- **THEN** the four sections display every link without requiring expansion
- **AND** the link titles and destinations fit within the viewport

### Requirement: Documentation titles and hierarchy

Packaged documentation without front matter that begins with a level-one
heading SHALL derive its page title from that heading. The title SHALL appear
once in the article and consistently in navigation, breadcrumbs, search,
and print output. The original heading anchor SHALL remain available.
Missing ancestor section pages SHALL preserve the documentation hierarchy
without replacing existing source metadata or leaf bundles.

#### Scenario: Browse an OpenSpec specification

- **WHEN** a visitor opens the owned-dns specification under the PVE documentation
- **THEN** the page and navigation show its title and its OpenSpec ancestry
- **AND** every breadcrumb destination resolves to a page

### Requirement: Responsive navigation states

Expanded and collapsed documentation trees SHALL preserve readable labels,
distinct expansion controls, full-row highlights, and visible keyboard focus.
Collapsed descendants SHALL be hidden from interaction. Page contents and
navigation SHALL fit narrow viewports, with wide code and tables scrolling
inside their containers. In-page TOC links SHALL reach visible headings.

#### Scenario: Expand and collapse a nested branch

- **WHEN** a visitor toggles a branch on a desktop or mobile viewport
- **THEN** its descendants appear or disappear without navigation
- **AND** activating a row opens its page while retaining the active ancestry

#### Scenario: Follow a long in-page heading

- **WHEN** a visitor follows a wrapped TOC link
- **THEN** the corresponding heading remains visible below the site header

### Requirement: Adaptive Mermaid images

Documentation Mermaid images published through Markdown and the SVG shortcode
SHALL use the site's shared light/dark palette and follow the selected color
mode, including system preference. They SHALL use clean, rounded nodes and
containers, smoothly curved connectors, embedded monospace typography, and the
native Dagre layout. Edge labels and container titles SHALL use rounded,
bordered caption plates styled through Mermaid input configuration. Actor
nodes MAY use ordinary text labels. Normal flowchart, state, class, and entity
relationship connectors SHALL have greater visual weight than thin node
outlines. Edge captions and sequence lifelines SHALL remain visually
subordinate to the content and messages they annotate. Mindmap branches and
labels SHALL remain clearly distinguishable from their backgrounds in both
modes. Thick, invisible, dashed, and marker-based relationship semantics SHALL
be preserved.
The documentation pipeline SHALL publish the renderer's SVG output without
custom SVG post-processing. Mode changes SHALL preserve geometry, fonts, and
alternative text. Blog diagrams SHALL retain their existing publication files
and original presentation.

#### Scenario: Change the selected theme

- **WHEN** a visitor selects light or dark mode while reading a documentation Mermaid diagram
- **THEN** its canvas, text, lines, and labels follow the selected mode without reload
- **AND** an explicit selection takes precedence over the operating system
- **AND** only one diagram image is displayed and exposed to accessibility tools

#### Scenario: Use system preference

- **WHEN** system mode is selected and the system color preference changes
- **THEN** diagrams follow the resulting site color mode

#### Scenario: Read on mobile or in print

- **WHEN** a diagram is displayed on a narrow page or combined print page
- **THEN** it remains an accessible image without document ID collisions
- **AND** its geometry and labels remain intact
- **AND** print uses the light variant regardless of the selected screen mode

#### Scenario: Open an image separately

- **WHEN** a visitor opens either generated SVG outside the page
- **THEN** it retains its intended palette and embedded font without site CSS

#### Scenario: Read a historical blog diagram

- **WHEN** a visitor reads a blog diagram in any selected color mode
- **THEN** the image retains its existing publication URL and appearance
- **AND** paired-image selection does not apply to blog images

#### Scenario: Read a caption

- **WHEN** a documentation diagram has an edge label or container title
- **THEN** its bordered caption follows the selected palette
- **AND** the caption fits its measured label frame without SVG post-processing

#### Scenario: Read a compact nested diagram

- **WHEN** a documentation diagram contains nested containers
- **THEN** node and rank gaps keep the overall diagram compact
- **AND** parent and child title plates have visible separation
- **AND** connectors use smooth bends without SVG post-processing

#### Scenario: Trace relationships at documentation width

- **WHEN** the representative gallery is displayed at 728px image width
- **THEN** normal graph connectors retain at least one CSS pixel of stroke
- **AND** thick edges remain stronger, invisible edges remain invisible, and
  dashed relationships and their markers remain distinct

#### Scenario: Read sequence and mindmap hierarchy

- **WHEN** a sequence or mindmap is rendered in either color mode
- **THEN** sequence guides remain visible and lighter than message strokes
- **AND** mindmap branches contrast with the canvas and root labels contrast
  with their node surface

#### Scenario: Use monospace without a host font

- **WHEN** a current site diagram is opened without external fonts
- **THEN** its embedded labels retain equal glyph advances and their measured geometry

#### Scenario: Enlarge a documentation diagram

- **WHEN** a reader activates a paired diagram with a pointer or keyboard
- **THEN** the viewer shows the current color variant at its native size
- **AND** the reader can scroll the drawing and return focus with Escape
- **AND** images linked to other destinations retain those links

### Requirement: Saved Mermaid color schemes

The project SHALL retain the Cobalt drafting, Warm editorial, Teal surfaces,
and Violet technical light/dark color schemes as named reusable definitions.
Saving these alternatives SHALL preserve the active neutral site palette.

#### Scenario: Save an alternative without activating it

- **WHEN** the saved color schemes are made available for future use
- **THEN** each retains its previously proposed light and dark colors
- **AND** ordinary site renders continue using the shared neutral palette

### Requirement: Shared header monogram

The site SHALL display its canonical S8 monogram beside the site name in the
shared header, with a visible appearance in light and dark themes.

#### Scenario: Read a page with the header logo enabled

- **WHEN** a visitor opens the homepage, projects index, or project documentation index
- **THEN** the shared header displays the S8 monogram beside the site name
- **AND** the icon remains visible in light and dark themes

### Requirement: Infrastructure creation dates

Each top-level infrastructure project SHALL declare its creation date in
the date field of its README front matter. The homepage and infrastructure
index SHALL order entries from newest to oldest using that date.

#### Scenario: Edit existing infrastructure documentation

- **WHEN** an author revises an infrastructure README without changing its creation date
- **THEN** the entry retains its place relative to projects with other creation dates

### Requirement: Search field icon spacing

The site SHALL reserve space inside offline search fields for the search
icon. Placeholder and entered text SHALL have a visible gap from the icon,
including while the field has focus.

#### Scenario: Enter a search query

- **WHEN** a visitor focuses the search field and types
- **THEN** the icon and query text remain visually separated
- **AND** the placeholder and query text start at the same position

### Requirement: Browser tab icon contrast

The site SHALL publish the canonical S8 artwork from `//internal/assets:monogram`
in charcoal on a rounded white tile. The same artwork SHALL appear for both
browser color preferences. The URL SHALL be fingerprinted from the icon
contents. The header logo SHALL retain its transparent background and
adaptive foreground.

#### Scenario: Build pages with the selected artwork

- **WHEN** the site is built
- **THEN** the homepage, blog, documentation and project pages reference the same fingerprinted SVG favicon
- **AND** the icon uses the centered S8 geometry and the favicon variant of the shared artwork

#### Scenario: Display the favicon in the mobile tab strip

- **WHEN** the browser displays the favicon at 16 by 16 pixels on a light or dark tab
- **THEN** the S8 silhouette and the gaps in its spiral remain distinguishable

### Requirement: Site content index for agents

The site SHALL publish a plain-text Markdown index at `/llms.txt` using the
current home page, main menu, and top-level documentation sections. HTML pages
SHALL advertise the index through Docsy's discovery link.

#### Scenario: Discover the published site index

- **WHEN** a reader requests `/llms.txt` from the site root
- **THEN** the index lists the homepage, main navigation, and documentation links
- **AND** each link uses the current build's site URL

### Requirement: Infrastructure index

The site SHALL link to `/infra/` from its shared header and the homepage
Infra section. The index SHALL use the Projects index presentation and list
the published infrastructure documentation sections by creation date, newest
first, with links to those sections.

#### Scenario: Browse infrastructure

- **WHEN** a visitor selects Infra in the header
- **THEN** the Infra index opens
- **AND** selecting an entry opens its published documentation
