# comfyui-routing Specification

## Purpose

Define the dev1 ComfyUI DNS and HTTPS routing alongside T3 Code.

## Requirements

### Requirement: ComfyUI host routing and DNS

Dev1 SHALL declare `comfyui.dev1.dev.alwaldend.com` with a site-local A
record pointing to dev1 and a public CNAME pointing to ingress. The backend
name `dc1.comfyui.dev1.dev.alwaldend.com` SHALL point to dev1 in both
views. Local Traefik SHALL match the service hostname and forward to
`http://127.0.0.1:8188` using the Vault TLS resolver.

#### Scenario: Render ComfyUI configuration

- **WHEN** the checked-in DNS and Traefik definitions are evaluated
- **THEN** local and public DNS follow the T3 Code view pattern
- **AND** the ComfyUI HTTPS router forwards to loopback port 8188
- **AND** the existing T3 Code route is preserved
