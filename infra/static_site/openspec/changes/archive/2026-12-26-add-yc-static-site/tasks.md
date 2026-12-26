## 1. Hosting infrastructure

- [x] 1.1 Exercise the dormant group, storage grants and public routing with mock Terraform tests.
- [x] 1.2 Implement the Yandex root and verify its offline plan, format and provider schema.
- [x] 1.3 Verify direct instance addressing, DNS registration and site-only ingress.
- [x] 1.4 Verify folder creation and inventory the partial hosting apply without further deployment.
- [x] 1.5 Document the rollout and check the rendered page and repository quality gates.
- [x] 1.6 Verify ACME encryption and keep the private content bucket independent of KMS.
- [x] 1.7 Declare individual buckets and guest grants, preserve their state and verify read-only content access.

## 2. Hosting rollout

- [x] 2.1 Replace the distribution image example with a pinned, ready image from the site's publishing family. Test invalid selections.
- [x] 2.2 Deploy the reservation, origin record and private storage without changing the existing instance group.
- [x] 2.3 After the four state moves succeed, remove the migration declarations and verify the scoped plan is clean.

## 3. Guest storage

- [x] 3.1 Separate writable ACME state from read-only, versioned configuration and verify the bucket and key grants.
- [x] 3.2 Check the original ACME bucket is empty, remove it and its grant, and verify the remaining resources.

## 4. Publish startup configuration

- [x] 4.1 Verify the checked-in hostnames and cache limits using the guest configuration loader.
- [x] 4.2 Expose an rclone target for the config object using the site's Vault-backed publisher.
- [x] 4.3 Apply the config storage prerequisites, publish the file and verify the stored version.
- [x] 4.4 Reconcile the remaining storage, controller roles, network and published image at zero capacity.
- [x] 4.5 Bind the per-site content target to the configured hosts and verify it locally.
- [x] 4.6 Allow the Hugo production hostname alongside the existing static site and verify both with the guest loader.
- [x] 4.7 Publish and verify the two-host configuration and check that changing the site list requires no Go edits.

## 5. Serve the production website

- [x] 5.1 Configure an HTTPS alias for www that preserves paths and queries and uses the apex release.
- [x] 5.2 Publish the verified guest and its startup document and set the fixed group to one VM.
- [x] 5.3 Verify the origin and live site after the DNS switch.
- [x] 5.4 Render and inspect the hosting diagram and verify both themes in the Hugo output.
- [x] 5.5 Exercise a stalled guest and add a group health check for the HTTPS listener.
- [x] 5.6 Show how Vault supplies the publisher's S3 credentials and VM metadata supplies the guest's IAM token.

## Archive review

The fixed one-guest group, independent bucket grants and TCP health check
match the December production rollout and recovery evidence.
