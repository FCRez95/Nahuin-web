package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"

	"github.com/coder/websocket"
)

func (s *Server) handlePerformItemAction(
	ctx context.Context,
	client *Client,
	payloadBytes json.RawMessage,
) error {
	var payload protocol.PerformItemActionPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.writeItemActionFailure(ctx, client, "", "", "invalid_payload")
	}
	if err := protocol.ValidatePerformItemActionPayload(payload); err != nil {
		return s.writeItemActionFailure(
			ctx,
			client,
			payload.RequestID,
			payload.Action,
			"invalid_payload",
		)
	}

	playerID, _ := s.persistenceBinding(client)
	if playerID == "" {
		return s.writeItemActionFailure(
			ctx,
			client,
			payload.RequestID,
			payload.Action,
			"player_not_in_world",
		)
	}

	result, err := s.State.PerformItemAction(world.ItemActionRequest{
		PlayerID:        playerID,
		Action:          payload.Action,
		InventoryItemID: payload.InventoryItemID,
		EquipmentSlot:   payload.EquipmentSlot,
	}, s.Content.Items(), time.Now())
	if err != nil {
		reason := itemActionFailureReason(err)
		if errors.Is(err, world.ErrItemActionStateUnavailable) {
			log.Printf("item action invariant failed: %v", err)
		}
		return s.writeItemActionFailure(ctx, client, payload.RequestID, payload.Action, reason)
	}

	s.publishPlayerRealtimeAlreadyHeld(
		result.RealtimeFacts,
		result.PublishSelf,
		result.PublishPublic,
	)
	if result.Action == world.ItemActionUse && result.HealthRestored > 0 {
		s.broadcastJSONToZoneAlreadyHeld(
			result.Player.ZoneID,
			protocol.HealingAppliedMessage{
				Type: "healing_applied",
				Payload: protocol.HealingAppliedPayload{
					SourceKind:     "item",
					SourceID:       result.ItemID,
					PlayerID:       result.Player.PlayerID,
					PlayerPosition: result.Player.Position,
					Amount:         result.HealthRestored,
				},
			},
		)
	}
	s.enqueueJSONToPlayerAlreadyHeld(
		playerID,
		protocol.BuildCharacterRefreshRequiredMessage(),
	)

	summary, err := protocol.BuildCharacterSummaryResponse(s.Content, &result.Player)
	if err != nil {
		log.Printf("item_action_committed_projection_invariant: %v", err)
		return s.stopClientAfterDrain(
			client,
			websocket.StatusInternalError,
			"item action projection invariant",
		)
	}
	success, err := protocol.BuildItemActionSucceededMessage(protocol.ItemActionSucceededPayload{
		RequestID:      payload.RequestID,
		Action:         result.Action,
		ItemID:         result.ItemID,
		EquipmentSlot:  result.EquipmentSlot,
		HealthRestored: result.HealthRestored,
		Summary:        summary,
	})
	if err != nil {
		log.Printf("item_action_committed_result_invariant: %v", err)
		return s.stopClientAfterDrain(
			client,
			websocket.StatusInternalError,
			"item action result invariant",
		)
	}
	return s.EnqueueJSON(client, success)
}

func (s *Server) writeItemActionFailure(
	ctx context.Context,
	client *Client,
	requestID string,
	action world.ItemAction,
	reason string,
) error {
	message, err := protocol.BuildItemActionFailedMessage(requestID, action, reason)
	if err != nil {
		log.Printf("item action failure invariant failed: %v", err)
		message, _ = protocol.BuildItemActionFailedMessage("", "", "invalid_payload")
	}
	return s.EnqueueJSON(client, message)
}

func itemActionFailureReason(err error) string {
	switch {
	case errors.Is(err, world.ErrItemActionPlayerNotFound):
		return "player_not_in_world"
	case errors.Is(err, world.ErrItemActionPlayerDead):
		return "player_dead"
	case errors.Is(err, world.ErrItemActionItemUnavailable):
		return "item_unavailable"
	case errors.Is(err, world.ErrItemActionInvalidSlot):
		return "invalid_slot"
	case errors.Is(err, world.ErrItemActionLevelRequirement):
		return "level_requirement"
	case errors.Is(err, world.ErrItemActionSkillRequirement):
		return "skill_requirement"
	case errors.Is(err, world.ErrItemActionInventoryLimit):
		return "inventory_limit"
	case errors.Is(err, world.ErrItemActionHealthFull):
		return "health_full"
	case errors.Is(err, world.ErrItemActionStateUnavailable),
		errors.Is(err, world.ErrItemActionUnavailable):
		return "action_unavailable"
	default:
		return "action_unavailable"
	}
}
