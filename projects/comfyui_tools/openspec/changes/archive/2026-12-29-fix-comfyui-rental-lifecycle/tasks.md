## 1. Evaluation authentication

- [x] 1.1 Reproduce missing web credentials and expired issuance access with loopback fixtures.
- [x] 1.2 Generate temporary logins, authenticate before allocation and issue certificates with fresh credentials.
- [x] 1.3 Verify denial, reuse, diagnostic redaction and packaged offline checks.

## Verification

The prior controller failed without a personal login. The loopback controller test now completes two successive rentals with an expired inherited token and allocates none when issuance is denied. The packaged AL and Vault commands opened and revoked three distinct fixture sessions for team access, the capability check and issuance. Retained rental, cleanup, diagnostic masking and offline matrix checks passed.
