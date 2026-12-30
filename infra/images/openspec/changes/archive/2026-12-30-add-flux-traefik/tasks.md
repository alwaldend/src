## 1. Update the Traefik index

- [x] 1.1 Pin and verify the official v3.8.3 image index and expose the inventory to sync tests.
- [x] 1.2 Publish only this image through the Traefik target and verify its Forgejo digest.

## Verification

The official index matched Docker Hub's digest. The user authorized publication of Traefik v3.8.3 to Forgejo. After publication through the Images target, the anonymously fetched index matched the upstream bytes, including all six Linux architectures.
