---
id: LENS-71
title: Say how the numbers stand that other panes name
status: Done
assignee: []
created_date: '2026-12-25T17:13:05Z'
updated_date: '2026-12-25T17:22:18Z'
field_updated_at:
  status: '2026-12-25T17:22:18.586Z'
  content: '2026-12-25T17:22:18.586Z'
labels: []
dependencies:
  - LENS-67
references:
  - specs/001-first-version/spec.md
ordinal: 65000
workflow_history:
  - at: '2026-12-25T17:13:08Z'
    status: In Progress
  - at: '2026-12-25T17:22:18Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4, 5]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Home knows only the open pull requests, so a merged one or an issue that another pane names is a chip without a word about it. The maintainer said yes to Lens asking GitHub by itself about these numbers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A pull request or an issue that another pane names has a line with its title and merged, closed or open, as GitHub says
- [x] #2 A number that GitHub says does not exist is not there at all, and one that it did not answer for stays a chip under earlier
- [x] #3 There is one question for all numbers of a repository, only while Home is open. It has only the repository and the numbers. A repository of which nothing is named is not asked, and what is merged is not asked again
- [x] #4 What was opened earlier says it too where Lens has the number
- [x] #5 A failure is said as other failures of GitHub are, and what was known stays
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Lens asks GitHub about the numbers that other panes name, one question for each repository, and shows how each stands.

1. TestANumberSaysHowItStands at 46, 137 and 288 columns, TestNumbersOfOtherPanesAreAskedAbout.
2. TestWhatGitHubSaysAboutANumber, TestInvariant8AnAnswerWithHolesKeepsTheRest.
3. TestOneQuestionForAllNumbersOfARepository, TestEveryRepositoryIsAskedOnceForAllItsNumbers, TestNumbersOfOtherPanesAreAskedAbout, TestNothingNamedIsNothingAsked.
4. TestAPageOpenedEarlierSaysHowItsNumberStands, TestWhatWasOpenedEarlierIsInLines.
5. TestInvariant8WhatWasKnownAboutANumberStays, TestInvariant8NumbersThatWereNotAnswered.
<!-- SECTION:FINAL_SUMMARY:END -->
