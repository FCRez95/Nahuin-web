package transport

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"nahuin/server/internal/combat"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
)

func (s *Server) handleAcceptQuest(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.AcceptQuestPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.WriteJSON(ctx, client, protocol.BuildQuestAcceptFailedMessage("", "", "invalid_payload"))
	}
	payload.RequestID = strings.TrimSpace(payload.RequestID)
	payload.QuestID = strings.TrimSpace(payload.QuestID)
	fail := func(reason string) error {
		return s.WriteJSON(ctx, client, protocol.BuildQuestAcceptFailedMessage(payload.RequestID, payload.QuestID, reason))
	}
	if payload.RequestID == "" || len(payload.RequestID) > 128 || payload.QuestID == "" {
		return fail("invalid_payload")
	}
	if client.PlayerID == "" {
		return fail("player_not_in_world")
	}
	if strings.TrimSpace(client.AccessToken) == "" {
		return fail("missing_access_token")
	}
	if _, ok := content.GetQuestDefinition(payload.QuestID); !ok {
		return fail("quest_not_found")
	}
	player, ok := s.State.PlayerCopy(client.PlayerID)
	if !ok {
		return fail("player_not_in_world")
	}
	if existing, ok := s.State.PlayerQuestProgress(client.PlayerID, payload.QuestID); ok {
		summary, valid := protocol.BuildQuestSummary(existing)
		if !valid {
			return fail("quest_not_found")
		}
		return s.WriteJSON(ctx, client, protocol.BuildQuestAcceptedMessage(payload.RequestID, summary))
	}
	if player.ZoneID != world.ZoneRookGuard2 {
		return fail("quest_not_available")
	}
	if s.QuestAccepter == nil {
		return fail("persistence_unavailable")
	}
	progress, err := s.QuestAccepter.AcceptCharacterQuest(ctx, client.PlayerID, payload.QuestID)
	if err != nil {
		log.Printf("quest acceptance failed: %v", err)
		return fail("persistence_failed")
	}
	if !s.State.UpsertPlayerQuestProgress(client.PlayerID, progress) {
		return fail("player_not_in_world")
	}
	summary, valid := protocol.BuildQuestSummary(progress)
	if !valid {
		return fail("quest_not_found")
	}
	return s.WriteJSON(ctx, client, protocol.BuildQuestAcceptedMessage(payload.RequestID, summary))
}

func (s *Server) handleEnterWorld(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var playerID string

	if err := json.Unmarshal(payloadBytes, &playerID); err == nil {
		if !s.TrySetClientPlayerID(client, playerID) {
			return s.rejectDuplicatePlayerSession(ctx, client)
		}

		s.State.InitializeZone1Monsters()

		var playerSnapshot *world.RuntimePlayer
		if player, ok := s.State.PlayerCopy(playerID); ok {
			playerSnapshot = &player
		}

		zoneID := "zone_1"
		if playerSnapshot != nil {
			zoneID = playerSnapshot.ZoneID
		}

		otherPlayers := s.visiblePlayerCopiesInZone(zoneID, playerID)
		snapshot := protocol.BuildWorldSnapshot(zoneID, s.State.MonsterCopiesInZone(zoneID), playerSnapshot, otherPlayers)
		return s.WriteJSON(ctx, client, snapshot)
	}

	var payload protocol.EnterWorldPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid enter_world payload: %v", err)
		return s.WriteJSON(ctx, client, protocol.BuildEnterWorldFailedMessage("invalid enter_world payload"))
	}

	if s.CharacterLoader == nil {
		log.Printf("enter_world failed: character loader is not configured")
		return s.WriteJSON(ctx, client, protocol.BuildEnterWorldFailedMessage("character loader is not configured"))
	}

	if !s.TrySetClientPlayerID(client, payload.CharacterID) {
		return s.rejectDuplicatePlayerSession(ctx, client)
	}

	player, err := s.CharacterLoader.LoadRuntimePlayer(ctx, payload.CharacterID, payload.AccessToken)
	if err != nil {
		s.ReleaseClientPlayerID(client)
		log.Printf("enter_world failed. character=%s reason=%v", payload.CharacterID, err)
		return s.WriteJSON(ctx, client, protocol.BuildEnterWorldFailedMessage(err.Error()))
	}

	s.State.AddOrUpdatePlayer(player)
	client.AccessToken = payload.AccessToken
	if player.ZoneID == "zone_1" {
		s.State.InitializeZone1Monsters()
	}

	otherPlayers := s.visiblePlayerCopiesInZone(player.ZoneID, player.PlayerID)
	snapshot := protocol.BuildWorldSnapshot(player.ZoneID, s.State.MonsterCopiesInZone(player.ZoneID), player, otherPlayers)
	if err := s.WriteJSON(ctx, client, snapshot); err != nil {
		return err
	}

	if world.IsOnlinePlayerZone(player.ZoneID) {
		s.BroadcastJSONToZoneExcept(
			ctx,
			player.ZoneID,
			player.PlayerID,
			protocol.BuildPlayerJoinedMessage(player),
		)
	}
	return nil
}

