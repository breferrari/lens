---
id: LENS-94
title: Let a session that waits be answered from its page without scrolling
status: To Do
assignee: []
created_date: '2026-12-26T22:11:44Z'
labels: []
dependencies: []
ordinal: 84000
workflow_history:
  - at: '2026-12-26T22:11:48Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen by the maintainer on v0.2.0: the page of a session whose last turn ended in a question in plain text says that it asked and waits, and nothing to answer with is in sight. The card on Home says answer and leads to this page. What must be possible from the page: write the answer and send it to that session, in the way the page already sends a message, and that has to be visible without scrolling when the session waits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 On the page of a session that waits with a question in plain text, the way to write to it is on the first screen
- [ ] #2 What is written is sent to that session in the way a message is sent today
<!-- AC:END -->
