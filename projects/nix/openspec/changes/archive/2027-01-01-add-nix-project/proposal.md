## Why

Contributors need a home for reusable Nix components and miscellaneous
images, plus guidance on where to put infrastructure-specific images.

## What Changes

- Add a flake with empty module and package outputs.
- Register the project documentation and landing page.
- Package and route the `repo-nix` skill and exercise it with placement
  and build scenarios.

## Impact

The project adds no external inputs. Infrastructure-specific images
stay in `infra/images`. Existing builds and deployments stay unchanged.
