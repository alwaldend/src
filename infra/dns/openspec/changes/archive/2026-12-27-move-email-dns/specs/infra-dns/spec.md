## MODIFIED Requirements

### Requirement: Reconcile DNS through its owner's Terraform state

Terraform-managed DNS SHALL use the shared DNS packaging with an owner-local
`dns/` root and state. Terraform DNS commands SHALL use the owner's Vault
AppRole and DNS credentials without selecting service provisioning settings.
Service commands SHALL retain their independent state and authentication.
The root SHALL consume the owner's canonical
`dns/dnsconfig.json` and use the provider views that owner requires. Provider
instance keys SHALL remain stable across value-only changes. Empty inventories
do not require an operational root.

#### Scenario: Email takes ownership of mail records

- **WHEN** mail moves to the independent Email root
- **THEN** only mail bindings transfer to Email's backend
- **AND** GlobalSign keeps its existing DNS backend and addresses in both views

#### Scenario: DNS currently shares provisioning state

- **WHEN** the DNS configuration moves to its dedicated root
- **THEN** the old root SHALL relinquish DNS bindings without deleting records
- **AND** the operator SHALL complete the state transfer before ordinary plans or applies from the new revision
- **AND** an authorized transfer SHALL import the same provider IDs and verify a no-change plan
- **AND** provisioning SHALL retain any canonical declaration inputs it uses for host configuration

#### Scenario: An owner already has independent DNS state

- **WHEN** the owner adopts shared packaging
- **THEN** its existing backend and Terraform resource addresses SHALL be preserved

### Requirement: One declaration file owns each DNS name

Outside the zone apex the linter SHALL require one owner per canonical name
across types and views. At the apex it SHALL keep routing (A, AAAA and
CNAME) together and allow independent owners for MX, NS and distinct TXT
values. Overlapping views SHALL reject duplicate TXT ownership and competing
SPF policies across files. Diagnostics SHALL identify both files and keys.

#### Scenario: Website and mail share the apex

- **WHEN** a website owns apex routing and Email owns apex MX and mail TXT
- **THEN** lint accepts both owners

#### Scenario: Independent domain verification

- **WHEN** DNS declares GlobalSign verification and Email declares mail TXT records at the apex
- **THEN** lint accepts both owners

#### Scenario: Conflicting apex TXT values

- **WHEN** two files declare the same apex TXT value or competing SPF policies in overlapping views
- **THEN** lint reports the conflict even when the keys or TTLs differ

#### Scenario: Routing split across views

- **WHEN** different files own the public apex alias and DC1 apex addresses
- **THEN** lint fails and identifies both files

#### Scenario: One file manages multiple records for a name

- **WHEN** one file declares several values, types or views for a name
- **THEN** ownership lint accepts the sole source

#### Scenario: Different files split a name across types or views

- **WHEN** one file declares an A record and another an AAAA record or a
  different view for the same name
- **THEN** lint fails and identifies both source files

### Requirement: Preserve live records during transfer

Operational cutover SHALL audit active and scheduled central writers, stop
identified competing writers, and coordinate one owner at a time. Evidence
SHALL state the audit's coverage and unavailable observations. Each existing
record SHALL be imported using its actual provider ID into exactly one owner
state, followed by a no-change adoption plan before writes. Fresh complete
inventories MAY establish missing declarations for an exact additions-only
plan that preserves every existing record. Endpoint-owning batches SHALL
verify an independent authenticated recovery path first.

Adopted domain verification and mail records SHALL retain enabled ownership
in their respective DNS roots. Reconciliation against the adopted states
and unchanged declarations SHALL propose no record additions, changes,
replacements, or deletions and SHALL preserve unrelated provider records.

#### Scenario: An owner is adopted

- **WHEN** its authorized cutover runs
- **THEN** exact-ID imports preserve existing records
- **AND** the operator coordinates exclusive active writers and verifies
  unrelated records remain unchanged

#### Scenario: Deploy verified missing declarations

- **WHEN** complete provider inventories establish that declared names are absent
  and conflict-free
- **THEN** the reviewed DNS plan creates only those missing declarations
- **AND** every existing provider identity and attribute remains unchanged
- **AND** a follow-up DNS plan contains no changes

#### Scenario: Inspect the prepared shared-record defaults

- **WHEN** the shared `tf` root uses its checked-in defaults before its
  authorized adoption revision
- **THEN** shared-record ownership is disabled and the root retains the
  canonical shared declaration and module inputs

#### Scenario: Inspect adopted shared-record defaults

- **WHEN** the DNS and Email roots use their checked-in defaults
- **THEN** verification and mail records are enabled in their declared views

#### Scenario: Reconcile existing shared records

- **WHEN** both roots plan against transferred state and unchanged declarations
- **THEN** neither proposes record additions, changes, replacements, or deletions
- **AND** unrelated provider records remain unchanged
