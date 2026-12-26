## Approach

Use the shared Codex profile role to install a separate home on dev1, and
include the workstation's managed Codex configuration and instructions. Read
the gateway hostname from the MLflow DNS declaration. Use the gateway's
OpenAI Responses route with the existing `openai-sol` alias and HTTP streaming.

Use Codex's provider authentication command to read a dedicated MLflow token
from the existing development AppRole's Vault namespace. The command runs the
repository's Vault target from the managed checkout. The operator supplies a
token for an MLflow account with permission to use the intended endpoint.

Proceed with the isolated home and the existing Vault access path. A shared
provider setting would affect concurrent sessions. Reusing the Terraform
administrator identity would grant gateway management access to an inference
client. The dedicated token keeps gateway usage under the selected MLflow
account and allows rotation without redeploying the profile.

## Validation

Check that the profile rejects a home symlink, renders valid Codex settings,
and selects the Responses route and endpoint alias. A local fixture exercises
the Vault command wiring, bearer header, text streaming, and a tool round
trip. Missing credentials, disabled endpoints, and upstream Responses support
are distinct failure modes. Live inference requires enabling the gateway
endpoint through the MLflow deployment workflow.
