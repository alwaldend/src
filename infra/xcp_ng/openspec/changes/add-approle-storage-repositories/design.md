## Decision

Proceed with one SR per AppRole on the shared pool, using encrypted SMB exports owned by NAS. Each AppRole administers its own SR through XO. Shared SR admin would expose other workloads' disks. VM-first import under an ordinary resource set would preserve isolation but would keep the ordering the user wants to avoid. Separate physical pools would be unnecessary.

## Implementation

Read the same canonical Vault AppRole group that already determines the resource sets. Preserve the runner cache command and marker while reusing its creation logic. Verify the matched storage owner, pool, and type before passing an ID to the ACL or resource set. A matching repository is reused. A conflict fails, with no automatic deletion. Existing inventory assignments continue alongside the additional repositories.

Apply the NAS VM storage stage first. The website resource set uses the diskless Generic Linux BIOS template for an x86-64 Nanos VM. A reusable XO template still requires separate pool authorization. AppRoles pending OIDC synchronization receive the object ACL on the next apply after first login.
