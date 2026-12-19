## Context

The source is [撈屍人](https://twkan.com/book/73991.html) by 純潔滴小龍.
The December 19, 2026 import ends with the closing note after chapter 735.
Four-digit directories preserve reading order, including duplicate chapter
numbers and author notes. Each file retains its source URL.

## Decisions

The book package owns the pins, Markdown group and edition targets.
The parent books package retains its shared uploader and cover targets.
One BUILD file declares all chapters. Each chapter directory holds the
Traditional Chinese text alongside any future translations and assets.
Keep the manuscript and headings in private storage. A JSON integrity map
pins the sources. The build derives reading order from fixed-width IDs and
navigation titles from the original Markdown headings.

## Migration plan

Publish each original at its chapter path with the books writer. Check all
replacements against the original digests through the managed reader.
Remove only inventoried flat keys after every check passes. A partial move
can resume by comparing the inventory with the pinned keys.
