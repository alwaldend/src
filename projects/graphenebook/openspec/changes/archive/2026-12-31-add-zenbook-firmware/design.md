## Context

The verified ASUS installer contains an embedded 7-Zip archive with
two different copies of the audio DSP files. The ASUS INF points to
the files at the root of the audio driver directory. The downloaded
Wi-Fi board file differs from the community reference.

## Goals / Non-Goals

Provide a repeatable firmware input for development on the UX3407NA.
Board bring-up, kernel selection, Android packaging and redistribution
of firmware remain outside this change.

## Decisions

Use a checksum-pinned HTTP file for the installer and the repository's
binary toolchain rules for the standalone Linux extractor. Extract
exact archive paths in one action and stage only those files with
Bazel's directory copy rule. Include video firmware. Test the final
paths and hashes independently against the verified vendor download.

## Risks / Trade-offs

The Linux tool is pinned for x86-64 build hosts. The package checksum
rejects silent replacements. Recheck all selected filenames and hashes
when upgrading the package. Hardware compatibility requires a device test.
