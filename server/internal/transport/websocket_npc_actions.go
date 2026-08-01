package transport

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/world"
)

func (s *Server) handlePerformNPCAction(
	ctx context.Context,
	client *Client,
	payloadBytes json.RawMessage,
) error {
	var payload protocol.PerformNPCActionPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return s.EnqueueJSON(client, protocol.BuildNPCActionFailedMessage("", "", "", "invalid_payload"))
	}
	payload.RequestID = strings.TrimSpace(payload.RequestID)
	payload.PlacementID = strings.TrimSpace(payload.PlacementID)
	payload.ActionID = content.NPCActionID(strings.TrimSpace(string(payload.ActionID)))
	fail := func(reason string) error {
		return s.EnqueueJSON(client, protocol.BuildNPCActionFailedMessage(payload.RequestID, payload.PlacementID, payload.ActionID, reason))
	}
	if payload.RequestID == "" || len(payload.RequestID) > 128 ||
		payload.PlacementID == "" || len(payload.PlacementID) > 128 ||
		payload.ActionID == "" || len(payload.ActionID) > 128 {
		return fail("invalid_payload")
	}
	if !payload.ActionID.Valid() {
		return fail("action_unavailable")
	}
	npc, ok := s.State.NPCCopy(payload.PlacementID)
	if !ok {
		return fail("npc_not_found")
	}
	if _, ok := s.Content.NPCs().Get(npc.NPCID); !ok {
		return fail("npc_not_found")
	}
	if !s.Content.NPCOffersAction(npc.NPCID, payload.ActionID) {
		return fail("action_unavailable")
	}
	playerID, _ := s.persistenceBinding(client)
	if playerID == "" {
		return fail("player_not_in_world")
	}

	result, err := s.State.PerformNPCAction(
		playerID,
		payload.PlacementID,
		payload.ActionID,
		s.Content,
		time.Now(),
	)
	if err != nil {
		switch {
		case errors.Is(err, world.ErrNPCActionPlayerNotFound):
			return fail("player_not_in_world")
		case errors.Is(err, world.ErrNPCActionNPCNotFound):
			return fail("npc_not_found")
		case errors.Is(err, world.ErrNPCActionUnavailable),
			errors.Is(err, world.ErrNPCActionRegistryUnavailable):
			return fail("action_unavailable")
		case errors.Is(err, world.ErrNPCActionWrongZone):
			return fail("wrong_zone")
		case errors.Is(err, world.ErrNPCActionOutOfRange):
			return fail("out_of_range")
		case errors.Is(err, world.ErrNPCActionPlayerDead):
			return fail("player_dead")
		default:
			log.Printf("NPC action failed: %v", err)
			return fail("action_unavailable")
		}
	}
	message, err := protocol.BuildNPCActionSucceededMessage(payload.RequestID, result)
	if err != nil {
		log.Printf("NPC action payload invariant failed: %v", err)
		return fail("action_unavailable")
	}
	if result.Healing != nil && result.Healing.Amount > 0 {
		s.publishPlayerRealtimeAlreadyHeld(
			result.RealtimeFacts,
			result.PublishSelf,
			result.PublishPublic,
		)
		s.broadcastJSONToZoneAlreadyHeld(
			result.ZoneID,
			protocol.HealingAppliedMessage{
				Type: "healing_applied",
				Payload: protocol.HealingAppliedPayload{
					SourceKind:     "npc",
					SourceID:       result.PlacementID,
					PlayerID:       result.PlayerID,
					PlayerPosition: result.RealtimeFacts.Player.Position,
					Amount:         result.Healing.Amount,
				},
			},
		)
		s.enqueueJSONToPlayerAlreadyHeld(
			playerID,
			protocol.BuildCharacterRefreshRequiredMessage(),
		)
	}
	return s.EnqueueJSON(client, message)
}
