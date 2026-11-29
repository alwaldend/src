## Decisions

Use one opt-in policy per AppRole. Allow only selected hash algorithms for the
key named after the role. Replace the role's general private KV access with read access to the public
certificate entry. Existing roles that omit
the option keep their current policies.
