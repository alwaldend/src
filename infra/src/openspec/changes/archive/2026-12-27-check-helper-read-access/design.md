## Context

The installer checked only the owner bit. A disposable cache pointing at
a foreign-owned 0700 utility received a new binary without a repair stamp.

## Decisions

Check read access before replacement and keep the existing stamp protocol.

## Risks / Trade-offs

Avoid opening FIFOs or devices and keep ordinary installations free of stamps.

## Verification

The inaccessible-entry regression failed before the fix and passed afterward.
The aggregate refresh replaced an unreadable link to a foreign-owned 0700
file, emitted the repair stamp and selected the installed helper on the next
query. A separate refresh replaced a named pipe without blocking. Ordinary
installation, repeated repairs and installer lint passed.
