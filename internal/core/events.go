package core

// Event is something a terminal tells by itself, without being asked.
type Event struct{ Kind EventKind }

// EventKind says what happened.
type EventKind string

// StatusChanged means that some program is in another state, or asks something new. It does not say which:
// Lens looks at all of them.
const StatusChanged EventKind = "status changed"
