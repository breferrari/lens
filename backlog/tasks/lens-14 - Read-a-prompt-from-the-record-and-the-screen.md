---
id: LENS-14
title: Read a prompt from the record and the screen
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:04:40Z'
updated_date: '2026-12-23T17:34:24Z'
field_updated_at:
  status: '2026-12-23T17:33:49.095Z'
  assignee: '2026-12-23T17:22:39.670Z'
  content: '2026-12-23T17:34:24.482Z'
labels: []
milestone: m-0
dependencies:
  - LENS-8
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: high
type: task
ordinal: 13000
workflow_history:
  - at: '2026-12-23T17:04:42Z'
    status: To Do
  - at: '2026-12-23T17:22:39Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T17:33:49Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The rules in docs/reading-a-question.md. It never talks to a terminal. FR-006, FR-008, FR-009.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every capture in internal/world/testdata gives what index.json says
- [x] #2 It marks the lines that must not change before sending, and none of the lines outside the prompt
- [x] #3 Every answer to a permission prompt other than yes and no is marked as lasting, with its whole rule
- [x] #4 TestInvariant5: no control code gets through
- [x] #5 TestInvariant1, 2 and 4 hold for the reader: no offer without exactly one matching record that asks, none over typed text, and every lasting answer says its whole rule
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. A test that reads index.json, turns each capture into a Seen (translating the terminal's words), and expects the exact answers or a refusal. It fails before the code exists.
2. internal/claude/prompt.go: pick the one asking record that belongs to the session, the same before and after; find the prompt from its top line to its footer; split it by layout; compare each kind of permission with its record; mark lasting answers with their rule. Each kind of refusal is one constant text.
3. Anything not drawn as in a capture is refused. A lasting answer whose rule is not known is withheld, not guessed.
4. core: Prompt in the Agent interface, and Prompt.ByHand for the rows that lead to the pane (free text, withheld answers).
5. Hand-made variants for what the captures lack: status lines, an older prompt in the scrollback, a cut top, wide characters, a record that changed, control codes, damaged screens. Damaging any line of a good capture may never change what an answer means.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The rules are provisional until LENS-13 has tried them on the user's own setup. LENS-17, the first task that sends a prompt's answer, waits for LENS-13.

Evidence. 1: TestPromptOfEachCapture, 47 of 47 captures. 2: TestPartLeavesOutWhatIsAround. 3: TestInvariant4LastingAnswersNameTheirWholeRule, with the rules written out per capture. 4: TestInvariant5NoControlCodeGetsThrough puts seven codes into every line of every capture. 5: TestInvariant1OnlyOneRecordThatHeldDuringTheLook, TestInvariant2NoOfferOverTypedText, TestInvariant4UnknownRuleIsNotOffered.

Open for LENS-16 and LENS-17: while a subagent asks, a pane has two records, one that asks and one that works. The reader accepts that, but core.Seen.Record and core.Place want exactly one, so such a prompt is read and still cannot be sent.
<!-- SECTION:NOTES:END -->
