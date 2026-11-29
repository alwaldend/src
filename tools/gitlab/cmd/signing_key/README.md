# GitLab SSH signing key enrollment

`signing_key ensure` uses the current GitLab account to enroll a public SSH
key with signing-only usage. Supply `GITLAB_API_URL`,
`GITLAB_SIGNING_KEY_TITLE`, `GITLAB_SIGNING_PUBLIC_KEY`, and a
`GITLAB_TOKEN` through the caller's credential injection. Configure an HTTPS
API URL such as `https://gitlab.example.com/api/v4/`.

The command accepts an already enrolled key when its scope is signing only.
It reports a scope mismatch for a matching key with different permissions.
