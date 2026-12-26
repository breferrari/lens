---
id: LENS-100
title: Fill the rows of a session's card on Home with the text that follows
status: Done
assignee: []
created_date: '2026-12-26T22:21:38Z'
updated_date: '2026-12-26T22:41:36Z'
field_updated_at:
  status: '2026-12-26T22:41:36.055Z'
  content: '2026-12-26T22:41:36.055Z'
labels: []
dependencies: []
ordinal: 90000
workflow_history:
  - at: '2026-12-26T22:21:40Z'
    status: To Do
  - at: '2026-12-26T22:41:36Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen by the maintainer on v0.2.0: the card of a session showed the first line of a reply, which ended in a colon, and then empty rows down to its lower edge, because the reply went on with a numbered list after an empty line. The rows of the last words carry the text that follows, lines of a list too, each as it reads with its number or dash, and empty lines are left out.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A reply that goes on as a list after an empty line fills the rows of the card, with the number or dash of each line
- [x] #2 No row of the last words is empty while text follows
<!-- AC:END -->
