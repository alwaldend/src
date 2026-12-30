## 1. Update access prerequisites

- [x] 1.1 Remove retired release references and document the unavailable deployer.
- [x] 1.2 Verify the issuer, audience and subject against the retained Talos setup.

## Verification

The issuer record still uses the Flux API endpoint. The Talos module derives the audience and service account subject from the Harbor cluster name, with the administrator binding enabled.
