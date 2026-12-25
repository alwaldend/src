## Decision

Use the chart directory basename with the alwaldend prefix in metadata,
archive roots and dependencies. Keep existing Bazel labels and helper names.

Component charts keep the owner and full chart basename. Omit layout
directories unless needed to distinguish charts. Third-party
charts retain their upstream names.
