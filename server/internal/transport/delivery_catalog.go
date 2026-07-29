package transport

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

var (
	ErrDeliveryPreparation       = errors.New("delivery preparation invariant failed")
	ErrConflictingEntityRevision = errors.New("equal entity revision has different projection")
)

func prepareDelivery(
	message any,
	intent deliveryIntent,
	config DeliveryConfig,
) (preparedDelivery, error) {
	if intent != deliveryIntentDefault &&
		intent != deliveryIntentMonsterLifecycle &&
		intent != deliveryIntentVisibilityEntry &&
		intent != deliveryIntentVisibilityExit {
		return preparedDelivery{}, preparationError("unknown delivery intent")
	}

	switch typed := message.(type) {
	case protocol.WorldSnapshotMessage:
		if typed.Type != "world_snapshot" {
			return preparedDelivery{}, typePreparationError(typed.Type, "world_snapshot")
		}
		if strings.TrimSpace(typed.Payload.ZoneID) == "" {
			return preparedDelivery{}, preparationError("world snapshot has empty zone")
		}
		return prepareFullFrame(typed, deliveryOrdered, "", "", "", 0, false, true, 0)

	case protocol.SelfPlayerStateMessage:
		if typed.Type != "self_player_state" {
			return preparedDelivery{}, typePreparationError(typed.Type, "self_player_state")
		}
		if err := validateEntityProjection(
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryLatestState,
			deliverySelfPlayer,
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			false,
			false,
			0,
		)

	case protocol.PublicPlayerStateMessage:
		if typed.Type != "player_state" {
			return preparedDelivery{}, typePreparationError(typed.Type, "player_state")
		}
		if err := validateEntityProjection(
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryLatestState,
			deliveryPublicPlayer,
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			false,
			false,
			0,
		)

	case protocol.PlayerStateMessage:
		if typed.Type != "player_joined" {
			return preparedDelivery{}, typePreparationError(typed.Type, "player_joined")
		}
		if err := validateEntityProjection(
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryOrdered,
			deliveryPublicPlayer,
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			true,
			false,
			0,
		)

	case protocol.EntityVisibilityExitMessage:
		if intent != deliveryIntentVisibilityExit {
			return preparedDelivery{}, preparationError(
				"visibility exit requires visibility-exit intent",
			)
		}
		if typed.Type != "entity_visibility_exit" ||
			!typed.Payload.EntityKind.Valid() ||
			strings.TrimSpace(typed.Payload.EntityID) == "" ||
			strings.TrimSpace(typed.Payload.ZoneID) == "" {
			return preparedDelivery{}, preparationError(
				"invalid entity visibility exit",
			)
		}
		entityKind := deliveryEntityKind(typed.Payload.EntityKind)
		if entityKind == "player" {
			entityKind = deliveryPublicPlayer
		}
		return prepareFullFrame(
			typed,
			deliveryOrdered,
			entityKind,
			typed.Payload.EntityID,
			typed.Payload.ZoneID,
			0,
			false,
			false,
			0,
		)

	case protocol.PlayerLeftMessage:
		if typed.Type != "player_left" {
			return preparedDelivery{}, typePreparationError(typed.Type, "player_left")
		}
		if err := validateEntityProjection(
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryOrdered,
			deliveryPublicPlayer,
			typed.Payload.PlayerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			true,
			false,
			0,
		)

	case protocol.MonsterStateMessage:
		return prepareMonsterDelivery(typed, intent, config)

	case protocol.MonsterRemovedMessage:
		if typed.Type != "monster_removed" {
			return preparedDelivery{}, typePreparationError(typed.Type, "monster_removed")
		}
		if err := validateEntityProjection(
			typed.Payload.MonsterID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryOrdered,
			deliveryMonster,
			typed.Payload.MonsterID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			true,
			false,
			0,
		)

	case protocol.LootContainerSpawnedMessage:
		if typed.Type != "loot_container_spawned" {
			return preparedDelivery{}, typePreparationError(typed.Type, "loot_container_spawned")
		}
		if err := validateEntityProjection(
			typed.Payload.ContainerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryOrdered,
			deliveryLoot,
			typed.Payload.ContainerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			true,
			false,
			0,
		)

	case protocol.LootContainerUpdatedMessage:
		if typed.Type != "loot_container_updated" {
			return preparedDelivery{}, typePreparationError(typed.Type, "loot_container_updated")
		}
		if err := validateEntityProjection(
			typed.Payload.ContainerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryLatestState,
			deliveryLoot,
			typed.Payload.ContainerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			false,
			false,
			0,
		)

	case protocol.LootContainerRemovedMessage:
		if typed.Type != "loot_container_removed" {
			return preparedDelivery{}, typePreparationError(typed.Type, "loot_container_removed")
		}
		if err := validateEntityProjection(
			typed.Payload.ContainerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		return prepareFullFrame(
			typed,
			deliveryOrdered,
			deliveryLoot,
			typed.Payload.ContainerID,
			typed.Payload.ZoneID,
			typed.Payload.Revision,
			true,
			false,
			0,
		)

	case protocol.CharacterRefreshRequiredMessage:
		if typed.Type != "character_refresh_required" {
			return preparedDelivery{}, typePreparationError(
				typed.Type,
				"character_refresh_required",
			)
		}
		return prepareFullFrame(
			typed,
			deliveryLatestState,
			deliveryCharacterSummary,
			"",
			"",
			0,
			false,
			false,
			0,
		)

	case protocol.AttackResultMessage:
		return prepareEphemeral(typed, typed.Type, "attack_result", config)
	case protocol.MonsterAttackResultMessage:
		return prepareEphemeral(typed, typed.Type, "monster_attack_result", config)
	case protocol.SpellResultMessage:
		return prepareEphemeral(typed, typed.Type, "spell_result", config)
	case protocol.HealingAppliedMessage:
		return prepareEphemeral(typed, typed.Type, "healing_applied", config)
	case protocol.CharacterLevelUpMessage:
		return prepareEphemeral(typed, typed.Type, "character_level_up", config)
	case protocol.SkillLevelUpMessage:
		return prepareEphemeral(typed, typed.Type, "skill_level_up", config)
	default:
		if intent != deliveryIntentDefault {
			return preparedDelivery{}, preparationError(
				"specialized intent used with an unsupported message",
			)
		}
		return prepareFullFrame(message, deliveryOrdered, "", "", "", 0, false, false, 0)
	}
}

func prepareEphemeral(
	message any,
	actualType string,
	expectedType string,
	config DeliveryConfig,
) (preparedDelivery, error) {
	if actualType != expectedType {
		return preparedDelivery{}, typePreparationError(actualType, expectedType)
	}
	return prepareFullFrame(
		message,
		deliveryEphemeral,
		"",
		"",
		"",
		0,
		false,
		false,
		config.Semantic.EphemeralTTL,
	)
}

func prepareFullFrame(
	message any,
	class deliveryClass,
	entityKind deliveryEntityKind,
	entityID string,
	zoneID string,
	revision world.EntityRevision,
	lifecycle bool,
	snapshot bool,
	ttl time.Duration,
) (preparedDelivery, error) {
	payload, err := json.Marshal(message)
	if err != nil {
		return preparedDelivery{}, fmt.Errorf("encode outbound message: %w", err)
	}
	if len(payload) == 0 {
		return preparedDelivery{}, preparationError("encoded message is empty")
	}
	return preparedDelivery{
		Class: class,
		Projections: []preparedProjection{{
			Kind:         projectionFullFrame,
			Payload:      payload,
			EntityKind:   entityKind,
			EntityID:     entityID,
			ZoneID:       zoneID,
			Revision:     revision,
			LogicalBytes: len(payload),
		}},
		TTL:       ttl,
		Lifecycle: lifecycle,
		Snapshot:  snapshot,
	}, nil
}

func prepareMonsterDelivery(
	message protocol.MonsterStateMessage,
	intent deliveryIntent,
	config DeliveryConfig,
) (preparedDelivery, error) {
	if message.Type != "monster_state" {
		return preparedDelivery{}, typePreparationError(message.Type, "monster_state")
	}
	if len(message.Payload.Monsters) == 0 {
		return preparedDelivery{}, preparationError("monster state batch is empty")
	}

	seen := make(map[string]struct{}, len(message.Payload.Monsters))
	zoneID := message.Payload.Monsters[0].ZoneID
	for _, monster := range message.Payload.Monsters {
		if err := validateEntityProjection(
			monster.MonsterID,
			monster.ZoneID,
			monster.Revision,
		); err != nil {
			return preparedDelivery{}, err
		}
		if monster.ZoneID != zoneID {
			return preparedDelivery{}, preparationError(
				"monster state batch spans more than one zone",
			)
		}
		key := monster.ZoneID + "\x00" + monster.MonsterID
		if _, duplicated := seen[key]; duplicated {
			return preparedDelivery{}, preparationError(
				"monster state batch contains a duplicate entity",
			)
		}
		seen[key] = struct{}{}
	}

	if intent == deliveryIntentMonsterLifecycle ||
		intent == deliveryIntentVisibilityEntry {
		if len(message.Payload.Monsters) != 1 {
			return preparedDelivery{}, preparationError(
				"monster lifecycle delivery must contain one monster",
			)
		}
		monster := message.Payload.Monsters[0]
		return prepareFullFrame(
			message,
			deliveryOrdered,
			deliveryMonster,
			monster.MonsterID,
			monster.ZoneID,
			monster.Revision,
			true,
			false,
			0,
		)
	}

	projections := make([]preparedProjection, 0, len(message.Payload.Monsters))
	for _, monster := range message.Payload.Monsters {
		fragment, err := json.Marshal(monster)
		if err != nil {
			return preparedDelivery{}, fmt.Errorf(
				"encode monster projection %q: %w",
				monster.MonsterID,
				err,
			)
		}
		singleFrame, err := assembleMonsterState(
			[][]byte{fragment},
			config.Semantic.StateBatchMaxEntries,
			config.Outbox.MaxFrameBytes,
		)
		if err != nil {
			return preparedDelivery{}, fmt.Errorf(
				"measure monster projection %q: %w",
				monster.MonsterID,
				err,
			)
		}
		projections = append(projections, preparedProjection{
			Kind:         projectionMonsterFragment,
			Payload:      fragment,
			WireType:     "monster_state",
			EntityKind:   deliveryMonster,
			EntityID:     monster.MonsterID,
			ZoneID:       monster.ZoneID,
			Revision:     monster.Revision,
			LogicalBytes: len(singleFrame),
		})
	}

	return preparedDelivery{
		Class:       deliveryLatestState,
		Projections: projections,
	}, nil
}

func validateEntityProjection(
	entityID string,
	zoneID string,
	revision world.EntityRevision,
) error {
	if strings.TrimSpace(entityID) == "" {
		return preparationError("optimized delivery has an empty entity identifier")
	}
	if strings.TrimSpace(zoneID) == "" {
		return preparationError("optimized delivery has an empty zone identifier")
	}
	if revision == 0 {
		return preparationError("optimized delivery has an invalid revision")
	}
	return nil
}

func typePreparationError(actual string, expected string) error {
	return preparationError(fmt.Sprintf(
		"wire discriminator %q does not match %q",
		actual,
		expected,
	))
}

func preparationError(description string) error {
	return fmt.Errorf("%w: %s", ErrDeliveryPreparation, description)
}

func normalizedProjectionEqual(left []byte, right []byte) bool {
	return bytes.Equal(left, right)
}
