## 1. Favicon

- [x] 1.1 Update the favicon variant of the shared S8 artwork and its documentation.
- [x] 1.2 Verify the built icon reference and capture light and dark screenshots
      at tab size.

## Evidence

The built homepage, blog, docs, projects index, and 404 page reference the same
SVG. The resource bytes match the canonical favicon variant, and the URL matches
their SHA-256 digest. The inline header retains its adaptive palette. A browser
screenshot shows the prior and outlined icons at 16 pixels against light and
dark tab backgrounds, with a magnified view of the new artwork.

## Historical outcome

The transparent white outline in 6195a0101 was replaced by the charcoal S8 on
a white tile in 04f6a153b.
