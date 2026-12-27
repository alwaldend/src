## Context

The locked desktop graph stages the Generic Bootloader (GBL) but has
no rule for a finished ESP.

## Goals / Non-Goals

Produce the partition as a separate file. Disk assembly and firmware
compatibility testing are separate work.

## Decisions

Use the FAT16 geometry from Cuttlefish and the file mapping from
`bootable/prebuilts/Android.bp`. A Go build tool passes each path as
one argument to the packaged mtools. It writes a regular file with
fixed timestamps and volume ID without a Soong build or mount.

## Risks / Trade-offs

A valid FAT filesystem can contain the wrong loader. Extract the files
by their destination names and compare them with the locked inputs.
