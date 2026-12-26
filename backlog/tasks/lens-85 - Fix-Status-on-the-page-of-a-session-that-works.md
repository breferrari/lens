---
id: LENS-85
title: Fix Status? on the page of a session that works
status: Done
assignee: []
created_date: '2026-12-26T16:03:32Z'
updated_date: '2026-12-26T16:03:46Z'
field_updated_at:
  status: '2026-12-26T16:03:46.299Z'
  content: '2026-12-26T16:03:46.299Z'
labels: []
dependencies: []
ordinal: 75000
workflow_history:
  - at: '2026-12-26T16:03:37Z'
    status: To Do
  - at: '2026-12-26T16:03:46Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The spec says that Status? and what the user writes also go to a session that works. Own words did, Status? did not: on the page of a working session its button looked active, and a tap only said that this comes back when the session is at rest. The rule itself was right and drew the button; the tap asked another one. Found when every row of the spec's tables was checked in the running program.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On the page of a working session Status? is sent with two taps, typed once with Enter, by tap and by key
- [x] #2 Yes and No still go only to a session at rest
- [x] #3 Nothing is typed if the session starts to ask or has an unsent draft
<!-- AC:END -->
