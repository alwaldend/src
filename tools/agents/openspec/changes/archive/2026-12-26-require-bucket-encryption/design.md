## Context

The infrastructure skill applies to permanent and temporary storage.

## Goals / Non-Goals

Cover every bucket while allowing a concrete exception for an individual
workload. Leave the choice of encryption mechanism to the provider and project.

## Decisions

Put the rule in the main skill so it applies across provisioning tools.
Test the decision with a private bucket that has a short lifetime.

## Risks / Trade-offs

Encryption can affect image imports. Check key access for the identities
used to write and retrieve the data.
