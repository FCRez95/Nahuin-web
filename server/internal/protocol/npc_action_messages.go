package protocol

import (
	"fmt"
	"strings"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

const npcActionMessageFieldMaxBytes = 128

type PerformNPCActionPayload struct {
	RequestID string              `json:"requestId"`
	NPCID     string              `json:"npcId"`
	ActionID  content.NPCActionID `json:"actionId"`
}

type NPCHealingResultPayload struct {
	Amount    int `json:"amount"`
	CurrentHP int `json:"currentHp"`
	MaxHP     int `json:"maxHp"`
}

type NPCActionSucceededPayload struct {
	RequestID string                   `json:"requestId"`
	PlayerID  string                   `json:"playerId"`
	NPCID     string                   `json:"npcId"`
	ActionID  content.NPCActionID      `json:"actionId"`
	Healing   *NPCHealingResultPayload `json:"healing,omitempty"`
}

type NPCActionSucceededMessage struct {
	Type    string                    `json:"type"`
	Payload NPCActionSucceededPayload `json:"payload"`
}

type NPCActionFailedPayload struct {
	RequestID string              `json:"requestId"`
	NPCID     string              `json:"npcId"`
	ActionID  content.NPCActionID `json:"actionId"`
	Reason    string              `json:"reason"`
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
		!validActionMessageField(result.NPCID) || !result.ActionID.Valid() {
		return NPCActionSucceededMessage{}, fmt.Errorf("invalid NPC action success identity")
	}
	payload := NPCActionSucceededPayload{
		RequestID: requestID,
		PlayerID:  result.PlayerID,
		NPCID:     result.NPCID,
		ActionID:  result.ActionID,
	}
	switch result.ActionID {
	case content.NPCActionIDHeal:
		if result.Healing == nil || result.Healing.Amount < 0 ||
			result.Healing.CurrentHP < 0 || result.Healing.MaxHP <= 0 {
			return NPCActionSucceededMessage{}, fmt.Errorf("heal action requires valid healing result")
		}
		payload.Healing = &NPCHealingResultPayload{
			Amount:    result.Healing.Amount,
			CurrentHP: result.Healing.CurrentHP,
			MaxHP:     result.Healing.MaxHP,
		}
	default:
		return NPCActionSucceededMessage{}, fmt.Errorf("unsupported NPC action %q", result.ActionID)
	}
	return NPCActionSucceededMessage{Type: "npc_action_succeeded", Payload: payload}, nil
}

func BuildNPCActionFailedMessage(
	requestID string,
	npcID string,
	actionID content.NPCActionID,
	reason string,
) NPCActionFailedMessage {
	return NPCActionFailedMessage{
		Type: "npc_action_failed",
		Payload: NPCActionFailedPayload{
			RequestID: requestID,
			NPCID:     npcID,
			ActionID:  actionID,
			Reason:    reason,
		},
	}
}

func validActionMessageField(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && len(value) <= npcActionMessageFieldMaxBytes
}
