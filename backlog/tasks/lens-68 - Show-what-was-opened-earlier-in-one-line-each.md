---
id: LENS-68
title: Show what was opened earlier in one line each
status: Done
assignee: []
created_date: '2026-12-25T15:57:25Z'
updated_date: '2026-12-25T16:26:49Z'
field_updated_at:
  status: '2026-12-25T16:26:49.379Z'
  content: '2026-12-25T16:26:49.380Z'
labels: []
dependencies: []
references:
  - specs/001-first-version/spec.md
ordinal: 62000
workflow_history:
  - at: '2026-12-25T15:57:27Z'
    status: To Do
  - at: '2026-12-25T16:21:36Z'
    from: To Do
    status: In Progress
  - at: '2026-12-25T16:26:49Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
What was opened earlier are boxes with only a name and a button. The maintainer decided on lines like those of the mentions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each has one line, and two on a phone: sign, name, what it is, how it stands and when it was opened
- [x] #2 A tap on the line opens it again, and the boxes are gone
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Home has a line for each page that was open, under a heading of its own, and the boxes are gone.

1. TestWhatWasOpenedEarlierIsInLines at 46, 137 and 288 columns, TestWhatIsSaidAboutAPageThatWasOpen.
2. TestHomeOpensAgainWhatWasOpenedEarlier, TestTwoPagesWithOneTitleAreBothOffered.
<!-- SECTION:FINAL_SUMMARY:END -->
