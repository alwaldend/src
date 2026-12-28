## Why

The worker parses a narrow requirements file syntax and unpacks wheels itself, duplicating the repository’s dependency tooling.

## What Changes

- Use the managed uv lock targets and rules_python hubs for the CPython 3.12 CUDA worker and the isolated RES4LYF dependencies. Keep the existing image layout and exclusions.

## Capabilities

### Modified Capabilities

- `imagegen-rental` covers the static worker build.

## Impact

infra/image_gen owns these inputs. Verification uses local artifacts and offline service tests.
