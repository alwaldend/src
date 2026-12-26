## 1. Locate the offline fixture

- [x] 1.1 Confirm the fixed path is absent from the archived module.
- [x] 1.2 Resolve the package at analysis time and test both layouts.

The original SDK test reported a missing executable with the fixture
extracted at the module root. The corrected test returned the expected
offline response in both the checkout and the relocated fixture layout.
