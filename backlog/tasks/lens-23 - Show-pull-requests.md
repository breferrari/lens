---
id: LENS-23
title: Show pull requests
status: To Do
assignee: []
created_date: '2026-12-23T17:05:05Z'
updated_date: '2026-12-23T22:02:42Z'
field_updated_at:
  content: '2026-12-23T22:02:42.517Z'
labels: []
milestone: m-0
dependencies:
  - LENS-12
  - LENS-19
references:
  - specs/001-first-version/spec.md
  - specs/001-first-version/plan.md
priority: medium
type: task
ordinal: 21000
workflow_history:
  - at: '2026-12-23T17:05:07Z'
    status: To Do
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Reading only. Merging comes with its own task. FR-004, FR-023, story 4.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Home lists them in the order of FR-023, each with its state in words
- [ ] #2 Opening one shows its facts, checks, text and comments
- [ ] #3 TestInvariant8: when GitHub does not answer, the last list stays with its age, and Lens says so
- [ ] #4 A source is late when its last try failed or did not answer in time. The age shown is that of the last answer
- [ ] #5 TestInvariant5: titles, texts and comments are shown without control codes
- [ ] #6 Home counts how many are ready to merge, as the prototype does
- [ ] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
- [ ] #8 A cancelled check does not count as green. The plan lists this as a difference, with its reason
<!-- AC:END -->
