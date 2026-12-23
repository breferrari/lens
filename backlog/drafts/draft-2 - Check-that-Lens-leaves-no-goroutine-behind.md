---
id: DRAFT-2
title: Check that Lens leaves no goroutine behind
status: Draft
assignee: []
created_date: '2026-12-23T16:13:51Z'
labels: []
dependencies: []
priority: medium
type: task
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Waiting for: the event loop, the first code that runs all day. Go 1.27 can report goroutines that can never end (the goroutineleak profile in runtime/pprof).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A test runs the loop, opens and closes every kind of screen, stops it, and fails if a goroutine is left
- [ ] #2 The test was seen to fail with a leak planted on purpose
<!-- AC:END -->
