## 1. Package reusable Kustomizations

- [x] 1.1 Give the CA and operator separate packages and check the CA updater and generated copy.
- [x] 1.2 Document component and deployment ownership, add a skill evaluation case and validate it offline.
- [x] 1.3 Compare the reusable components and combined bootstrap against the prior renders.

## Verification

The CA and operator renders are byte-identical to their previous outputs. The CA freshness test checks the public certificate against its canonical source. The combined bootstrap renders the same 15 objects. Offline skill validation and routing tests passed.
