## Verification

A disposable Vault server and the pinned MLflow OIDC runtime completed the
Vault authorization-code and PKCE exchange through MLflow's login and
callback routes. A JSON API fixture created the bound administrator account
on the first pass, verified it on the second, and logged out after each pass.
No HTML was parsed or access token created.

MLflow rejected a second AppRole's token for the same audience. The gateway
root's AL configuration selects the existing MLflow AppRole and a separate
Vault state path. The disposable account authenticated as an administrator
with a fresh Vault bearer token. Terraform created and removed the gateway
resources, recorded a trace, and produced a no-change plan.

The bootstrap command was built through Bazel. Production Vault login and
shared ingress remain unverified.

The gateway root read the API keys and revisions from disposable Vault KV
entries. Writing a new OpenAI version updated only its existing gateway
connection. OpenRouter retained its original revision, and a follow-up plan
reported no changes. Terraform state contained neither API key.
