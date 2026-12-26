## Context

The download service already publishes F-Droid files under its infrastructure namespace.

## Decisions

Use the same CNAME in the public and dc1 views so each client follows its
existing download endpoint. Traefik handles HTTPS and routes the original
host name to a separate Nginx virtual host rooted at the existing publication
directory. Each repository publishes into a named subdirectory. The same
static file mapping serves Alwaldend and any additional repositories.
