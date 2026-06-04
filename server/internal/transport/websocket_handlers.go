package transport

import (
	"context"
	"encoding/json"
	"log"

	"nahuin/server/internal/combat"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func (s *Server) handleEnterWorld(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var playerID string

	if err := json.Unmarshal(payloadBytes, &playerID); err == nil {
		s.SetClientPlayerID(client, playerID)

		s.State.InitializeZone1Monsters()

		var playerSnapshot *world.RuntimePlayer
		if player, ok := s.State.PlayerCopy(playerID); ok {
			playerSnapshot = &player
		}

		snapshot := protocol.BuildWorldSnapshot("zone_1", s.State.MonsterCopies(), playerSnapshot)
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

	player, err := s.CharacterLoader.LoadRuntimePlayer(ctx, payload.CharacterID, payload.AccessToken)
	if err != nil {
		log.Printf("enter_world failed. character=%s reason=%v", payload.CharacterID, err)
		return s.WriteJSON(ctx, client, protocol.BuildEnterWorldFailedMessage(err.Error()))
	}

	s.State.AddOrUpdatePlayer(player)
	s.SetClientPlayerID(client, player.PlayerID)
	s.State.InitializeZone1Monsters()

	snapshot := protocol.BuildWorldSnapshot(player.ZoneID, s.State.MonsterCopies(), player)
	return s.WriteJSON(ctx, client, snapshot)
}

func (s *Server) handlePlayerPosition(ctx context.Context, payloadBytes json.RawMessage) {
	var payload protocol.PlayerPositionPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid player_position payload: %v", err)
		return
	}

	result := s.State.UpdatePlayerPosition(
		payload.PlayerID,
		world.Position{
			X: payload.X,
			Y: payload.Y,
		},
		world.PlayerPositionValidationOptions{
			ValidateSpeed: s.ValidatePlayerMovementSpeed,
		},
	)

	if !result.PlayerFound {
		log.Printf("position update for unknown player: %s", payload.PlayerID)
		return
	}

	if result.Accepted {
		return
	}

	log.Printf(
		"position correction. player=%s reason=%s x=%.2f y=%.2f",
		payload.PlayerID,
		result.Reason,
		result.CorrectedPosition.X,
		result.CorrectedPosition.Y,
	)

	s.WriteJSONToPlayer(
		ctx,
		payload.PlayerID,
		protocol.BuildPlayerPositionCorrectionMessage(
			payload.PlayerID,
			result.CorrectedPosition,
			result.Reason,
		),
	)
}

func (s *Server) handleSelectTarget(payloadBytes json.RawMessage) {
	var payload protocol.SelectTargetPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid select_target payload: %v", err)
		return
	}

	if !s.State.SetPlayerTarget(payload.PlayerID, payload.TargetID) {
		log.Printf("failed to select target. player=%s target=%s", payload.PlayerID, payload.TargetID)
		return
	}

	log.Printf("player %s selected target %s", payload.PlayerID, payload.TargetID)
}

func (s *Server) handleClearTarget(payloadBytes json.RawMessage) {
	var payload protocol.ClearTargetPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid clear_target payload: %v", err)
		return
	}

	if !s.State.ClearPlayerTarget(payload.PlayerID) {
		log.Printf("failed to clear target. player=%s", payload.PlayerID)
		return
	}

	log.Printf("player %s cleared target", payload.PlayerID)
}

func (s *Server) handlePickupLoot(ctx context.Context, payloadBytes json.RawMessage) {
	var payload protocol.PickupLootPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid pickup_loot payload: %v", err)
		return
	}

	result := s.State.PickupLoot(
		payload.PlayerID,
		payload.ContainerID,
		payload.ItemInstanceID,
		payload.PickupAll,
	)

	if !result.PickedUp {
		log.Printf(
			"pickup_loot ignored. player=%s container=%s item=%s pickupAll=%t",
			payload.PlayerID,
			payload.ContainerID,
			payload.ItemInstanceID,
			payload.PickupAll,
		)
		return
	}

	log.Printf(
		"pickup_loot success. player=%s container=%s item=%s pickupAll=%t",
		payload.PlayerID,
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

func (s *Server) handleEquipItem(ctx context.Context, payloadBytes json.RawMessage) {
	var payload protocol.EquipItemPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid equip_item payload: %v", err)
		return
	}

	success := s.State.EquipItem(
		payload.PlayerID,
		payload.InventoryItemID,
		content.EquipmentSlot(payload.EquipmentSlot),
	)

	if success {
		log.Printf("equip_item success. player=%s item=%s slot=%s", payload.PlayerID, payload.InventoryItemID, payload.EquipmentSlot)

		s.WriteJSONToPlayer(ctx, payload.PlayerID, protocol.Message{
			Type: "character_refresh_required",
		})
		return
	}

	log.Printf("equip_item ignored. player=%s item=%s slot=%s", payload.PlayerID, payload.InventoryItemID, payload.EquipmentSlot)
}

