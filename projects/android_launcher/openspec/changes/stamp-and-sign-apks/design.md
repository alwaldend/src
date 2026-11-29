## Decisions

Use the shared Android manifest rule to derive the Android release code from
the stamped repository version. Development builds keep code `1`. The
signing command uses the existing app certificate and the app's Vault Transit key.
