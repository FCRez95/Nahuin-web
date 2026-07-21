package protocol

import (
	"fmt"
	"math"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

type NPCSnapshot struct {
	NPCID               string         `json:"npcId"`
	Name                string         `json:"name"`
	ZoneID              string         `json:"zoneId"`
	Position            world.Position `json:"position"`
	BodyRadius          float64        `json:"bodyRadius"`
	InteractionDistance float64        `json:"interactionDistance"`
	VisualID            string         `json:"visualId"`
}

type DialogueActionPayload struct {
	Type    string `json:"type"`
	QuestID string `json:"questId"`
}

type DialogueChoicePayload struct {
	ChoiceID string                `json:"choiceId"`
	Label    string                `json:"label"`
	Action   DialogueActionPayload `json:"action"`
}

type DialogueTaskStatusPayload struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type DialoguePagePayload struct {
	Text       string                     `json:"text"`
	AllowBack  *bool                      `json:"allowBack,omitempty"`
	TaskStatus *DialogueTaskStatusPayload `json:"taskStatus,omitempty"`
	Choices    []DialogueChoicePayload    `json:"choices,omitempty"`
}

type ResolvedDialoguePayload struct {
	DialogueID  string                `json:"dialogueId"`
	SpeakerName string                `json:"speakerName"`
	Pages       []DialoguePagePayload `json:"pages"`
}

type InteractNPCPayload struct {
	RequestID string `json:"requestId"`
	NPCID     string `json:"npcId"`
}

type NPCInteractionStartedPayload struct {
	RequestID string                  `json:"requestId"`
	NPC       NPCSnapshot             `json:"npc"`
	Dialogue  ResolvedDialoguePayload `json:"dialogue"`
}

type NPCInteractionStartedMessage struct {
	Type    string                       `json:"type"`
	Payload NPCInteractionStartedPayload `json:"payload"`
}

type NPCInteractionFailedPayload struct {
	RequestID string `json:"requestId"`
	NPCID     string `json:"npcId"`
	Reason    string `json:"reason"`
}

type NPCInteractionFailedMessage struct {
	Type    string                      `json:"type"`
	Payload NPCInteractionFailedPayload `json:"payload"`
}

func NPCToSnapshot(registry *content.Registry, npc world.RuntimeNPC) (NPCSnapshot, error) {
	if registry == nil || registry.NPCs() == nil {
		return NPCSnapshot{}, fmt.Errorf("content registry is unavailable")
	}
	definition, ok := registry.NPCs().Get(npc.NPCID)
	if !ok {
		return NPCSnapshot{}, fmt.Errorf("runtime NPC %q has no content definition", npc.NPCID)
	}
	if npc.NPCID == "" || npc.ZoneID == "" || npc.BodyRadius <= 0 || math.IsNaN(npc.BodyRadius) || math.IsInf(npc.BodyRadius, 0) {
		return NPCSnapshot{}, fmt.Errorf("runtime NPC %q is invalid", npc.NPCID)
	}
	return NPCSnapshot{
		NPCID:               npc.NPCID,
		Name:                definition.Name,
		ZoneID:              npc.ZoneID,
		Position:            npc.Position,
		BodyRadius:          npc.BodyRadius,
		InteractionDistance: definition.InteractionDistance,
		VisualID:            definition.VisualID,
	}, nil
}

func DialogueToPayload(dialogue content.DialogueDefinition) (ResolvedDialoguePayload, error) {
	payload := ResolvedDialoguePayload{
		DialogueID:  dialogue.ID,
		SpeakerName: dialogue.SpeakerName,
		Pages:       make([]DialoguePagePayload, 0, len(dialogue.Pages)),
	}
	for _, page := range dialogue.Pages {
		pagePayload := DialoguePagePayload{Text: page.Text, AllowBack: copyBoolPointer(page.AllowBack)}
		if page.TaskStatus != nil {
			pagePayload.TaskStatus = &DialogueTaskStatusPayload{Title: page.TaskStatus.Title, Description: page.TaskStatus.Description}
		}
		for _, choice := range page.Choices {
			if choice.Action == nil {
				return ResolvedDialoguePayload{}, fmt.Errorf("dialogue %q choice %q has no action", dialogue.ID, choice.ChoiceID)
			}
			pagePayload.Choices = append(pagePayload.Choices, DialogueChoicePayload{
				ChoiceID: choice.ChoiceID,
				Label:    choice.Label,
				Action: DialogueActionPayload{
					Type:    choice.Action.Type,
					QuestID: choice.Action.QuestID,
				},
			})
		}
		payload.Pages = append(payload.Pages, pagePayload)
	}
	return payload, nil
}

func BuildNPCInteractionStartedMessage(requestID string, npc NPCSnapshot, dialogue ResolvedDialoguePayload) NPCInteractionStartedMessage {
	return NPCInteractionStartedMessage{
		Type: "npc_interaction_started",
		Payload: NPCInteractionStartedPayload{
			RequestID: requestID,
			NPC:       npc,
			Dialogue:  dialogue,
		},
	}
}

func BuildNPCInteractionFailedMessage(requestID, npcID, reason string) NPCInteractionFailedMessage {
	return NPCInteractionFailedMessage{
		Type: "npc_interaction_failed",
		Payload: NPCInteractionFailedPayload{
			RequestID: requestID,
			NPCID:     npcID,
			Reason:    reason,
		},
	}
}

func copyBoolPointer(value *bool) *bool {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
