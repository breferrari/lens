---
id: LENS-26
title: Send Yes, No and Status? to a session at rest
status: To Do
assignee: []
created_date: '2026-12-23T17:05:13Z'
updated_date: '2026-12-23T22:02:41Z'
field_updated_at:
  content: '2026-12-23T22:02:41.643Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FR-012 to FR-014, FR-016, story 3.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The exact words are on screen before the confirming tap, and arrive once
- [ ] #2 TestInvariant2: nothing is typed over a draft, or when Lens cannot tell
- [ ] #3 TestInvariant3 and 13 hold for messages too
- [ ] #4 While a session works the buttons are off, and Lens says why
- [ ] #5 The code that reads the message box is fuzzed the way LENS-15 does it for prompts, with the captures as starting cases: no odd screen makes a draft look like an empty box
- [ ] #6 Just before Enter, the box holds exactly the text that Lens typed. If a character was added in the wait, Enter is not pressed and Lens says so
- [ ] #7 Every capture in message-box leads to what its index says, and shell mode is never taken for an empty box
<!-- AC:END -->
