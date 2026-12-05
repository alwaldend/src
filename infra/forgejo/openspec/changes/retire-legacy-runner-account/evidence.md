# Verification

The pinned Terraform CLI planned a single deletion in a local fixture
using a moved address and two exact targets. The other fixture instance
retained its destruction guard.

The live Forgejo apply reviewed both migration addresses and reported
zero additions, zero updates, and one deletion. The provider reported
destruction complete for the legacy runner account. The temporary move
was then removed. The full plan completed with eight additions, one
update, and zero deletions. The remaining actions were outside the
account retirement.
