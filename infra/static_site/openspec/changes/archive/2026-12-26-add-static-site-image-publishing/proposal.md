## Why

The static site needs a way to publish a prepared boot disk before an
operator selects its image ID for hosting.

## What Changes

- Add a separate `yc_image` Terraform root for private, KMS-encrypted transfer storage.
- Connect the existing Yandex Cloud image publisher to the site disk and its checksum.

## Capabilities

### New Capabilities

- `site-image-publishing` covers staging and explicit publication.

### Modified Capabilities

None.

## Impact

The image root owns its bucket and encryption key. Running the publisher builds
and uploads the guest. Hosting and DNS remain separate.
