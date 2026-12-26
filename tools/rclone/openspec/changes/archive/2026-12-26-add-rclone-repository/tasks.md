## 1. Mounted reads and explicit writes

- [x] 1.1 Verify lazy mounted inputs, checksum failure and builds without a mount.
- [x] 1.2 Remove direct remote downloads and keep uploads local to BUILD packages.
- [x] 1.3 Test uploads with a local alias and synthetic S3 credentials.
- [x] 1.4 Document the workflow and validate the rules and examples.

## 2. AL upload authentication

- [x] 2.1 Cover runtime injection with an isolated rclone backend.
- [x] 2.2 Reuse AL's rclone and Vault helpers for repository writes.
- [x] 2.3 Verify the upload and document the project target.

## 3. Project AppRoles

- [x] 3.1 Reject omitted and empty project configurations.
- [x] 3.2 Verify that AL selects the project AppRole and runs the fixture without Vault access.
- [x] 3.3 Document project-owned authentication and check the rendered example.

## 4. Repository object paths

- [x] 4.1 Check package-relative keys for projects, nested packages and root files.
- [x] 4.2 Derive repository upload destinations from the declaring package and align the mounted example.
- [x] 4.3 Support project writers with no destination read or list permission.
- [x] 4.4 Compute the upload digest and preserve nested paths under the original filename.

## 5. Project upload commands

- [x] 5.1 Exercise local files, nested destinations, invalid paths and failed uploads offline.
- [x] 5.2 Provide a project upload macro and wire the scoped writers.
- [x] 5.3 Verify the generated configuration and document the pin update workflow.
- [x] 5.4 Bind the upload command to the media project and remove the production upload commands.

## Current behavior at archive

The upload rules use the SRI directory and basename from upload.sh. The
successor fetch change replaces the obsolete mount-only reader.
