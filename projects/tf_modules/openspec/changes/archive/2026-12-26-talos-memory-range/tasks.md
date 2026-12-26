## 1. Configure node memory

- [x] 1.1 Cover fixed and dynamic RAM and invalid bounds with offline tests.
- [x] 1.2 Pass the validated limits to the seeded VM and document sizing risks.

## Evidence

The original module ignored an invalid minimum. After the change, all
17 Terraform cases and the module's formatting and validation checks
passed. The tests cover the requested 2–4 GiB range, fixed 6 GiB RAM on
another node and both invalid bounds. Guest ballooning remains untested.
