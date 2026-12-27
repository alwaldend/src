## 1. Improve reading and measurement

- [x] 1.1 Test and improve historical example selection for recurring terms.
- [x] 1.2 Test and reduce repeated review context without losing changes or coverage.
- [x] 1.3 Test and flag ambiguous attribution in multi-speaker exchanges.
- [x] 1.4 Check scene and author breaks and written clues, and measure helper calls, response speed and compaction.

## 2. Verify

- [x] 2.1 Update the documented workflow, run book tests and verify representative handoffs.

## Verification

- The dialogue regression reproduced two indistinguishable surnames and
  an unlabelled answer in a three-person conversation. The validator
  now flags both and leaves the decision to the bilingual reader.
- Replaying nine handoffs using the earlier glossary recovered six
  previously missed names and titles within the two-example limit.
  This replay does not establish a reduction in live lookup requests.
- The previous review already merged adjacent edit neighborhoods. The
  change removes repeated checkpoint digests and can recover an exact
  unconfirmed revision. Changed evidence forces a fresh read.
- The old search count missed commands bundled in helpers. Replaying a
  100-chapter session identified 461 lookup calls within 884 completed
  translator executions, 872 with command evidence. A measured 322 long
  responses accounted for 942,975 output tokens in 21,795.672 seconds.
  Request totals and 13 timed translator compactions were unchanged.
- The new source check matched 114 scene breaks and 13 author dividers
  against a complete second edition. A separate repair restored 19
  missing marks in earlier chapters. Both EPUBs passed verification.

## 3. Follow-up during the run

- [x] 3.1 Exclude repeated speakers described by actions, then replay the first ten live entries.

The first ten live entries produced six false speaker warnings from action
phrases attached to names. The regression test and a replay of the same ten
entries confirm that the filter drops those warnings. Replaying the previous
ambiguous exchange and surname clue still flags both. The check is heuristic
and cannot decide whether two different labels identify the same person.

A follow-up check also covers a modifier before the speaker’s name.
The original warning still appears when one character looks at a different
speaker. Publishing earlier revisions during the live run interrupted
readers waiting on the prior manifest. They resumed from checkpoints.
The skill now schedules separate pin changes outside active reading.
