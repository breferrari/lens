---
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
The Spec Kit steps that need tasks.md are removed, and split-plan replaces them. That is the tasks, implement, analyze and converge skills, and .specify/workflows, which ran them. The tasks template and setup-tasks.sh are still there and unused. Updating Spec Kit may bring the removed ones back: remove them again.
<!-- SECTION:CONSEQUENCES:END -->

