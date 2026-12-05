## Decisions

Use the complete file digest as an alternative to the existing commit
coordinate. Validate the policy before launching the scanner. Materialize
matching entries for the checked-out revision after validating the checkout.
The Git history scan continues to use commit-bound entries. Preserve original
finding events and existing unmatched-result handling.
