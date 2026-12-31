## 1. Limit configuration updates

- [x] 1.1 Tag the existing account configuration task.
- [x] 1.2 Check the packaged task selection and playbook syntax.

## Verification

The packaged dev playbook listed no tasks for `--tags bazelrc` before
the change. It now selects just the configuration copy once per host.
The packaged syntax check passed.
