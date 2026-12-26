## Deployment on 2026-12-26

The initial NAS plan could not resolve the owners of three AppRole namespaces.
Two separately authorized applies created the llama, static_site and vllm
accounts with generated passwords and Vault records, then their three datasets
and ACLs. The NAS reported all three datasets encrypted and unlocked.

The management reservation was active. Router1 reported no lease, DNS record
or ARP entry for the app address outside its pool. TrueNAS reported no pending
network changes. Terraform adopted network settings, UI and interface in
place. The gateway and resolver were pinned to their current values.

TrueNAS rejected the first UI restriction because the address came from DHCP.
The staged interface apply made the existing management address static alone.
After the API listed it as an available UI binding, Terraform restricted the UI
and added the alias. The UI remained reachable only on the management IPv4
address. The temporary imports were removed.

Both addresses served Nextcloud on the old port. The backend A records moved
first. Once the public gateway resolved the new address, Terraform changed
the app binding and retained certificate ID 6. The status endpoint returned
HTTP 200 without maintenance or an outstanding database upgrade. The root
redirected to the canonical login URL, which returned 200. Unauthenticated
WebDAV returned 401. The DC1 cloud alias then switched to the backend name.

The local resolver returned the dedicated IP and the public resolver returned
the public gateway. A direct HTTPS request using normal DC1 DNS returned 200.
Full plans for the TrueNAS and NAS DNS roots showed no changes.
