package transport

import (
	"errors"
	"time"

	"nahuin/server/internal/world"
)

var ErrDeliveryAdmissionSequenceExhausted = errors.New(
	"delivery admission sequence exhausted",
)

type deliveryClass uint8

const (
	deliveryOrdered deliveryClass = iota
	deliveryLatestState
	deliveryEphemeral
)

type deliveryEntityKind string

const (
	deliverySelfPlayer       deliveryEntityKind = "self-player"
	deliveryPublicPlayer     deliveryEntityKind = "public-player"
	deliveryMonster          deliveryEntityKind = "monster"
	deliveryLoot             deliveryEntityKind = "loot"
	deliveryCharacterSummary deliveryEntityKind = "character-summary"
)

type deliveryScope struct {
	RouteGeneration uint64
	ZoneID          string
	Private         bool
}

type deliveryKey struct {
	Scope deliveryScope
	Kind  deliveryEntityKind
	ID    string
}

type projectionKind uint8

const (
	projectionFullFrame projectionKind = iota
	projectionMonsterFragment
)

type preparedProjection struct {
	Kind         projectionKind
	Payload      []byte
	WireType     string
	EntityKind   deliveryEntityKind
	EntityID     string
	ZoneID       string
	Revision     world.EntityRevision
	LogicalBytes int
}

type preparedDelivery struct {
	Class       deliveryClass
	Projections []preparedProjection
	TTL         time.Duration
	Lifecycle   bool
	Snapshot    bool
}

type deliveryIntent uint8

const (
	deliveryIntentDefault deliveryIntent = iota
	deliveryIntentMonsterLifecycle
	deliveryIntentVisibilityEntry
	deliveryIntentVisibilityExit
)

type deliveryCandidate struct {
	Class             deliveryClass
	Key               *deliveryKey
	Revision          world.EntityRevision
	Projection        preparedProjection
	FirstPendingAt    time.Time
	AdmissionSequence uint64
	ExpiresAt         time.Time
	RouteBarrier      uint64
	Lifecycle         bool
	Snapshot          bool
	Reservation       *deliveryReservation
}

type admissionDisposition uint8

const (
	admissionInserted admissionDisposition = iota
	admissionReplaced
	admissionCovered
	admissionEphemeralDropped
)

type admissionResult struct {
	Disposition       admissionDisposition
	SupersededBytes   int
	ExpiredCandidates int
}
