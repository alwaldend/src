# DC1 ingress deployment

## Vault state transfer

On 2026-12-06, the ingress root imported the existing AppRole, entity,
alias, group, SSH signing role, and policies. The reviewed apply imported 11
resources, added six DC1 ACME resources, and changed or destroyed zero existing
objects. The central backend then released its 11 duplicate bindings. State
list verification found zero ingress objects in the central backend and 17
objects in the ingress backend. Both Vault roots subsequently planned no
changes.

## VM and private DNS

The full setup plan proposed unrelated updates to two public WireGuard
resources and the public Yandex KMS key. A refresh-only apply was canceled
after approval review rejected recording the RouterOS provider's unmodeled
`client_allowed_address` field. Native Terraform state moves recorded the 11
declared resource-address changes without refreshing public state.

Xen Orchestra initially denied VM creation. A targeted update granted the
existing ingress resource set access to the DC1 template, network, and storage.
The unrelated OIDC configuration replacement was excluded. The next
DC1-only apply created `host1.dc1.ingress.alwaldend.com`. A follow-up
resize apply returned success and restarted the guest, but both the next
Terraform plan and Xen's VDI inventory still reported approximately 5 GiB
against the declared 20 GiB. The DNS apply published only the DC1 A record
for `192.168.10.67`.

The initial SSH host key was verified against its public key exchange on the
guest's dedicated virtual interface through the trusted Xen host. The bootstrap
Ansible run used strict host-key checking with that key.

## Service verification

The shared Ansible playbook completed with the `dc1_ingress` limit. A LAN
request to `https://host1.dc1.ingress.alwaldend.com/ping` connected to
`192.168.10.67`, verified the certificate against the repository root CA, and
returned HTTP 200 with body `OK`. The same path over HTTP returned 301 with
the HTTPS URL as its destination.

## Public apply and Nextcloud cutover

The public setup apply updated the RouterOS WireGuard interface and peer and
the Yandex KMS key in place. The next full plan again showed the same public
provider differences and the previously recorded DC1 disk size. The public
VM reached the Nextcloud backend over WireGuard with verified TLS and HTTP 200.

The ingress AppRole root added `cloud.alwaldend.com` to both existing DC1
server certificate roles. The shared playbook installed the DC1 Nextcloud
route. The first ACME challenge reached the old target cached by the Vault
host. After the cache expired and the Traefik playbook activated the DC1
HTTPS resolver, certificate issuance succeeded. The Nextcloud status and
login endpoints returned HTTP 200 over verified TLS without a client certificate.
