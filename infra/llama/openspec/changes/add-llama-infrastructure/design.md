## Decisions

Use the existing Vault AppRole and the shared Vast.ai offer module. Manage the rental directly with the Vast.ai provider. Keep the runtime on loopback behind the image-owned HTTPS proxy. The rental root owns the generated web login. Its AppRole can delete the login metadata when the rental is released. The default release tag comes from the worker release metadata. Startup arguments contain only public model settings. Traefik receives the bcrypt login and TLS material in its private configuration over SSH.

Wait for the connection details before issuing a short-lived IP certificate in Vault. Require verified SSH delivery before publishing the endpoint. Keep the paid contract on timeout or installation failure.