func (s *Server) visiblePlayerCopiesInZone(zoneID string, excludedPlayerID string) []world.RuntimePlayer {
	if !world.IsOnlinePlayerZone(zoneID) {
		return nil
	}

	return s.State.PlayerCopiesInZone(zoneID, excludedPlayerID)
}

func (s *Server) handleAdvanceRookGuardStage(ctx context.Context, client *Client) error {
	playerID := client.PlayerID
	if playerID == "" {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildRookGuardStageTransitionFailedMessage("player not in world"),
		)
	}

	result := s.State.MovePlayerToZone(
		playerID,
		world.ZoneRookGuard1,
		world.ZoneRookGuard2,
		world.RookGuardStageTwoStartPosition,
	)
	if !result.PlayerFound {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildRookGuardStageTransitionFailedMessage("player not found"),
		)
	}
	if !result.Accepted {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildRookGuardStageTransitionFailedMessage(result.Reason),
		)
	}

	if world.IsOnlinePlayerZone(result.PreviousZoneID) {
		s.BroadcastJSONToZone(
			ctx,
			result.PreviousZoneID,
			protocol.BuildPlayerLeftMessage(result.Player.PlayerID, result.PreviousZoneID),
		)
	}

	if result.Player.ZoneID == "zone_1" {
		s.State.InitializeZone1Monsters()
	}

	otherPlayers := s.visiblePlayerCopiesInZone(result.Player.ZoneID, result.Player.PlayerID)
	snapshot := protocol.BuildWorldSnapshot(
		result.Player.ZoneID,
		s.State.MonsterCopiesInZone(result.Player.ZoneID),
		&result.Player,
		otherPlayers,
	)
	if err := s.WriteJSON(ctx, client, snapshot); err != nil {
		return err
	}

	if world.IsOnlinePlayerZone(result.Player.ZoneID) {
		s.BroadcastJSONToZoneExcept(
			ctx,
			result.Player.ZoneID,
			result.Player.PlayerID,
			protocol.BuildPlayerJoinedMessage(&result.Player),
		)
	}

	return nil
}

func (s *Server) handleSaveAndLeaveWorld(ctx context.Context, client *Client) error {
	playerID := client.PlayerID
	if playerID == "" {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSaveAndLeaveWorldFailedMessage("player not in world"),
		)
	}

	if s.CharacterSaver == nil {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSaveAndLeaveWorldFailedMessage("character saver is not configured"),
		)
	}

	if client.AccessToken == "" {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSaveAndLeaveWorldFailedMessage("missing access token"),
		)
	}

	player, removed := s.State.RemovePlayer(playerID)
	if !removed {
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSaveAndLeaveWorldFailedMessage("player not found"),
		)
	}

	if err := s.CharacterSaver.SaveRuntimePlayer(ctx, &player, client.AccessToken); err != nil {
		s.State.AddOrUpdatePlayer(&player)
		log.Printf("save_and_leave_world failed. player=%s reason=%v", playerID, err)
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSaveAndLeaveWorldFailedMessage(err.Error()),
		)
	}

	s.ReleaseClientPlayerID(client)
	if world.IsOnlinePlayerZone(player.ZoneID) {
		s.BroadcastJSONToZone(
			ctx,
			player.ZoneID,
			protocol.BuildPlayerLeftMessage(player.PlayerID, player.ZoneID),
		)
	}

	log.Printf("save_and_leave_world success. player=%s", playerID)
	return s.WriteJSON(ctx, client, protocol.BuildSaveAndLeaveWorldSucceededMessage())
}

