## Why

Publishing production content should not require replacing the guest.

## What Changes

Publish the production render in the private content bucket and switch the public apex after verifying the shared origin.

## Capabilities

### New Capabilities

- `public-nanos` serves the production website and canonical redirects.

## Impact

Website packaging, Yandex compute and public DNS. Keep the previous origin, Download, mail and staging intact.
