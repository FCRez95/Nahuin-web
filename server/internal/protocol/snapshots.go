package protocol

import (
	"fmt"
	"math"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

func MonsterToSnapshot(monster world.RuntimeMonster) MonsterSnapshot {
	return MonsterSnapshot{
		MonsterID:   monster.MonsterID,
		MonsterType: monster.MonsterType,
		Position: world.Position{
			X: roundPosition(monster.Position.X),
			Y: roundPosition(monster.Position.Y),
		},
		CurrentHP:     monster.CurrentHP,
		MaxHP:         monster.Stats.MaxHP,
		State:         monster.State,
		ActiveEffects: BuildMonsterStatusEffectSummary(monster.ActiveEffects),
	}
}

func PlayerToSnapshot(items *content.ItemRegistry, player world.RuntimePlayer) PlayerSnapshot {
	finalStats := world.PlayerFinalBattleStats(&player, items, time.Now().UnixMilli())
	stats := player.Stats
	stats.MaxHP = finalStats.MaxHP
	stats.MaxMana = finalStats.MaxMana

	return PlayerSnapshot{
		PlayerID:       player.PlayerID,
		Name:           player.Name,
		ZoneID:         player.ZoneID,
		Position:       player.Position,
		Stats:          stats,
		CharacterLevel: player.CharacterLevel,
		CurrentHP:      player.CurrentHP,
		CurrentMana:    player.CurrentMana,
		Equipment:      player.Equipment,
		ActiveEffects:  BuildPlayerStatusEffectSummary(player.ActiveEffects),
	}
}

type PlayerProgressionSnapshot struct {
	CharacterLevel character.Progress `json:"characterLevel"`
	MaxHP          int                `json:"maxHp"`
	MaxMana        int                `json:"maxMana"`
}

func PlayerToProgressionSnapshot(items *content.ItemRegistry, player world.RuntimePlayer) PlayerProgressionSnapshot {
	finalStats := world.PlayerFinalBattleStats(&player, items, time.Now().UnixMilli())
	return PlayerProgressionSnapshot{
		CharacterLevel: player.CharacterLevel,
		MaxHP:          finalStats.MaxHP,
		MaxMana:        finalStats.MaxMana,
	}
}

func BuildWorldSnapshot(
	registry *content.Registry,
	zoneID string,
	monsters []world.RuntimeMonster,
	npcs []world.RuntimeNPC,
	lootContainers []world.LootContainer,
	player *world.PlayerRealtimeFacts,
	players []world.RuntimePlayer,
) (WorldSnapshotMessage, error) {
	if player == nil || player.Player.PlayerID == "" {
		return WorldSnapshotMessage{}, fmt.Errorf("world snapshot requires its owner")
	}
	if player.Player.ZoneID != zoneID {
		return WorldSnapshotMessage{}, fmt.Errorf(
			"snapshot owner %q belongs to zone %q, not snapshot zone %q",
			player.Player.PlayerID,
			player.Player.ZoneID,
			zoneID,
		)
	}

	snapshots := make([]AuthoritativeMonsterState, 0, len(monsters))

	for _, monster := range monsters {
		if monster.ZoneID != zoneID {
			return WorldSnapshotMessage{}, fmt.Errorf(
				"monster %q belongs to zone %q, not snapshot zone %q",
				monster.MonsterID,
				monster.ZoneID,
				zoneID,
			)
		}
		snapshots = append(snapshots, MonsterToAuthoritativeState(monster))
	}

	playerSnapshots := make([]PublicPlayerState, 0, len(players))
	for _, otherPlayer := range players {
		if otherPlayer.ZoneID != zoneID {
			return WorldSnapshotMessage{}, fmt.Errorf(
				"public player %q belongs to zone %q, not snapshot zone %q",
				otherPlayer.PlayerID,
				otherPlayer.ZoneID,
				zoneID,
			)
		}
		if otherPlayer.PlayerID == player.Player.PlayerID {
			return WorldSnapshotMessage{}, fmt.Errorf(
				"snapshot owner %q cannot also be public",
				otherPlayer.PlayerID,
			)
		}
		playerSnapshots = append(playerSnapshots, PlayerToPublicState(otherPlayer))
	}

	npcSnapshots := make([]NPCSnapshot, 0, len(npcs))
	for _, npc := range npcs {
		if npc.ZoneID != zoneID {
			return WorldSnapshotMessage{}, fmt.Errorf(
				"NPC %q belongs to zone %q, not snapshot zone %q",
				npc.NPCID,
				npc.ZoneID,
				zoneID,
			)
		}
		snapshot, err := NPCToSnapshot(registry, npc)
		if err != nil {
			return WorldSnapshotMessage{}, fmt.Errorf("build NPC snapshot: %w", err)
		}
		npcSnapshots = append(npcSnapshots, snapshot)
	}

	lootSnapshots := make([]LootContainerSnapshot, 0, len(lootContainers))
	for index := range lootContainers {
		if lootContainers[index].ZoneID != zoneID {
			return WorldSnapshotMessage{}, fmt.Errorf(
				"loot container %q belongs to zone %q, not snapshot zone %q",
				lootContainers[index].ContainerID,
				lootContainers[index].ZoneID,
				zoneID,
			)
		}
		lootSnapshots = append(lootSnapshots, LootToSnapshot(lootContainers[index]))
	}

	return WorldSnapshotMessage{
		Type: "world_snapshot",
		Payload: WorldSnapshotPayload{
			ZoneID:         zoneID,
			Player:         SelfPlayerToSnapshot(*player),
			Players:        playerSnapshots,
			Monsters:       snapshots,
			NPCs:           npcSnapshots,
			LootContainers: lootSnapshots,
			Quests: BuildQuestJournalSummary(registry, func() []character.QuestProgress {
				return player.Player.Quests
			}()),
		},
	}, nil
}

func copyLootContainer(container world.LootContainer) world.LootContainer {
	containerCopy := container
	containerCopy.Items = make([]world.LootItemInstance, len(container.Items))
	for index := range container.Items {
		itemCopy := container.Items[index]
		definitionCopy := itemCopy.Definition
		if itemCopy.Definition.Equipment != nil {
			equipmentCopy := *itemCopy.Definition.Equipment
			equipmentCopy.AllowedSlots = append(
				[]content.EquipmentSlot(nil),
				itemCopy.Definition.Equipment.AllowedSlots...,
			)
			definitionCopy.Equipment = &equipmentCopy
		}
		if itemCopy.Definition.Consumable != nil {
			consumableCopy := *itemCopy.Definition.Consumable
			definitionCopy.Consumable = &consumableCopy
		}
		itemCopy.Definition = definitionCopy
		containerCopy.Items[index] = itemCopy
	}
	return containerCopy
}

func BuildEnterWorldFailedMessage(reason string) EnterWorldFailedMessage {
	return BuildTypedEnterWorldFailedMessage("", reason)
}

func BuildTypedEnterWorldFailedMessage(
	code EnterWorldFailureCode,
	reason string,
) EnterWorldFailedMessage {
	return EnterWorldFailedMessage{
		Type: "enter_world_failed",
		Payload: EnterWorldFailedPayload{
			Code:   code,
			Reason: reason,
		},
	}
}

func BuildSaveAndLeaveWorldSucceededMessage() SaveAndLeaveWorldSucceededMessage {
	return SaveAndLeaveWorldSucceededMessage{
		Type: "save_and_leave_world_succeeded",
	}
}

func BuildSaveAndLeaveWorldFailedMessage(reason string) SaveAndLeaveWorldFailedMessage {
	return SaveAndLeaveWorldFailedMessage{
		Type: "save_and_leave_world_failed",
		Payload: SaveAndLeaveWorldFailedPayload{
			Reason: reason,
		},
	}
}

func BuildRookGuardStageTransitionFailedMessage(reason string) RookGuardStageTransitionFailedMessage {
	return RookGuardStageTransitionFailedMessage{
		Type: "rookguard_stage_transition_failed",
		Payload: RookGuardStageTransitionFailedPayload{
			Reason: reason,
		},
	}
}

func BuildMonsterStateMessage(monsters []world.RuntimeMonster) MonsterStateMessage {
	return BuildAuthoritativeMonsterStateMessage(monsters)
}

func BuildPlayerJoinedMessage(player *world.RuntimePlayer) PlayerStateMessage {
	if player == nil {
		return PlayerStateMessage{
			Type: "player_joined",
		}
	}

	return PlayerStateMessage{
		Type:    "player_joined",
		Payload: PlayerToPublicState(*player),
	}
}

func BuildPlayerStateMessage(player world.RuntimePlayer) PlayerStateMessage {
	return PlayerStateMessage{
		Type:    "player_state",
		Payload: PlayerToPublicState(player),
	}
}

func BuildPlayerLeftMessage(playerID string, zoneID string) PlayerLeftMessage {
	return PlayerLeftMessage{
		Type: "player_left",
		Payload: PlayerLeftPayload{
			PlayerID: playerID,
			ZoneID:   zoneID,
		},
	}
}

func roundPosition(value float64) float64 {
	return math.Round(value*100) / 100
}

func BuildCharacterSummaryResponse(
	registry *content.Registry,
	player *world.RuntimePlayer,
) (CharacterSummaryResponse, error) {
	if registry == nil || registry.Items() == nil || player == nil {
		return CharacterSummaryResponse{}, fmt.Errorf("character summary content is unavailable")
	}
	inventory, err := BuildInventorySummary(registry.Items(), player.Inventory)
	if err != nil {
		return CharacterSummaryResponse{}, err
	}
	finalStats := world.PlayerFinalBattleStats(player, registry.Items(), time.Now().UnixMilli())

	return CharacterSummaryResponse{
		PlayerID:         player.PlayerID,
		Name:             player.Name,
		ZoneID:           player.ZoneID,
		CharacterLevel:   player.CharacterLevel,
		CurrentHP:        player.CurrentHP,
		MaxHP:            finalStats.MaxHP,
		CurrentMana:      player.CurrentMana,
		Coins:            player.Coins,
		MaxMana:          finalStats.MaxMana,
		Skills:           player.Stats.Skills,
		FinalBattleStats: finalStats,
		Equipment:        player.Equipment,
		EquippedItems:    registry.Items().GetEquippedItemDefinitions(player.Equipment),
		Inventory:        inventory,
		Magic:            BuildCharacterMagicSummary(player.Magic, player.MagicSpecializationPoints),
		Quests:           BuildQuestJournalSummary(registry, player.Quests),
	}, nil
}

func BuildLootContainerSpawnedMessage(container *world.LootContainer) LootContainerSpawnedMessage {
	if container == nil {
		return LootContainerSpawnedMessage{
			Type: "loot_container_spawned",
		}
	}

	return LootContainerSpawnedMessage{
		Type:    "loot_container_spawned",
		Payload: LootToSnapshot(*container),
	}
}

func BuildLootContainerUpdatedMessage(container *world.LootContainer) LootContainerUpdatedMessage {
	if container == nil {
		return LootContainerUpdatedMessage{
			Type: "loot_container_updated",
		}
	}

	return LootContainerUpdatedMessage{
		Type:    "loot_container_updated",
		Payload: LootToSnapshot(*container),
	}
}

func BuildLootContainerRemovedMessage(containerID string, zoneID string) LootContainerRemovedMessage {
	return LootContainerRemovedMessage{
		Type: "loot_container_removed",
		Payload: LootContainerRemovedPayload{
			ContainerID: containerID,
			ZoneID:      zoneID,
		},
	}
}

func BuildInventorySummary(
	items *content.ItemRegistry,
	inventory []character.InventoryItem,
) ([]InventoryItemSummary, error) {
	if items == nil {
		return nil, fmt.Errorf("item registry is unavailable")
	}
	summary := make([]InventoryItemSummary, 0, len(inventory))

	for _, inventoryItem := range inventory {
		definition, ok := items.Get(inventoryItem.ItemID)
		if !ok {
			return nil, fmt.Errorf("inventory item %q references unknown item %q", inventoryItem.InstanceID, inventoryItem.ItemID)
		}

		summary = append(summary, InventoryItemSummary{
			InstanceID: inventoryItem.InstanceID,
			Quantity:   inventoryItem.Quantity,
			Definition: definition,
		})
	}

	return summary, nil
}

func BuildMonsterStatusEffectSummary(effects []world.MonsterStatusEffect) []MonsterStatusEffectPayload {
	summary := make([]MonsterStatusEffectPayload, 0, len(effects))

	for _, effect := range effects {
		summary = append(summary, MonsterStatusEffectPayload{
			EffectType:      string(effect.EffectType),
			ExpiresAtUnix:   effect.ExpiresAtUnix,
			DamagePerSecond: effect.DamagePerSecond,
			SlowPercent:     effect.SlowPercent,
		})
	}

	return summary
}

func BuildPlayerStatusEffectSummary(effects []world.PlayerStatusEffect) []PlayerStatusEffectPayload {
	now := time.Now().UnixMilli()
	summary := make([]PlayerStatusEffectPayload, 0, len(effects))

	for _, effect := range effects {
		if effect.ExpiresAtUnix > 0 && now >= effect.ExpiresAtUnix {
			continue
		}

		summary = append(summary, PlayerStatusEffectPayload{
			EffectType:           string(effect.EffectType),
			ElementMarkID:        effect.ElementMarkID,
			ExpiresAtUnix:        effect.ExpiresAtUnix,
			AttackSpeedPercent:   effect.AttackSpeedPercent,
			MovementSpeedPercent: effect.MovementSpeedPercent,
			DefensePercent:       effect.DefensePercent,
			DodgeChancePercent:   effect.DodgeChancePercent,
			BlockChancePercent:   effect.BlockChancePercent,
		})
	}

	return summary
}

func BuildCharacterMagicSummary(
	characterMagic magic.CharacterMagicState,
	specializationPoints int,
) CharacterMagicSummary {
	summary := CharacterMagicSummary{
		OwnedElements:        []MagicMarkSummary{},
		Paths:                []MagicPathSummary{},
		LearnedMarks:         []MagicLearnedMarkSummary{},
		SpecializationPoints: specializationPoints,
	}

	for _, ownedElement := range characterMagic.OwnedElements {
		definition, ok := magic.GetMarkDefinition(ownedElement.ElementMarkID)
		if !ok {
			continue
		}
		summary.OwnedElements = append(summary.OwnedElements, MagicMarkDefinitionToSummary(definition))
	}

	for _, path := range characterMagic.Paths {
		element, elementOK := magic.GetMarkDefinition(path.ElementMarkID)
		specialization, specializationOK := magic.GetMarkDefinition(path.SpecializationMarkID)
		if !elementOK || !specializationOK {
			continue
		}

		pathSummary := MagicPathSummary{
			Element:        MagicMarkDefinitionToSummary(element),
			Specialization: MagicMarkDefinitionToSummary(specialization),
			Depth:          path.Depth,
		}

		summary.Paths = append(summary.Paths, pathSummary)
	}

	for _, learnedMark := range characterMagic.LearnedMarks {
		definition, ok := magic.GetMarkDefinition(learnedMark.MarkID)
		if !ok {
			continue
		}

		summary.LearnedMarks = append(summary.LearnedMarks, MagicLearnedMarkSummary{
			Mark:            MagicMarkDefinitionToSummary(definition),
			Unlocked:        learnedMark.Unlocked,
			Level:           learnedMark.Level,
			CurrentProgress: learnedMark.CurrentProgress,
			ProgressToNext:  learnedMark.ProgressToNext,
		})
	}

	return summary
}

func BuildMagicSpecializationPointSpendFailedMessage(
	reason string,
) MagicSpecializationPointSpendFailedMessage {
	return MagicSpecializationPointSpendFailedMessage{
		Type: "magic_specialization_point_spend_failed",
		Payload: MagicSpecializationPointSpendFailedPayload{
			Reason: reason,
		},
	}
}

func BuildSpellCreatedMessage(
	playerID string,
	preparedSpell magic.PreparedSpell,
	currentHP int,
	currentMana int,
	nextSpellCastUnix int64,
) SpellCreatedMessage {
	return SpellCreatedMessage{
		Type: "spell_created",
		Payload: SpellCreatedPayload{
			PlayerID:    playerID,
			SpellID:     preparedSpell.SpellID,
			DisplayName: preparedSpell.DisplayName,
			TemplateID:  string(preparedSpell.TemplateID),
			Path: SpellPathPayload{
				Element:        string(preparedSpell.Path.Element),
				Specialization: string(preparedSpell.Path.Specialization),
				Aim:            string(preparedSpell.Path.Aim),
				ExtraEffect:    string(preparedSpell.Path.ExtraEffect),
			},
			AimType:           string(preparedSpell.AimType),
			ManaCost:          preparedSpell.ManaCost,
			Range:             preparedSpell.Range,
			Cooldown:          preparedSpell.CooldownSeconds,
			DamageMin:         preparedSpell.DamageMin,
			DamageMax:         preparedSpell.DamageMax,
			HealingMin:        preparedSpell.HealingMin,
			HealingMax:        preparedSpell.HealingMax,
			NextSpellCastUnix: nextSpellCastUnix,
			ElementalEffect: BuildSpellElementalEffectPayload(
				preparedSpell.ElementalEffect,
			),
			BuffEffect: BuildSpellBuffEffectPayload(
				preparedSpell.BuffEffect,
			),
		},
	}
}

func BuildSpellElementalEffectPayload(
	effect *magic.PreparedSpellElementalEffect,
) *SpellElementalEffectPayload {
	if effect == nil {
		return nil
	}

	return &SpellElementalEffectPayload{
		EffectType:        string(effect.EffectType),
		Duration:          effect.DurationSeconds,
		DamagePerSecond:   effect.DamagePerSecond,
		SlowPercent:       effect.SlowPercent,
		PushDistanceTiles: effect.PushDistanceTiles,
	}
}

func BuildSpellBuffEffectPayload(
	effect *magic.PreparedSpellBuffEffect,
) *SpellBuffEffectPayload {
	if effect == nil {
		return nil
	}

	return &SpellBuffEffectPayload{
		Duration:             effect.DurationSeconds,
		AttackSpeedPercent:   effect.AttackSpeedPercent,
		MovementSpeedPercent: effect.MovementSpeedPercent,
		DefensePercent:       effect.DefensePercent,
		DodgeChancePercent:   effect.DodgeChancePercent,
		BlockChancePercent:   effect.BlockChancePercent,
	}
}

func BuildSpellCreationFailedMessage(
	playerID string,
	reason string,
	currentHP int,
	currentMana int,
	backlashDamage int,
	playerKilled bool,
	nextSpellCastUnix ...int64,
) SpellCreationFailedMessage {
	nextCastUnix := int64(0)
	if len(nextSpellCastUnix) > 0 {
		nextCastUnix = nextSpellCastUnix[0]
	}

	return SpellCreationFailedMessage{
		Type: "spell_creation_failed",
		Payload: SpellCreationFailedPayload{
			PlayerID:          playerID,
			Reason:            reason,
			NextSpellCastUnix: nextCastUnix,
		},
	}
}

func BuildSpellResultMessage(payload SpellResultPayload) SpellResultMessage {
	return SpellResultMessage{
		Type:    "spell_result",
		Payload: payload,
	}
}

func BuildSpellCastSucceededMessage(
	playerID string,
	spellID string,
	nextSpellCastUnix int64,
) SpellCastSucceededMessage {
	return SpellCastSucceededMessage{
		Type: "spell_cast_succeeded",
		Payload: SpellCastSucceededPayload{
			PlayerID:          playerID,
			SpellID:           spellID,
			NextSpellCastUnix: nextSpellCastUnix,
		},
	}
}