func (s *Server) rejectDuplicatePlayerSession(ctx context.Context, client *Client) error {
	err := s.WriteJSON(ctx, client, protocol.BuildEnterWorldFailedMessage("character already online"))
	if client.Conn != nil {
		if closeErr := client.Conn.Close(websocket.StatusPolicyViolation, "character already online"); closeErr != nil {
			log.Printf("duplicate player close error: %v", closeErr)
		}
	}
	return err
}

func (s *Server) handlePlayerPosition(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.PlayerPositionPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid player_position payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("position update before enter_world")
		return
	}

	result := s.State.UpdatePlayerPosition(
		playerID,
		world.Position{
			X: payload.X,
			Y: payload.Y,
		},
		world.PlayerPositionValidationOptions{
			ValidateSpeed: s.ValidatePlayerMovementSpeed,
		},
	)

	if !result.PlayerFound {
		log.Printf("position update for unknown player: %s", playerID)
		return
	}

	if result.Accepted {
		player, ok := s.State.PlayerCopy(playerID)
		if ok && world.IsOnlinePlayerZone(player.ZoneID) {
			s.BroadcastJSONToZoneExcept(
				ctx,
				player.ZoneID,
				player.PlayerID,
				protocol.BuildPlayerMovedMessage(player),
			)
		}
		return
	}

	log.Printf(
		"position correction. player=%s reason=%s x=%.2f y=%.2f",
		playerID,
		result.Reason,
		result.CorrectedPosition.X,
		result.CorrectedPosition.Y,
	)

	if err := s.WriteJSON(
		ctx,
		client,
		protocol.BuildPlayerPositionCorrectionMessage(
			playerID,
			result.CorrectedPosition,
			result.Reason,
		),
	); err != nil {
		log.Printf("player correction write error: %v", err)
	}
}

func (s *Server) handleSelectTarget(client *Client, payloadBytes json.RawMessage) {
	var payload protocol.SelectTargetPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid select_target payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("select_target before enter_world")
		return
	}

	if !s.State.SetPlayerTarget(playerID, payload.TargetID) {
		log.Printf("failed to select target. player=%s target=%s", playerID, payload.TargetID)
		return
	}

	log.Printf("player %s selected target %s", playerID, payload.TargetID)
}

func (s *Server) handleClearTarget(client *Client, payloadBytes json.RawMessage) {
	var payload protocol.ClearTargetPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid clear_target payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("clear_target before enter_world")
		return
	}

	if !s.State.ClearPlayerTarget(playerID) {
		log.Printf("failed to clear target. player=%s", playerID)
		return
	}

	log.Printf("player %s cleared target", playerID)
}

func (s *Server) handlePickupLoot(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.PickupLootPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid pickup_loot payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("pickup_loot before enter_world")
		return
	}

	result := s.State.PickupLoot(
		playerID,
		payload.ContainerID,
		payload.ItemInstanceID,
		payload.PickupAll,
	)

	if !result.PickedUp {
		log.Printf(
			"pickup_loot ignored. player=%s container=%s item=%s pickupAll=%t",
			playerID,
			payload.ContainerID,
			payload.ItemInstanceID,
			payload.PickupAll,
		)
		return
	}

	log.Printf(
		"pickup_loot success. player=%s container=%s item=%s pickupAll=%t",
		playerID,
		payload.ContainerID,
		payload.ItemInstanceID,
		payload.PickupAll,
	)

	if result.UpdatedContainer != nil {
		s.BroadcastJSON(ctx, protocol.BuildLootContainerUpdatedMessage(result.UpdatedContainer))
	}

	if result.RemovedContainerID != "" {
		s.BroadcastJSON(ctx, protocol.BuildLootContainerRemovedMessage(result.RemovedContainerID))
	}
}

