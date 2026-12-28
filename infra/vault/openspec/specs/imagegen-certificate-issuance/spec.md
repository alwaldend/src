# imagegen-certificate-issuance Specification

## Purpose

Limit ComfyUI rental certificate issuance to the component deployment role.

## Requirements

### Requirement: Image generation server certificates

The image generation deployment AppRole SHALL be able to issue a server certificate for a rental IP with a lifetime of at most 24 hours, using a dedicated role on the existing server intermediate.

#### Scenario: Issue a rental certificate

- **WHEN** the controller requests a leaf for an assigned rental address
- **THEN** the policy SHALL allow issuance for this role and mount metadata reads without granting issuer administration or client certificates
