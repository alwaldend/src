## Why

Public production still depends on the Download server while staging and DC1
already run the embedded website as Nanos guests.

## What Changes

Publish the production render on a separate Yandex guest and switch the public apex after verifying its origin.

## Capabilities

### New Capabilities

- `public-nanos` serves the production website and canonical redirects.

## Impact

Website packaging, Yandex compute and public DNS. Leave Download, DC1, mail and staging traffic intact.