func (s *Server) handleEquipItem(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.EquipItemPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid equip_item payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("equip_item before enter_world")
		return
	}

	success := s.State.EquipItem(
		playerID,
		payload.InventoryItemID,
		content.EquipmentSlot(payload.EquipmentSlot),
	)

	if success {
		log.Printf("equip_item success. player=%s item=%s slot=%s", playerID, payload.InventoryItemID, payload.EquipmentSlot)

		s.WriteJSONToPlayer(ctx, playerID, protocol.Message{
			Type: "character_refresh_required",
		})
		return
	}

	log.Printf("equip_item ignored. player=%s item=%s slot=%s", playerID, payload.InventoryItemID, payload.EquipmentSlot)
}

func (s *Server) handleUnequipItem(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.UnequipItemPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid unequip_item payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("unequip_item before enter_world")
		return
	}

	success := s.State.UnequipItem(
		playerID,
		content.EquipmentSlot(payload.EquipmentSlot),
	)

	if success {
		log.Printf("unequip_item success. player=%s slot=%s", playerID, payload.EquipmentSlot)

		s.WriteJSONToPlayer(ctx, playerID, protocol.Message{
			Type: "character_refresh_required",
		})
		return
	}

	log.Printf("unequip_item ignored. player=%s slot=%s", playerID, payload.EquipmentSlot)
}

func (s *Server) handleSpendMagicSpecializationPoint(
	ctx context.Context,
	client *Client,
	payloadBytes json.RawMessage,
) {
	var payload protocol.SpendMagicSpecializationPointPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid spend_magic_specialization_point payload: %v", err)
		_ = s.WriteJSON(
			ctx,
			client,
			protocol.BuildMagicSpecializationPointSpendFailedMessage("invalid payload"),
		)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("spend_magic_specialization_point before enter_world")
		_ = s.WriteJSON(
			ctx,
			client,
			protocol.BuildMagicSpecializationPointSpendFailedMessage("player not in world"),
		)
		return
	}

	result := s.State.SpendMagicSpecializationPoint(
		playerID,
		magic.MarkID(payload.ElementMarkID),
		magic.MarkID(payload.SpecializationMarkID),
	)
	if !result.Spent {
		log.Printf(
			"spend_magic_specialization_point failed. player=%s element=%s specialization=%s reason=%s",
			playerID,
			payload.ElementMarkID,
			payload.SpecializationMarkID,
			result.Reason,
		)
		_ = s.WriteJSON(
			ctx,
			client,
			protocol.BuildMagicSpecializationPointSpendFailedMessage(result.Reason),
		)
		return
	}

	log.Printf(
		"spend_magic_specialization_point success. player=%s element=%s specialization=%s depth=%d points=%d",
		playerID,
		payload.ElementMarkID,
		payload.SpecializationMarkID,
		result.Path.Depth,
		result.SpecializationPoints,
	)
	s.WriteJSONToPlayer(ctx, playerID, protocol.Message{
		Type: "character_refresh_required",
	})
}

