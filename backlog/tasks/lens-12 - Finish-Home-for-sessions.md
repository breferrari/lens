---
id: LENS-12
title: Finish Home for sessions
status: In Progress
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:35Z'
updated_date: '2026-12-23T17:48:52Z'
field_updated_at:
  content: '2026-12-23T17:48:52.988Z'
  status: '2026-12-23T17:48:52.988Z'
  assignee: '2026-12-23T17:48:52.988Z'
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
  - at: '2026-12-23T17:48:52Z'
    from: To Do
    status: In Progress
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

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. core: a session at rest counts as waiting when the last paragraph of its last message ends in a question mark, with the prototype's rule. MayType and the record rules stay. The tile then shows that paragraph, and other tiles the first line, both as in the prototype.
2. Events: the terminal calls back when a status changed. Rex: one `rex events --all --json` for all sessions, in internal/rex/events.go. Only program_status_changed and program_status_removed count, and a repeat of the same state does not. The loop then looks at once, at most twice a second, starts it again 10 seconds after it ends, and keeps looking every 2 seconds.
3. Small panes. The bar loses buttons in this order: Follow, Next, Full, Up. Back, Home and Down stay. When the first waiting tile does not fit whole, every session becomes one row, without headings, the last message, the age and the reason. A failure keeps a row of its own.
4. Text is measured by what the user sees as one character, with the widths that Rex 1.0.1 gives, measured in a scratch server. Direction marks are taken out. After anything but plain characters the output places the cursor again, so a wrong guess cannot move what follows.
5. Compare home-low, home-short and home-scrolled too. Update the contract and the list of differences.
<!-- SECTION:PLAN:END -->
