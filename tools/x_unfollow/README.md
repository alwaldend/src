---
title: X Following Review
description: Review an X Following list against a local interaction report
---

The [browser userscript](https://forgejo.alwaldend.com/alwaldend/src/src/branch/master/tools/x_unfollow/cmd/x_following_review.user.js) matches accounts in
your own X Following list by numeric account ID. It uses the English X web
interface and retains accounts marked **Follows you**.

1. Install the script in your existing userscript manager, or run its contents
   as a browser DevTools snippet on your own X Following page.
2. Select your report and set **Maximum interactions**. The default is zero.
   Set it to one to include accounts with exactly one recorded interaction.
3. Use **Review next** to locate a candidate without submitting an unfollow.
   To process eligible accounts from the current scroll position, choose
   **Start unfollowing**. Start at the top to review the whole list.

Automatic mode verifies each account and the native X confirmation dialog.
It submits at most one request at a time and spaces confirmations at least
2.5 seconds apart. A rate limit pauses requests for at least one minute before
the tool checks the row again. **Stop** pauses the run. If the preview stops
rendering rows, scroll manually to the last reviewed area and resume there.
If X leaves a dialog open or the result is uncertain, check the account
before restarting.

The report can be a JSON array or an HTML interaction report with that array
embedded in a `<script type="application/json" id="report-data">` element.
Extract HTML reports from their archive before selecting them. Each record
must have a unique numeric account ID stored as a string and a nonnegative
integer total. For example:

```json
[{ "id": "9007199254740993", "total": 0 }]
```

The report stays in browser memory. The tool stores the cooldown deadline
locally and uses your existing X login. It does not collect credentials.

Run the offline browser test with:

```sh
bazel test //tools/x_unfollow/test:following_review_test
```
