---
updated_date: '2026-12-27T11:43:11Z'
id: decision-2
title: Use Spec Kit up to the plan, then Backlog.md
date: '2026-12-23T14:49:38Z'
status: accepted
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
Keeping task state in two places makes them disagree.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
Spec Kit shapes a feature: spec, then plan. Backlog.md holds tasks, order, state and questions. There is no tasks.md and no roadmap file.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
The Spec Kit steps for tasks, implement, analyze and converge are in use, changed where they read or write tasks: those are in backlog/, through tools/backlog. .specify/workflows is as Spec Kit has it. .specify/templates/overrides/tasks-template.md is the form of the draft that the maintainer approves, and is never written to a tasks.md. next-task is ours: it takes one task to one pull request, and Spec Kit has no step for that. Installing or updating Spec Kit may put the stock steps back: compare them with ours, take what is new, and keep the backlog in them. Until LENS-104 these four steps were removed, and three short skills of our own, split-plan, check-spec and find-gaps, stood in their place.
<!-- SECTION:CONSEQUENCES:END -->

