## MODIFIED Requirements

### Requirement: Separate preview and publication

`site_serve` SHALL serve built content on `127.0.0.1:1313`. Building or
previewing the site SHALL NOT publish it. Production publication SHALL use
the release render and the static site publisher for `alwaldend.com`.
The separate Pages fallback SHALL include the apex CNAME in its archive,
write `.nojekyll` and push changed output to its configured Pages branch.
The rendered site SHALL use the shared canvas stylesheet. The separate
SSH release archive SHALL contain the release render with a root `index.html`,
assets and project landing pages.

#### Scenario: Preview a local candidate

- **WHEN** the local `site_serve` target runs
- **THEN** the rendered site is available on the loopback preview address without executing a deployment target

#### Scenario: Publish the production site

- **WHEN** the release directory is published for the apex through the static site publisher
- **THEN** the static site guest serves the selected release after verifying its index
- **AND** the staging and Pages copies remain independent

#### Scenario: Render the shared canvas

- **WHEN** the apex site is built
- **THEN** its assets package declares the shared canvas styles and the rendered pages use the common background and foreground palette

#### Scenario: Explicitly publish the SSH copy

- **WHEN** an authorized operator selects a concrete release and SSH target
- **THEN** the archive can be published, extracted and selected on the SSH host
- **AND** the public site URL remains `https://alwaldend.com`
- **AND** the SSH copy does not change the production origin or the Pages branch

#### Scenario: Publish project landing pages

- **WHEN** the SSH site publication workflow runs
- **THEN** the project landing pages are included in the selected website release
- **AND** no per-project landing deployment step is needed
