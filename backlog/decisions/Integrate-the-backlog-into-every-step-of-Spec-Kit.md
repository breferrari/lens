---
id: decision-5
title: Integrate the backlog into every step of Spec Kit
date: '2026-12-27T11:47:13Z'
status: accepted
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
Decision-2 left four steps of Spec Kit out, because they keep tasks in tasks.md, and put three short skills in their place. These did a part of what the steps do. The maintainer said: "The idea is to integrate backlog in spec-kit, not drop spec-kit parts entirely." This comes from LENS-104.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
All steps of Spec Kit are in use. They are changed only where they read or write what belongs in the backlog: tasks, questions that hold up work, findings the maintainer accepts, decisions and milestones live in backlog/, through tools/backlog. There is still no tasks.md and no roadmap file.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
speckit-tasks, speckit-implement, speckit-analyze and speckit-converge replace split-plan, check-spec and find-gaps, which are removed. next-task stays, because Spec Kit has no step that takes one task to one pull request. .specify/workflows is back as Spec Kit has it. The form of the draft that the maintainer approves is in .specify/templates/overrides/tasks-template.md. Installing or updating Spec Kit may put the stock steps back: compare them with ours, take what is new, and keep the backlog in them.
<!-- SECTION:CONSEQUENCES:END -->

## Alternatives

<!-- SECTION:ALTERNATIVES:BEGIN -->
Leave the four steps out, as decision-2 did: one place for tasks, but the checklist gate, the phases and most checks of the analysis are lost. Keep a tasks.md with the ids beside the backlog: a second place that can disagree with the first.
<!-- SECTION:ALTERNATIVES:END -->

