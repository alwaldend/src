## Context

The existing state holds 20 mail records and GlobalSign verification
in each of two views.

## Decisions

Keep the existing root and backend for GlobalSign. Use the standard DNS
macro for each owner. Distinguish apex TXT values in overlapping views
and keep the SPF, routing and non-apex ownership checks.

## Risks / Trade-offs

Removing the entire module from state would also release GlobalSign.
Document a partial transfer and compare both roots' addresses to the
original inventory offline. Live migration is a separate operation.
