## Context

The local client initiates both SCP transfers. Only the frames travel
from the rental back to the client.

## Goals / Non-Goals

Show the rental boundary and each file transfer. Keep command syntax in
the rental guide.

## Decisions

Use verbs for actions and nouns for payloads. An arrow labelled with a
file follows the data so readers can see where a render ends up.

## Risks / Trade-offs

The return arrow could suggest an inbound SSH connection. The caption
identifies the client as the initiator of both transfers.
