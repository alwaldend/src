## Context

The website needs independent credential rotation for DC1 DNS.

## Goals / Non-Goals

Isolate the website login while preserving other clients.

## Decisions

Use API, REST API, read and write as for printers. RouterOS write access extends beyond DNS. Exclude user management and interactive logins.

## Risks / Trade-offs

Provision the account before changing the read grant. Verify a fresh website plan before releasing DNS writers.

## Provisioner identity

The administrative Vault identity owns a separate backend for the MikroTik
AppRole and its DNS and account policies. The accounts root continues to
authenticate as that AppRole. Core Vault looks up the entity by name.
