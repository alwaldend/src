## 1. Host commands

- [x] 1.1 Declare the source inputs and build the four release commands.
- [x] 1.2 Exercise the executables in worker and clean builds and document use.

The smoke test ran with a local repository override containing the eight
locked projects used by Microfactory. Both execution modes produced the
same four binaries as the upstream driver stopped before launching Soong.
Wildcard tests passed without the override or a full source sync.
