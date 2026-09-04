## Context

The earlier two scenes loop silently in three seconds. The recording
lasts over nine minutes.

## Goals

Preserve the complete source and allow an editor to change cuts.

## Decisions

Use the existing week 53 manifest for `soundtrack.opus`. Keep the
recording separate from the two loops so both still open offline.

## Risks

A container duration can hide lost packets. Compare the downloaded
bytes and the complete decoded stereo stream with the supplied file.
