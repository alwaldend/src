## Decisions

Target the two component identities separately in the shared Vault root. Preserve historical backend data and separate operator-managed credentials from the generated team key.

## Operator-managed credentials

Move the two current operator records into the ComfyUI namespace through
the Vault wrappers with create-only writes. Check the source versions and
verify both destinations before removing any originals. A temporary policy
and operator group limit permanent removal to the two old metadata paths.
Remove that group and policy after verification. Keep the records out of
Terraform state and leave the historical rental backend alone.

## Verification

On 2026-12-29 a targeted apply created the 11 ComfyUI identity, issuance
and policy resources. The transfer used the current Hugging Face and
Civitai records and create-only writes. All fields matched under the new
AppRole before deletion. The temporary group and policy allowed removal of
all versions at the two original paths. Only the historical Terraform backend
remained in the old namespace.

A reviewed apply removed the 11 obsolete resources and the temporary group
and policy. The final targeted plan covered both identities and the temporary
grant and reported no changes. The full Vault plan also reported no changes.
