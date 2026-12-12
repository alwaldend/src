# Private disk import

On 2026-12-12, the Fedora publication from revision `b56b7b684` uploaded
the 583729152-byte QCOW2 object to the encrypted Images bucket. The stored
length and ETag matched the pinned disk. Compute Cloud rejected the unsigned
source URL with `url source forbidden`. No Compute image was registered.
A short-lived signed range request returned the expected QCOW2 header.

## Approved cleanup exception

After the failed import, the operator explicitly authorized revocation of
only the temporary upload key created by Packer at 13:48:28 UTC. The cleanup
matched its creation time, service account and Packer description before
revoking it through IAM. A follow-up listing confirmed the original
Terraform-managed key was unchanged and was the only remaining key.
The temporary key was never managed by Terraform. No state edits were
required. The bucket remains private and no manual image import was run.

## Patched publication

The local Object Storage test reproduced the missing signature on 1.1.3.
The patched test passed with a signed, path-style GET URL valid for 30 minutes.
Neither the source description nor the artifact source ID included its query.

On 2026-12-12, `//infra/images/publish:deploy_yc` imported the pinned disk
as `fedora-cloud-20261212135943` in the `fedora-cloud` family. Compute reported
image `fd8uruuvpcc1eilnpju3` as `READY` with a 5 GiB minimum disk. The retained
object still had KMS encryption and the expected length and ETag. The service
account had only the original Terraform-managed key. The deferred cleanup
covers upload and import errors by inspection. No second live failure was
induced. This check did not launch a VM.
