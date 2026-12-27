## Context

AL selects credentials independently of Terraform record views. Bash can return partial input with a failed read. Hugo only sees content in the site dependency graph.

## Goals / Non-Goals

Exercise each boundary without touching live providers, credentials or deployments.

## Decisions

Contrast a dc1-only declaration with a mixed declaration under the same selectors. Feed the current Bash fixture a token without a newline. Reuse the child documentation target to preserve its path.

## Risks / Trade-offs

Offline configuration checks cannot judge an answer or resolve a published link. Check the scenarios against the Terraform implementation and inspect the rendered page and fragment.
