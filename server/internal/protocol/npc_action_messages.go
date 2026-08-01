package protocol

import (
	"fmt"
	"strings"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

const npcActionMessageFieldMaxBytes = 128

type PerformNPCActionPayload struct {
	RequestID   string              `json:"requestId"`
	PlacementID string              `json:"placementId"`
	ActionID    content.NPCActionID `json:"actionId"`
}

type NPCHealingResultPayload struct {
	Amount int `json:"amount"`
}

type NPCActionSucceededPayload struct {
	RequestID   string                   `json:"requestId"`
	PlayerID    string                   `json:"playerId"`
	PlacementID string                   `json:"placementId"`
	ActionID    content.NPCActionID      `json:"actionId"`
	Healing     *NPCHealingResultPayload `json:"healing,omitempty"`
}

type NPCActionSucceededMessage struct {
	Type    string                    `json:"type"`
	Payload NPCActionSucceededPayload `json:"payload"`
}

type NPCActionFailedPayload struct {
	RequestID   string              `json:"requestId"`
	PlacementID string              `json:"placementId"`
	ActionID    content.NPCActionID `json:"actionId"`
	Reason      string              `json:"reason"`
}

type NPCActionFailedMessage struct {
	Type    string                 `json:"type"`
	Payload NPCActionFailedPayload `json:"payload"`
}

func BuildNPCActionSucceededMessage(
	requestID string,
	result world.NPCActionResult,
) (NPCActionSucceededMessage, error) {
	if !validActionMessageField(requestID) || !validActionMessageField(result.PlayerID) ||
		!validActionMessageField(result.PlacementID) || !result.ActionID.Valid() {
		return NPCActionSucceededMessage{}, fmt.Errorf("invalid NPC action success identity")
	}
	payload := NPCActionSucceededPayload{
		RequestID:   requestID,
		PlayerID:    result.PlayerID,
		PlacementID: result.PlacementID,
		ActionID:    result.ActionID,
	}
	switch result.ActionID {
	case content.NPCActionIDHeal:
		if result.Healing == nil || result.Healing.Amount < 0 {
			return NPCActionSucceededMessage{}, fmt.Errorf("heal action requires valid healing result")
		}
		payload.Healing = &NPCHealingResultPayload{
			Amount: result.Healing.Amount,
		}
	default:
		return NPCActionSucceededMessage{}, fmt.Errorf("unsupported NPC action %q", result.ActionID)
	}
	return NPCActionSucceededMessage{Type: "npc_action_succeeded", Payload: payload}, nil
}

func BuildNPCActionFailedMessage(
	requestID string,
	placementID string,
	actionID content.NPCActionID,
	reason string,
) NPCActionFailedMessage {
	return NPCActionFailedMessage{
		Type: "npc_action_failed",
		Payload: NPCActionFailedPayload{
			RequestID:   requestID,
			PlacementID: placementID,
			ActionID:    actionID,
			Reason:      reason,
		},
	}
}

func validActionMessageField(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && len(value) <= npcActionMessageFieldMaxBytes
}
