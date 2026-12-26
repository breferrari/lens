---
id: LENS-94
title: Let a session that waits be answered from its page without scrolling
status: Done
assignee: []
created_date: '2026-12-26T22:11:44Z'
updated_date: '2026-12-26T22:23:58Z'
field_updated_at:
  status: '2026-12-26T22:23:58.456Z'
  content: '2026-12-26T22:23:58.456Z'
labels: []
dependencies: []
ordinal: 84000
workflow_history:
  - at: '2026-12-26T22:11:48Z'
    status: To Do
  - at: '2026-12-26T22:23:58Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen by the maintainer on v0.2.0: the page of a session whose last turn ended in a question in plain text says that it asked and waits, and nothing to answer with is in sight. The card on Home says answer and leads to this page. What must be possible from the page: write the answer and send it to that session, in the way the page already sends a message, and that has to be visible without scrolling when the session waits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On the page of a session that waits with a question in plain text, the way to write to it is on the first screen
- [x] #2 What is written is sent to that session in the way a message is sent today
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Built as the coordinator ruled: when a session waits, its buttons stand straight under what it said, before the cards of its work; the one that writes is the filled one and says Answer it; a session that does not wait keeps its buttons at the end. On a page without the room for everything the buttons stay at its end, where they are in sight without scrolling. No new way of sending. What stood at the bottom of the maintainer's own page was not seen.
<!-- SECTION:NOTES:END -->
