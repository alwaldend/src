## 1. Build and deploy

- [x] 1.1 Test and build a local GNOME system image from the existing Ubuntu base.
- [x] 1.2 Make that image available to the disposable guest without remote publication.
- [x] 1.3 Add and validate a single desktop workload under kustomize/dev.

## 2. Verify the desktop

- [x] 2.1 Verify the graphical seat, an interactive session and keyboard input in QEMU.
- [x] 2.2 Verify redeployment, isolated operation and shutdown. Document operation and limitations.

## Evidence

- The image build checked the account, GDM, Wayland session and software renderer.
- The guest pulled GNOME from host loopback. `loginctl` reported a graphical
  seat and an active Wayland session for `desktop`. The QEMU monitor showed
  GNOME Shell and the keys sent to its search box before and after redeployment.
- A fixed tag left the previous image running after a rebuild. The launcher
  now applies the local digest. A changed image replaced the pod in the
  same VM. Reapplying without edits preserved its UID.
- The isolated QEMU test reached the Talos API without a connected launch and
  checked that shutdown removed the guest directory.
- A renamed mirror patch and alternate loopback ports exercised the effective
  seed. A prefixed resource exercised rollout selection through Kustomize.
  The launcher cleaned up all three listeners after a startup timeout.
- A ConfigMap sharing the desktop label verified that the rollout check
  selects only the rendered Deployment. The seed test also passed with an
  alternate image registry and matching Talos mirror.
