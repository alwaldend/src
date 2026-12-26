## Implementation

- [x] 1.1 Move the executable and fixture to the existing tools owner and update consumers.
- [x] 1.2 Validate packaging, protocol behavior, and owner-local records.
- [x] 1.3 Complete local review and required checks; prepare the checked aggregate for guarded publication. Delivery receipts own remote publication state.

## Retirement

- [x] 2.1 Remove the image discovery executable, its fixture, and documentation after the consumer switches to a direct tag.

## Archive review

Commit a2ac82f5b retired the relocated lookup and its fixture in favor of a
direct image. The change has no delta.
