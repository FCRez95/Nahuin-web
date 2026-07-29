package protocol

import (
	"fmt"
	"strings"
)

type VisibilityEntityKind string

const (
	VisibilityEntityPlayer  VisibilityEntityKind = "player"
	VisibilityEntityMonster VisibilityEntityKind = "monster"
	VisibilityEntityLoot    VisibilityEntityKind = "loot"
)

func (kind VisibilityEntityKind) Valid() bool {
	switch kind {
	case VisibilityEntityPlayer, VisibilityEntityMonster, VisibilityEntityLoot:
		return true
	default:
		return false
	}
}

type EntityVisibilityExitPayload struct {
	EntityKind VisibilityEntityKind `json:"entityKind"`
	EntityID   string               `json:"entityId"`
	ZoneID     string               `json:"zoneId"`
}

type EntityVisibilityExitMessage struct {
	Type    string                      `json:"type"`
	Payload EntityVisibilityExitPayload `json:"payload"`
}

func BuildEntityVisibilityExitMessage(
	kind VisibilityEntityKind,
	entityID string,
	zoneID string,
) (EntityVisibilityExitMessage, error) {
	if !kind.Valid() {
		return EntityVisibilityExitMessage{}, fmt.Errorf(
			"entity visibility exit requires a valid entity kind",
		)
	}
	if strings.TrimSpace(entityID) == "" ||
		strings.TrimSpace(entityID) != entityID ||
		strings.TrimSpace(zoneID) == "" ||
		strings.TrimSpace(zoneID) != zoneID {
		return EntityVisibilityExitMessage{}, fmt.Errorf(
			"entity visibility exit requires entity and zone identifiers",
		)
	}
	return EntityVisibilityExitMessage{
		Type: "entity_visibility_exit",
		Payload: EntityVisibilityExitPayload{
			EntityKind: kind,
			EntityID:   entityID,
			ZoneID:     zoneID,
		},
	}, nil
}
