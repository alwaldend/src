# fdroid-hosting Specification

## Purpose

The download service hosts each F-Droid repository under a dedicated HTTPS
hostname shared by both DNS views.

## Requirements

### Requirement: Dedicated F-Droid download hostname

The download service SHALL declare `fdroid.alwaldend.com` as a CNAME to
`download.alwaldend.com` in both DNS views. It SHALL serve the contents of its
F-Droid publication directory at the root of the dedicated HTTPS hostname.
It SHALL serve each repository at `/<name>/repo/`.

#### Scenario: Fetch the signed index

- **WHEN** a client requests `https://fdroid.alwaldend.com/alwaldend/repo/entry.jar`
- **THEN** it receives the signed entry from the `alwaldend/repo/` directory

#### Scenario: Fetch a second repository

- **WHEN** a publisher adds files to `<name>/repo/` inside the F-Droid publication directory
- **THEN** clients can read those files at `https://fdroid.alwaldend.com/<name>/repo/`

#### Scenario: Request neighboring publication content

- **WHEN** a client requests an unrelated download namespace through the F-Droid hostname
- **THEN** it cannot access files outside the F-Droid publication directory
