---
superseded_by: decision-3
updated_date: '2026-12-25T08:34:30Z'
id: decision-1
title: Write Lens in Go with no dependencies
date: '2026-12-23T14:49:37Z'
status: superseded
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
The prototype is one Node file. A Go version of its Home screen matched it in every cell and colour at four sizes.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
Go, using only its own library. The interface stays hand-drawn.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
People install one small file. Memory use is lower; CPU use was about the same. Terminal input has to be written for each system, and there is a short build step.
<!-- SECTION:CONSEQUENCES:END -->

## Alternatives

<!-- SECTION:ALTERNATIVES:BEGIN -->
Node: no build step, but people need Node installed. Rust: smaller still, with slower rebuilds as the project grows. Bubble Tea: a dependency, and the drawing already exists.
<!-- SECTION:ALTERNATIVES:END -->

