## Decisions

Use the existing Vault AppRole and Vast.ai rental modules. Keep the runtime on loopback behind the shared HTTPS proxy. The rental root owns the generated web login. Its AppRole can delete the login metadata when the rental is released. The operator supplies a compatible pinned image.
