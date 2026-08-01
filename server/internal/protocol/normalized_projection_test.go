package protocol

import (
	"encoding/json"
	"reflect"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

func TestNormalizedPlayerProjectionOwnership(t *testing.T) {
	player := world.RuntimePlayer{
		PlayerID:       "player",
		Name:           "Player",
		ZoneID:         "zone",
		Position:       world.Position{X: 1.234, Y: 2.345},
		CharacterLevel: character.NewProgress(7, 100),
		Stats:          character.NewBasePlayerStats(),
		CurrentHP:      42,
		CurrentMana:    17,
		Equipment:      content.PlayerEquipment{Feet: "boots"},
		Inventory: []character.InventoryItem{{
			InstanceID: "private-item",
			ItemID:     "boots",
			Quantity:   1,
		}},
		ActiveEffects: []world.PlayerStatusEffect{
			{
				EffectType:           world.PlayerStatusEffectBuff,
				ElementMarkID:        "air",
				ExpiresAtUnix:        2_000,
				AttackSpeedPercent:   9,
				MovementSpeedPercent: 12,
				DefensePercent:       8,
			},
			{
				EffectType:           world.PlayerStatusEffectBuff,
				ExpiresAtUnix:        900,
				MovementSpeedPercent: 99,
			},
		},
		ReplicationVersion: world.EntityVersion{Revision: 11, ChangedAtUnix: 1_000},
	}
	facts := world.PlayerRealtimeFacts{
		Player:             player,
		ProjectedAtUnix:    1_000,
		MaxHP:              150,
		MaxMana:            130,
		MovementSpeedBasis: 1.75,
	}

	self := SelfPlayerToState(facts)
	if len(self.ActiveEffects) != 1 ||
		self.ActiveEffects[0].MovementSpeedPercent != 12 ||
		self.ActiveEffects[0].ElementMarkID != "air" {
		t.Fatalf("self effects = %+v", self.ActiveEffects)
	}
	assertJSONFields(t, self, []string{
		"revision", "playerId", "name", "zoneId", "level", "currentHp", "maxHp",
		"currentMana", "maxMana", "movementSpeedBasis", "activeEffects",
	}, []string{
		"position", "equipment", "inventory", "stats", "skills", "quests",
		"requestId", "nextSpellCastUnix",
	})

	public := PlayerToPublicState(player)
	if public.Position != (world.Position{X: 1.23, Y: 2.35}) || !public.Alive {
		t.Fatalf("public projection = %+v", public)
	}
	assertJSONFields(t, public, []string{
		"revision", "playerId", "name", "zoneId", "position", "level", "alive",
	}, []string{
		"currentHp", "maxHp", "currentMana", "maxMana", "activeEffects",
		"equipment", "inventory", "stats", "skills", "quests",
		"movementSpeedBasis", "requestId", "nextSpellCastUnix",
	})
}

func TestAuthoritativeMonsterAndLootProjectionOwnership(t *testing.T) {
	monster := world.RuntimeMonster{
		MonsterID:   "monster",
		MonsterType: "slime",
		ZoneID:      "zone",
		Position:    world.Position{X: 3.456, Y: 4.444},
		CurrentHP:   12,
		Stats:       content.MonsterStats{MaxHP: 30},
		State:       world.MonsterStateIdle,
		ActiveEffects: []world.MonsterStatusEffect{{
			EffectType:      world.MonsterStatusEffectBurn,
			ElementMarkID:   "fire",
			ExpiresAtUnix:   2_000,
			DamagePerSecond: 5,
			SlowPercent:     6,
			SourcePlayerID:  "private-source",
		}},
		ReplicationVersion: world.EntityVersion{Revision: 12, ChangedAtUnix: 1_000},
	}
	state := MonsterToAuthoritativeState(monster)
	if state.Position != (world.Position{X: 3.46, Y: 4.44}) ||
		len(state.ActiveEffects) != 1 ||
		state.ActiveEffects[0].ElementMarkID != "fire" {
		t.Fatalf("monster state = %+v", state)
	}
	assertJSONFields(t, state, []string{
		"revision", "monsterId", "monsterType", "zoneId", "position", "currentHp",
		"maxHp", "state", "activeEffects",
	}, []string{"damagePerSecond", "slowPercent", "sourcePlayerId", "requestId"})

	container := world.LootContainer{
		ContainerID:     "loot",
		ZoneID:          "zone",
		SourceMonsterID: "private-source",
		Position:        world.Position{X: 5, Y: 6},
		Items: []world.LootItemInstance{{
			InstanceID: "item",
			ItemID:     "herb",
			Quantity:   2,
			Definition: content.ItemDefinition{
				ItemID:      "herb",
				Name:        "Herb",
				Description: "A herb.",
				ItemKind:    content.ItemKindIngredient,
			},
		}},
		ReplicationVersion: world.EntityVersion{Revision: 13, ChangedAtUnix: 1_000},
	}
	loot := LootToSnapshot(container)
	if len(loot.Items) != 1 || loot.Items[0].Definition.Name != "Herb" {
		t.Fatalf("loot projection = %+v", loot)
	}
	assertJSONFields(t, loot, []string{
		"revision", "containerId", "zoneId", "position", "items",
	}, []string{"sourceMonsterId", "requestId"})
}

func TestRevisionedRemovalPayloadsProjectExactTombstones(t *testing.T) {
	tombstone := world.EntityTombstone{
		EntityID: "entity",
		ZoneID:   "zone",
		Revision: 42,
	}
	player := BuildPlayerLeftMessage(tombstone)
	monster := BuildMonsterRemovedMessage(tombstone)
	loot := BuildLootContainerRemovedMessage(tombstone)

	if player.Payload.PlayerID != tombstone.EntityID ||
		player.Payload.ZoneID != tombstone.ZoneID ||
		player.Payload.Revision != tombstone.Revision ||
		monster.Payload.MonsterID != tombstone.EntityID ||
		monster.Payload.Revision != tombstone.Revision ||
		loot.Payload.ContainerID != tombstone.EntityID ||
		loot.Payload.Revision != tombstone.Revision {
		t.Fatalf("removal projection changed tombstone: player=%+v monster=%+v loot=%+v",
			player,
			monster,
			loot,
		)
	}
}

func TestPresentationContractsContainNoAuthorityOrPrivateCorrelation(t *testing.T) {
	payloads := []any{
		AttackResultPayload{
			AttackerID: "player", TargetID: "monster", Outcome: CombatResultHit, Damage: 4,
			AttackHand: content.EquipmentSlotMainHand,
		},
		MonsterAttackResultPayload{
			MonsterID: "monster", PlayerID: "player", Outcome: CombatResultBlocked,
		},
		SpellResultPayload{
			EventKind: "damage", SourceID: "player", SourceKind: "player",
			TargetID: "monster", TargetKind: "monster", Amount: 4,
		},
		HealingAppliedPayload{
			SourceKind: "item", PlayerID: "player", Amount: 4,
		},
	}
	for _, payload := range payloads {
		assertJSONFields(t, payload, nil, []string{
			"currentHp", "maxHp", "currentMana", "maxMana", "activeEffects",
			"requestId", "nextSpellCastUnix", "preparedSpell", "equipment",
			"inventory", "skills", "stats",
		})
	}
}

func TestSpellPrivateResultsDoNotCarryRealtimeVitalsOrBacklashPresentation(t *testing.T) {
	created := BuildSpellCreatedMessage(
		"player",
		magic.PreparedSpell{
			SpellID:     "spell",
			DisplayName: "Spell",
		},
		123,
	)
	failed := BuildSpellCreationFailedMessage(
		"player",
		"invalid path",
		456,
	)
	for _, message := range []any{created, failed} {
		assertJSONFields(t, message, nil, []string{
			"currentHp", "currentMana", "backlashDamage", "playerKilled",
			"maxHp", "maxMana", "activeEffects",
		})
	}
}

func TestPrivateActionAndProgressionResultsDoNotCarrySceneAuthority(t *testing.T) {
	npc, err := BuildNPCActionSucceededMessage("request", world.NPCActionResult{
		PlayerID:    "player",
		PlacementID: "rookguard_healer_1",
		ActionID:    content.NPCActionIDHeal,
		Healing:     &world.NPCActionHealingResult{Amount: 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	item, err := BuildItemActionSucceededMessage(ItemActionSucceededPayload{
		RequestID:      "request",
		Action:         world.ItemActionUse,
		ItemID:         "weak_health_potion",
		HealthRestored: 10,
		Summary: CharacterSummaryResponse{
			PlayerID:  "player",
			Inventory: []InventoryItemSummary{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	quest := BuildQuestCompletedMessage(
		"request",
		QuestSummary{QuestID: "quest"},
		10,
		nil,
		true,
		nil,
	)
	level := CharacterLevelUpMessage{
		Type:    "character_level_up",
		Payload: CharacterLevelUpPayload{Level: 2},
	}

	assertJSONFields(t, npc.Payload, nil, []string{"currentHp", "maxHp", "currentMana", "maxMana"})
	assertJSONFields(t, item.Payload, nil, []string{"player", "position", "activeEffects"})
	assertJSONFields(t, quest.Payload, nil, []string{"progression", "currentHp", "maxHp", "maxMana"})
	assertJSONFields(t, level.Payload, nil, []string{"position", "stats", "currentHp", "currentMana"})
}

func assertJSONFields(
	t *testing.T,
	value any,
	required []string,
	forbidden []string,
) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &object); err != nil {
		t.Fatal(err)
	}
	for _, field := range required {
		if _, ok := object[field]; !ok {
			t.Fatalf("%T missing JSON field %q in %s", value, field, encoded)
		}
	}
	for _, field := range forbidden {
		if _, ok := object[field]; ok {
			t.Fatalf("%T exposed forbidden JSON field %q in %s", value, field, encoded)
		}
	}
	if required != nil && len(object) != len(required) {
		t.Fatalf(
			"%T fields = %v, want exactly %v",
			value,
			reflect.ValueOf(object).MapKeys(),
			required,
		)
	}
}
