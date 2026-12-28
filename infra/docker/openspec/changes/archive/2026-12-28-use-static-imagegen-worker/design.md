## Context

The image generation worker needs a Docker Hub destination.

## Goals / Non-Goals

Declare the image generation repository alongside the other GPU workers. No live changes.

## Decisions

Use the public repository default and existing writer identity.

## Risks / Trade-offs

A separate reviewed apply must precede publication.

## Verification

The mocked repository plan matched the declared public worker repository and existing repositories. No Docker Hub resources were changed.
