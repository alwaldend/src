## Decisions

Use the shared Android manifest rule to derive the Android release code from
the stamped repository version. Development builds keep code `1`. The
signing command uses the existing key in the app's Vault namespace.
