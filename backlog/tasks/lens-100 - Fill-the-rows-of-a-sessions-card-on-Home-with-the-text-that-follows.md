---
id: LENS-100
title: Fill the rows of a session's card on Home with the text that follows
status: To Do
assignee: []
created_date: '2026-12-26T22:21:38Z'
labels: []
dependencies: []
ordinal: 90000
workflow_history:
  - at: '2026-12-26T22:21:40Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seen by the maintainer on v0.2.0: the card of a session showed the first line of a reply, which ended in a colon, and then empty rows down to its lower edge, because the reply went on with a numbered list after an empty line. The rows of the last words carry the text that follows, lines of a list too, each as it reads with its number or dash, and empty lines are left out.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A reply that goes on as a list after an empty line fills the rows of the card, with the number or dash of each line
- [ ] #2 No row of the last words is empty while text follows
<!-- AC:END -->
