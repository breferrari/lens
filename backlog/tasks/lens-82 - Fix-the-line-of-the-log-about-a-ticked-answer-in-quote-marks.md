---
id: LENS-82
title: Fix the line of the log about a ticked answer in quote marks
status: To Do
assignee: []
created_date: '2026-12-26T15:41:54Z'
labels: []
dependencies: []
references:
  - docs/reading-a-question.md
ordinal: 74000
workflow_history:
  - at: '2026-12-26T15:41:58Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the last page of a dialog, the real program puts a ticked label that has a comma or a quote mark into quote marks, with a backslash before a quote mark inside. Lens compares that page with what it sent and writes the result into its log. For such a label it writes that they are not the same, though they are. Seen 6 times in 30 real dialogs, and each of those answers was right. Only the line of the log is wrong: what was sent is not touched. There is no capture of such a last page yet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A capture of a last page with a ticked label in quote marks is test data, after the maintainer's yes to the session
- [ ] #2 For that page the log says that the answer is the same, and for a different label that it is not
<!-- AC:END -->
