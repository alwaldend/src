## 1. Airflow prerequisites

- [x] Add the project scaffold, split DNS, and standalone Vault AppRole root.
- [x] Register the component with the shared Vault memberships and document bootstrap.

## Archive review

Airflow AppRole and OIDC membership reference global admins. DNS declares
public ingress plus a direct DC1 guest address.
