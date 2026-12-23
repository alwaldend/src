## Context

The existing Ubuntu image contains Blender and its runtime. Vast.ai SSH mode supplies remote access.

## Goals / Non-Goals

Support upload, rendering, download and release without a scheduler or service endpoint.

## Decisions

Read the Docker Hub tag from the image release file. Use the shared offer module and a direct instance with 100 GB of scratch space. Ignore marketplace offer changes after creation. Wait for the mapped SSH port.

## Risks / Trade-offs

Account membership grants a full-access team key to the deployment identity. Verify host keys before copying assets. Release deletes local render outputs.
