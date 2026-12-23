---
id: LENS-26
title: Send Yes, No and Status? to a session at rest
status: Done
assignee: []
created_date: '2026-12-23T17:05:13Z'
updated_date: '2026-12-23T22:40:09Z'
field_updated_at:
  content: '2026-12-23T22:40:09.433Z'
  status: '2026-12-23T22:40:09.433Z'
labels: []
milestone: m-0
dependencies:
  - LENS-17
  - LENS-25
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 24000
workflow_history:
  - at: '2026-12-23T17:05:15Z'
    status: To Do
  - at: '2026-12-23T22:40:09Z'
    from: To Do
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-012 to FR-014, FR-016, story 3.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The exact words are on screen before the confirming tap, and arrive once
- [x] #2 TestInvariant2: nothing is typed over a draft, or when Lens cannot tell
- [x] #3 TestInvariant3 and 13 hold for messages too
- [x] #4 While a session works the buttons are off, and Lens says why
- [x] #5 The code that reads the message box is fuzzed the way LENS-15 does it for prompts, with the captures as starting cases: no odd screen makes a draft look like an empty box
- [x] #6 Just before Enter, the box holds exactly the text that Lens typed. If a character was added in the wait, Enter is not pressed and Lens says so
- [x] #7 Every capture in message-box leads to what its index says, and shell mode is never taken for an empty box
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The hint "? for shortcuts" is not used after all: a status line or a mode such as auto mode takes its place. The cursor tells a space from an empty box instead. With the help open the box counts as empty, because a text closes the help and stands in the box. The index of the captures says so now. Tried in a throwaway session: typed without Enter, refused over a draft, sent one message, answered one question. A question in plan mode has the file of the plan above it, which Lens refused at first; that is a capture now.
<!-- SECTION:NOTES:END -->
