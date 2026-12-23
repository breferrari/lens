---
id: LENS-12
title: Finish Home for sessions
status: To Do
assignee: []
created_date: '2026-12-23T17:04:35Z'
updated_date: '2026-12-23T17:22:32Z'
field_updated_at:
  content: '2026-12-23T17:22:32.461Z'
labels: []
milestone: m-0
dependencies:
  - LENS-9
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 11000
workflow_history:
  - at: '2026-12-23T17:04:37Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Who needs me, and what the others do. FR-001 to FR-005 for sessions, story 1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Waiting sessions are at the top within 2 seconds, with what they want and since when
- [ ] #2 A session at rest whose last message ends in a question counts as waiting
- [ ] #3 The summary counts who waits, the Home button of other screens shows that number, and both match the prototype as far as their sources exist
- [ ] #4 With the session source made to fail, Lens says so and never that nothing is waiting
- [ ] #5 TestInvariant5: control codes in names and messages do nothing
- [ ] #6 The parts of Home that exist match the saved screens at 50 and 104 columns. The plan lists each difference with its reason
- [ ] #7 Below 50 columns, or in a very short pane, who waits and a way back are still there
- [ ] #8 Wide characters, emoji, accents and right-to-left marks do not break the layout
<!-- AC:END -->
