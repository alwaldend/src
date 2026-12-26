## Verification

The live image launcher checked the portal name `Llama.cpp`. Its startup
log reported that it skipped startup while the existing primary route was
named `llama`. The provider showed the rental running and HTTPS authenticated
successfully, but the reverse proxy returned 502 because the service was absent.

Offline rendering confirmed the corrected name at port 18000 and byte-identical
ComfyUI startup. The shared module and caller validation passed. Live inference
requires a reviewed replacement using the corrected startup script.
