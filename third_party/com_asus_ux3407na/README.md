---
title: ASUS Zenbook A14 UX3407NA firmware
description: Qualcomm Board Support Package for the Snapdragon X2 Elite Zenbook
---

The [ASUS UX3407NA support page](https://www.asus.com/supportonly/ux3407na/helpdesk_download/)
publishes the Qualcomm Board Support Package and its SHA-256 checksum.
`include.MODULE.bazel` pins the vendor download as a data file.
GrapheneBook extracts selected firmware without running the installer.

When updating the package, verify the publisher checksum and review
the driver INF files and the extracted firmware hashes. Keep vendor
binaries out of source control.
