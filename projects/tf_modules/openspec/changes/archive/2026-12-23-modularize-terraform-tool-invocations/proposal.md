## Why

Terraform roots currently construct executable calls directly. Give each
operation a shared module so its inputs, credentials, lifecycle, and state
migration are explicit.

## What Changes

- Extract the Forgejo, GitLab, and Xen Orchestra tool operations into
  `projects/tf_modules` and package them with their callers.
- Move the managed resource addresses without changing provisioner behavior.
- Document the module-first fallback in the repository infrastructure skill.

## Impact

Six Terraform roots consume the modules. Their backends and credential
injection are unchanged. Existing state needs the declared moves on the next
authorized apply.
