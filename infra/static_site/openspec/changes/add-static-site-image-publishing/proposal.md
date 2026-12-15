## Why

The static site needs a way to publish a prepared boot disk before an
operator selects its image ID for hosting.

## What Changes

- Add a separate `yc_image` Terraform root for private, KMS-encrypted transfer storage.
- Connect the existing Yandex Cloud image publisher to the site folder.

## Capabilities

### New Capabilities

- `site-image-publishing` covers staging and explicit publication.

### Modified Capabilities

None.

## Impact

The image root owns its bucket and encryption key. No disk build, upload
or deployment is part of this change.
