---
id: decision-4
title: Sign releases on GitHub with one of two keys
date: '2026-12-24T19:51:46Z'
status: accepted
---
## Context

<!-- SECTION:CONTEXT:BEGIN -->
Lens types into live sessions, so an update must be shown to come from the maintainer before it runs. Somebody or something has to hold the key that signs it.
<!-- SECTION:CONTEXT:END -->

## Decision

<!-- SECTION:DECISION:BEGIN -->
GitHub builds and signs each release. Two keys, each in an environment of its own that only a run for a release tag can use. Lens has both public keys built in. Ed25519 from Go's own library.
<!-- SECTION:DECISION:END -->

## Consequences

<!-- SECTION:CONSEQUENCES:BEGIN -->
Releases need no computer and no keychain of the maintainer. If the first key is lost, the second one signs the release that brings a new one. Whoever controls the maintainer's GitHub account, or GitHub itself, can publish a Lens that others trust. The private halves cannot be read back, only replaced.
<!-- SECTION:CONSEQUENCES:END -->

## Alternatives

<!-- SECTION:ALTERNATIVES:BEGIN -->
A key on the maintainer's computer: safer against a stolen GitHub account, but releases depend on one machine and on a backup that somebody has to keep. Only GitHub's own attestations: checking them needs a program or a library that Lens does not have. An Apple certificate: costs money each year; it can be added later.
<!-- SECTION:ALTERNATIVES:END -->

