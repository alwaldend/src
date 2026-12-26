## Deployment on 2026-12-14

PR #293 at `57298bd87` supplied the migration configuration. The first
AppRole apply was interrupted at confirmation and released its lock.
The reviewed foreground apply imported all 11 existing bindings, added
the rental group and membership lookup policy, and updated the issuer
and host metadata policy in place. It destroyed nothing.

The shared Vault apply targeted only the old Vast.ai module and its three
policies. It dropped their state bindings without changing any live objects.
Readback confirmed all 13 managed bindings in the project backend and
zero remaining issuer bindings in shared Vault.

The team apply moved the image generation and llama key and delivery
addresses in place. It added, changed and destroyed zero resources.
The internal rental key and both component keys retained their deliveries.
No GPU was rented. The temporary imports, moves and removals were retired.

## Post-cleanup verification

Full plans for the AppRole and alwaldend roots showed no changes. The full
shared Vault plan retained only the same three unrelated membership updates
in the Forgejo package writers, Forgejo users and TrueNAS user groups.
These were excluded from the scoped apply. The provider also warned that
its Yandex Cloud version check was unavailable.

Single-path capability checks using the image generation and llama AppRoles
confirmed read access to each role's own key and denial in both directions
for the other role's key. No key values were read by those checks.