func (s *Server) handleUnequipItem(ctx context.Context, payloadBytes json.RawMessage) {
	var payload protocol.UnequipItemPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid unequip_item payload: %v", err)
		return
	}

	success := s.State.UnequipItem(
		payload.PlayerID,
		content.EquipmentSlot(payload.EquipmentSlot),
	)

	if success {
		log.Printf("unequip_item success. player=%s slot=%s", payload.PlayerID, payload.EquipmentSlot)

		s.WriteJSONToPlayer(ctx, payload.PlayerID, protocol.Message{
			Type: "character_refresh_required",
		})
		return
	}

	log.Printf("unequip_item ignored. player=%s slot=%s", payload.PlayerID, payload.EquipmentSlot)
}

func (s *Server) handleCreateSpell(ctx context.Context, client *Client, payloadBytes json.RawMessage) error {
	var payload protocol.CreateSpellPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid create_spell payload: %v", err)
		return s.WriteJSON(ctx, client, protocol.BuildSpellCreationFailedMessage("", "invalid create_spell payload"))
	}

	ownedMarks, magicLevel, ok := s.State.PlayerMagicBuildData(payload.PlayerID)
	if !ok {
		log.Printf("create_spell failed. player not found: %s", payload.PlayerID)
		return s.WriteJSON(ctx, client, protocol.BuildSpellCreationFailedMessage(payload.PlayerID, "player not found"))
	}

	request := magic.SpellBuildRequest{
		PlayerID:    payload.PlayerID,
		Marks:       magicMarkIDsFromStrings(payload.Marks),
		ManaCharged: payload.ManaCharged,
		MagicLevel:  magicLevel,
	}

	result, err := magic.BuildPreparedSpell(request, ownedMarks)
	if err != nil {
		log.Printf("create_spell failed. player=%s reason=%v", payload.PlayerID, err)
		return s.WriteJSON(ctx, client, protocol.BuildSpellCreationFailedMessage(payload.PlayerID, err.Error()))
	}

	if !s.State.PreparePlayerSpell(payload.PlayerID, result.PreparedSpell) {
		log.Printf("create_spell failed. could not store prepared spell. player=%s", payload.PlayerID)
		return s.WriteJSON(ctx, client, protocol.BuildSpellCreationFailedMessage(payload.PlayerID, "could not store prepared spell"))
	}

	log.Printf(
		"create_spell success. player=%s spell=%s damage=%d-%d",
		payload.PlayerID,
		result.PreparedSpell.SpellID,
		result.PreparedSpell.DamageMin,
		result.PreparedSpell.DamageMax,
	)

	return s.WriteJSON(ctx, client, protocol.BuildSpellCreatedMessage(payload.PlayerID, result.PreparedSpell))
}

func magicMarkIDsFromStrings(markStrings []string) []magic.MarkID {
	marks := make([]magic.MarkID, 0, len(markStrings))

	for _, markString := range markStrings {
		marks = append(marks, magic.MarkID(markString))
	}

	return marks
}

func (s *Server) handleCastSpell(ctx context.Context, payloadBytes json.RawMessage) {
	var payload protocol.SpellCastPayload

	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		log.Printf("invalid spell_cast payload: %v", err)
		return
	}

	outcome, casted := combat.ProcessPreparedSpellCast(s.State, payload.PlayerID)
	if !casted {
		log.Printf("spell_cast ignored. player=%s", payload.PlayerID)
		return
	}

	s.BroadcastJSON(ctx, protocol.BuildSpellResultMessage(outcome.SpellResult))

	if outcome.CreatedLootContainer != nil {
		s.BroadcastJSON(ctx, protocol.BuildLootContainerSpawnedMessage(outcome.CreatedLootContainer))
	}

	s.sendLevelUpNotifications(
		ctx,
		outcome.SpellResult.PlayerID,
		outcome.CharacterLeveledUp,
		outcome.SkillLeveledUp,
	)
}
