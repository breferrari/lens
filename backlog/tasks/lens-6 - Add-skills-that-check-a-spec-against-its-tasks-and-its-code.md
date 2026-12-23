---
id: LENS-6
title: Add skills that check a spec against its tasks and its code
status: Done
assignee:
  - '@breferrari'
created_date: '2026-12-23T15:57:41Z'
updated_date: '2026-12-23T17:19:00Z'
field_updated_at:
  status: '2026-12-23T17:19:00.063Z'
  assignee: '2026-12-23T17:07:15.718Z'
  content: '2026-12-23T17:19:00.063Z'
labels: []
dependencies:
  - LENS-4
type: task
ordinal: 6000
workflow_history:
  - at: '2026-12-23T15:57:43Z'
    status: To Do
  - at: '2026-12-23T17:07:15Z'
    from: To Do
    status: In Progress
  - at: '2026-12-23T17:19:00Z'
    from: In Progress
    status: Done
    checked: {ac: [1, 2, 3, 4]}
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Backlog.md versions of Spec Kit's analyze and converge, which were left out because they need tasks.md. Neither is useful before the first spec exists. Write both short, in the style of split-plan and next-task, under new names so that a Spec Kit update cannot overwrite them.

check-spec runs after split-plan, before the first task is taken. It compares the spec, the plan, the constitution and the feature's tasks, which it finds through their --ref to the spec.

find-gaps runs when a feature's tasks are all done. It compares the code with the spec, the plan and the constitution, because a task can be marked done while part of the spec was never built.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check-spec finds requirements with no task, tasks with no requirement, contradictions, vague wording, and work that touches an invariant without naming it. It reports only and changes nothing
- [x] #2 find-gaps lists what is missing, partial or contradictory, with the file or test as evidence. After the maintainer's yes it creates the missing tasks with criteria and a --ref, and never a second copy. It never edits the spec, the plan, the code or existing tasks. With nothing missing it says so and creates nothing
- [x] #3 Each one was tried on a small made-up feature: it finds a planted gap, and reports nothing on a clean one
- [x] #4 Both are in How work moves in AGENTS.md, and the Spec Kit decision names them as the replacements
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Two skills beside split-plan, each one SKILL.md. check-spec reads the spec, plan, constitution and tasks, builds one coverage table and reports findings with a fixed set of kinds and required evidence. find-gaps does the same against code and tests, then creates tasks after a yes. Try both by hand on a made-up feature in a temporary folder, clean and with planted gaps. Then run check-spec on specs/001-first-version and only report. Last, How work moves and the Spec Kit decision.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Evidence, by criterion:

1. check-spec, tried by agents that were not told what was planted: it found all four planted gaps (a requirement without a task, a task without a requirement, spec and plan in contradiction, an invariant not named) and changed nothing. Vague wording was not planted; an early run reported two unclear sentences that were really in the example.
2. find-gaps found code missing for a task marked done, a wrong order, and an invariant without its test. The yes was given for the rehearsal. It created one task for each of the two gaps without one, with criteria and a --ref, and named the open task that already covered the third.
3. On the clean feature check-spec said "Nothing found", and find-gaps said nothing is missing and created nothing. Early runs did report things there. Most were real faults in the example, which were fixed. The rest was noise, and the wording was changed to stop it. The last edits to the text, one line in each skill, were not tried again.
4. AGENTS.md and decision-2 name both.

check-spec also ran on specs/001-first-version and gave 15 findings, which are reported to the maintainer and changed nothing.

split-plan looks for existing tasks with --search, which does not look at references: it finds none of the 26 tasks of the first version. Both skills list the tasks by reference instead. split-plan itself is not changed here.
<!-- SECTION:FINAL_SUMMARY:END -->
