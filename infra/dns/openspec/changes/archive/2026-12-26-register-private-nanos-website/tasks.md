## 1. Configure the prerequisite

- [x] 1.1 Declare and validate the dedicated website prerequisite.
- [x] 1.2 Switch the DC1 apex, remove the preview record, and verify both DNS views.
- [x] 1.3 Remove the applied apex address moves and verify a no-change DNS plan.

## 2. Retire the local website

- [x] 2.1 Remove the DC1 apex and www overrides and verify that the resolver uses public answers.

## Archive review

b2a94f33d removed the DC1 apex and www overrides. Both DNS views now resolve
the website through the global records.
