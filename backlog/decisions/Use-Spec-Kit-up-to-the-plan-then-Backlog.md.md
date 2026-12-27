---
superseded_by: decision-5
updated_date: '2026-12-27T11:47:13Z'
id: decision-2
title: Use Spec Kit up to the plan, then Backlog.md
date: '2026-12-23T14:49:38Z'
status: superseded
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
The Spec Kit steps that need tasks.md are removed. split-plan replaces tasks, next-task replaces implement, check-spec replaces analyze and find-gaps replaces converge. .specify/workflows, which ran the old ones, is gone too. The tasks template and setup-tasks.sh are still there and unused. Updating Spec Kit may bring the removed ones back: remove them again. Our skills have their own names, so an update cannot overwrite them.
<!-- SECTION:CONSEQUENCES:END -->

