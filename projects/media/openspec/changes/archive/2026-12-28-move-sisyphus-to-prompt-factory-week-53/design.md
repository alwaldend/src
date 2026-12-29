## Context

The series dates episodes by Monday in Moscow. December 28 is in ISO
week 53 of 2026.

## Goals

Give the episode one owner and preserve independent access to the plush.

## Decisions

Use the week 52 package layout with its own manifest. Name each file
after its setting. Moving a bucket path changes its object key, so copy
the same verified bytes to the new paths and compare both downloads.
Keep the stage renders available in the media docs.

## Risks

Check active source links, Bazel labels and the generated pages for
stale paths. Prior review records describe their original revisions.
