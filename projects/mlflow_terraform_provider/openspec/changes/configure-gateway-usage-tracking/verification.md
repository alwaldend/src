## Verification

Terraform 1.14.8 created a tracking-enabled endpoint on MLflow 3.18.0 using a
Vault-issued bearer token. A request to a loopback model stub produced a
gateway experiment trace carrying the fixture input and output. Disabling
and re-enabling tracking preserved the endpoint ID. Renaming the endpoint
with the setting omitted preserved the enabled server setting.
