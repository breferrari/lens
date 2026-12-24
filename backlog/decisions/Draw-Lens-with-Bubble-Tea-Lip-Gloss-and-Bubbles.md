---
id: decision-3
title: Draw Lens with Bubble Tea, Lip Gloss and Bubbles
date: '2026-12-24T16:08:02Z'
status: accepted
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
The first version drew every cell itself and used no module outside Go's own library. A prototype of a new look, made with these libraries, showed what they add: borders, dialogs, text input, scrolling and motion.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
The maintainer chose the libraries for the look and the motion of Lens, and accepts the dependencies and the larger program. Lens may use Bubble Tea v2, Lip Gloss v2, Bubbles v2 and harmonica, with what they need themselves. Any other module needs a new decision. This replaces the part of decision-1 about dependencies and hand-drawing; Go stays.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
Invariant 9 names the allowed modules, and a test holds the list of all of them, so none comes in unnoticed. go.sum pins their content. Vulnerabilities are looked for every week, as before. The program grows by some megabytes, but stays one file. The comparison with the first prototype's saved screens ends for each screen that gets the new look.
<!-- SECTION:CONSEQUENCES:END -->

