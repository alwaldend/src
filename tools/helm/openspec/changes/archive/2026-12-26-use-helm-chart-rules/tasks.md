## 1. Chart targets

- [x] 1.1 Reproduce and correct dependency package identity.
- [x] 1.2 Provide and test reusable chart source and archive targets.

## Evidence

The dependency analysis test reproduced the old rule reporting the library
archive as its own. It now passes with the real default library. The chart
render tests also passed. All three archives matched the bytes built from
`7e6460bd1`, including both copies of the nested default library.
