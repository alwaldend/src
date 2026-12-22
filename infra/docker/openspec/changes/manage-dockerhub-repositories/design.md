## Context

Docker Hub uses one repository name beneath an organization. Use base_ubuntu for the Ubuntu base image.

## Goals / Non-Goals

Create public repositories by default. Leave tags, teams and unlisted repositories alone.

## Decisions

Use a dedicated AppRole and explicit repository inventory in `config.json`. Use the Docker Terraform provider with stable repository names as resource keys. Reject unknown settings before accepting defaults. Guard against destruction and review visibility changes before apply.

The internal writers group includes only the Images entity. Its policy reads only the writer KV record, so membership does not grant Docker administration or state access.

## Risks / Trade-offs

New entries are public unless marked private. Review each plan for visibility and name changes.