func (s *Server) handleCreateSpell(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.CreateSpellPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid create_spell payload: %v", err)
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSpellCreationFailedMessage("", "invalid create_spell payload", 0, 0, 0, false),
		)
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("create_spell before enter_world")
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSpellCreationFailedMessage("", "player not in world", 0, 0, 0, false),
		)
	}

	creation := s.State.BeginPlayerSpellCreation(playerID, payload.ManaCharged)
	if !creation.PlayerFound {
		log.Printf("create_spell failed. player not found: %s", playerID)
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSpellCreationFailedMessage(playerID, "player not found", 0, 0, 0, false),
		)
	}
	if creation.CooldownActive {
		log.Printf("create_spell failed. player=%s reason=spell cooldown", playerID)
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSpellCreationFailedMessage(
				playerID,
				"spell cooldown",
				creation.CurrentHP,
				creation.CurrentMana,
				0,
				false,
				creation.NextSpellCastUnix,
			),
		)
	}

	request := magic.SpellBuildRequest{
		PlayerID: playerID,
		Path: magic.SpellPath{
			Element:        magic.MarkID(payload.Path.Element),
			Specialization: magic.MarkID(payload.Path.Specialization),
			Aim:            magic.MarkID(payload.Path.Aim),
			ExtraEffect:    magic.MarkID(payload.Path.ExtraEffect),
		},
		ManaCharged: creation.ManaSpent,
		MagicLevel:  creation.MagicLevel,
	}

	result, err := magic.BuildPreparedSpell(request, creation.CharacterMagic)
	if err != nil {
		failure := s.State.FailPlayerSpellCreation(playerID, creation.ManaSpent)
		log.Printf("create_spell failed. player=%s reason=%v", playerID, err)
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSpellCreationFailedMessage(
				playerID,
				err.Error(),
				failure.CurrentHP,
				failure.CurrentMana,
				failure.BacklashDamage,
				failure.PlayerKilled,
			),
		)
	}

	success := s.State.CompletePlayerSpellCreation(playerID, result.PreparedSpell)
	if !success.PlayerFound {
		failure := s.State.FailPlayerSpellCreation(playerID, creation.ManaSpent)
		log.Printf("create_spell failed. could not store prepared spell. player=%s", playerID)
		return s.WriteJSON(
			ctx,
			client,
			protocol.BuildSpellCreationFailedMessage(
				playerID,
				"could not store prepared spell",
				failure.CurrentHP,
				failure.CurrentMana,
				failure.BacklashDamage,
				failure.PlayerKilled,
			),
		)
	}

	log.Printf(
		"create_spell success. player=%s spell=%s mana_spent=%d damage=%d-%d healing=%d-%d",
		playerID,
		result.PreparedSpell.SpellID,
		creation.ManaSpent,
		result.PreparedSpell.DamageMin,
		result.PreparedSpell.DamageMax,
		result.PreparedSpell.HealingMin,
		result.PreparedSpell.HealingMax,
	)

	return s.WriteJSON(
		ctx,
		client,
		protocol.BuildSpellCreatedMessage(
			playerID,
			result.PreparedSpell,
			success.CurrentHP,
			success.CurrentMana,
			success.NextSpellCastUnix,
		),
	)
}

func (s *Server) handleCastSpell(ctx context.Context, client *Client, payloadBytes json.RawMessage) {
	var payload protocol.SpellCastPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid spell_cast payload: %v", err)
		return
	}

	playerID := client.PlayerID
	if playerID == "" {
		log.Printf("spell_cast before enter_world")
		return
	}

	outcome, casted := combat.ProcessPreparedSpellCast(s.State, playerID)
	if !casted {
		log.Printf("spell_cast ignored. player=%s", playerID)
		return
	}

	zoneID := ""
	if player, ok := s.State.PlayerCopy(playerID); ok {
		zoneID = player.ZoneID
	}
	if zoneID == "" {
		s.BroadcastJSON(ctx, protocol.BuildSpellResultMessage(outcome.SpellResult))
	} else {
		s.BroadcastJSONToZone(ctx, zoneID, protocol.BuildSpellResultMessage(outcome.SpellResult))
	}

	if outcome.MonsterStateChanged {
		if zoneID == "" {
			s.BroadcastJSON(ctx, protocol.BuildMonsterStateMessage(s.State.MonsterCopies()))
		} else {
			s.BroadcastJSONToZone(ctx, zoneID, protocol.BuildMonsterStateMessage(s.State.MonsterCopiesInZone(zoneID)))
		}
	}

	if outcome.CreatedLootContainer != nil {
		s.BroadcastJSONToZone(
			ctx,
			outcome.CreatedLootContainer.ZoneID,
			protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer),
		)
	}

	s.sendLevelUpNotifications(
		ctx,
		outcome.SpellResult.PlayerID,
		outcome.CharacterLeveledUp,
		outcome.SkillLeveledUp,
	)
}
