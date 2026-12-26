## Decision

Treat an omitted nameserver list as the gateway and an explicit empty
list as a request to omit the resolver patch. Keep the CA bound to the
Forgejo registry endpoint and allow disabling it independently. Caller
patches continue to run after the built-in configuration.
