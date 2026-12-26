## 1. Operator access

- [x] 1.1 Test the two CNAME routes, TLS name and Vault login.
- [x] 1.2 Split the DNS views and preserve the existing record bindings.
- [x] 1.3 Update both diagrams and verify the resulting packages.

The Terraform test failed against the shared route and passed after the
split. Offline normalization verified the old and new record keys. Both
DNS plan and apply packages include the move. Rendered both diagrams.
Live address availability, TLS and login checks remain deployment steps.
