## 1. Correct skill selection and guidance

- [x] 1.1 Separate missed reads from failures after selection in the live results.
- [x] 1.2 Clarify skill descriptions and expose them in the live catalog.
- [x] 1.3 Clarify decision scope, evidence, authority and prose preservation.

## 2. Verify behavior

- [x] 2.1 Check skill metadata, discovery and the offline evaluation harness.
- [x] 2.2 Run all six live suites with unchanged cases and inspect selection and grades.

## 3. Check evaluation validity

- [x] 3.1 Check whether the judge receives the request and challenge the editing assertions with counterexamples.
- [x] 3.2 Include the request in grading and distinguish conditional authority from an unconditional instruction.
- [x] 3.3 Test exact formatting mechanically and check prose meaning against the source.
- [x] 3.4 Verify request visibility and grading across the corrected suites.

## Verification

- The six live suites passed 26 of 27 cases after the first instruction and
  catalog edits, with the original graders. The remaining routine review
  skipped the skill and speculated about an unstated language feature.
- All 17 original judgments included the rubric and answer but omitted the
  user request. The offline judge context test reproduced all seven missing
  requests in Decision Review and passed all seven after the fix.
- The original editing assertions accepted a reversal of availability, a
  negative readability verdict, reversed deployment facts, and a four-sentence
  joke. The corrected grader rejected all four and accepted both valid controls.
- In a second control set, the judge correctly rejected a joke that dropped
  the command. All six valid answers passed after supplying a replacement
  command, including an opening apostrophe and an unrelated numeral in a name.
- After the grading changes, all six live targets passed. All 21 rubric
  judgments contained the request, answer and rubric. The two positive
  quality routing cases read the skill and the quoted edit left it unused.
- After the last editing assertion changes, Spellcheck passed all six
  cases again. The final result artifacts matched all 27 original requests
  and all current assertions. All 27 passed with no provider errors.
