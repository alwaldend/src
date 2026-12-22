## Decisions

Use the shared Ubuntu image with the existing llama.cpp, CUDA and UI archives. Use llama.cpp for downloads and inference. Traefik handles TLS, authentication and health checks. Atomically replace its configuration over SSH. Use one image across profiles and verify model-specific downloads before launch.

## Risks

Changing the runtime image replaces a rental. Validate without starting a paid instance.
