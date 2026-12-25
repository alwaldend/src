## Why

DC1 exhausted the systemd start limit after repeated one-second watchdog
timeouts, leaving both LAN listeners down.

## What Changes

Allow the Traefik role to render a per-host watchdog interval. Select
30 seconds for DC1 so watchdog failures alone cannot exhaust five starts
in ten seconds. Keep the existing default elsewhere.

## Impact

Only the DC1 unit changes. Keep loopback health checks and restart on failure.
