## 1. Split Operator routes

- [x] 1.1 Test the two views against the public gateway's HTTPS backend.
- [x] 1.2 Document the browser certificate requirements.

The Ansible route test failed with the old CNAME and passed with split
DNS. Verified the rendered public and DC1 paths in the ingress diagram.
