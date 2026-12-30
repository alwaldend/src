## 1. Support inspecting the guest

- [x] 1.1 Test and implement the guest kubectl client and optional empty catalog.
- [x] 1.2 Document the commands and render the architecture diagram.

## 2. Verify the demonstration

- [x] 2.1 Check the catalog and pod states during deployment, launch and exit in a disposable VM.

## Evidence

- With no active session the client failed before contacting a cluster. Offline tests used a different session port, namespace and host kubeconfig.
- The guest started with GNOME and no PodTemplates. Applying the full development configuration added Firefox to the app grid and template list while keeping the GNOME pod.
- Launching Firefox created one running browser pod. It displayed `example.com`. Closing the window removed that pod while leaving the launcher and template installed.
- The documentation build included the light and dark architecture diagrams. Both renders showed the display, Wayland socket and guest profile.
