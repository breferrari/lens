---
id: LENS-23
title: Show pull requests
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T17:05:05Z'
updated_date: '2026-12-23T22:36:32Z'
field_updated_at:
  status: '2026-12-23T22:36:32.952Z'
  assignee: '2026-12-23T22:30:46.725Z'
  content: '2026-12-23T22:36:32.952Z'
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
  - at: '2026-12-23T22:30:46Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T22:36:32Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5, 6, 7, 8]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Reading only. Merging comes with its own task. FR-004, FR-023, story 4.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Home lists them in the order of FR-023, each with its state in words
- [x] #2 Opening one shows its facts, checks, text and comments
- [x] #3 TestInvariant8: when GitHub does not answer, the last list stays with its age, and Lens says so
- [x] #4 A source is late when its last try failed or did not answer in time. The age shown is that of the last answer
- [x] #5 TestInvariant5: titles, texts and comments are shown without control codes
- [x] #6 Home counts how many are ready to merge, as the prototype does
- [x] #7 Its screens match the saved ones at 50 and 104 columns. The plan lists each difference with its reason
- [x] #8 A cancelled check does not count as green. The plan lists this as a difference, with its reason
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. core: a repository that somebody works in, with its pull requests as a Source of its own, and the order of FR-023
2. git: which repository each folder belongs to. github: the open pull requests of one, each with its state in words
3. app: ask when Home is open, every 60 seconds, one repository beside the other, so a slow one holds up nobody
4. screen: the count in the summary, the tiles, and which repository did not answer, with the age of its list
5. Compare with the saved screens, list the differences in the plan
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Evidence, by criterion:
1. TestPullRequestsComeInTheOrderOfWhatCanBeDone, TestWhereAPullRequestStands
2. TestAnIssueAndAPullRequestOpen, TestPullRequestsLookLikeThePrototype
3. TestInvariant8TheLastListStaysWithItsAge, TestInvariant8AListThatCouldNotBeRead
4. The same two, and TestInvariant8HomeSaysWhatGitHubDidNotSay
5. TestInvariant5TitlesInTheListAreOnlyText, TestInvariant5APullRequestActsOnNothing, TestInvariant5WhatGitHubSaysIsOnlyText
6. TestHomeLooksLikeThePrototype
7. TestHomeLooksLikeThePrototype, TestPullRequestsLookLikeThePrototype. The differences are in the plan
8. TestTheChecksInWords, TestWhereAPullRequestStands

The three buttons of the page, Merge, What's left and Go to pane, come with LENS-27.
<!-- SECTION:NOTES:END -->
