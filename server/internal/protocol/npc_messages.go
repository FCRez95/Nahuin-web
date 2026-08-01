package protocol

import (
	"fmt"
	"math"

	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

type NPCSnapshot struct {
	PlacementID         string         `json:"placementId"`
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
	ChoiceID      string                 `json:"choiceId"`
	Label         string                 `json:"label"`
	Action        *DialogueActionPayload `json:"action,omitempty"`
	NextPageIndex *int                   `json:"nextPageIndex,omitempty"`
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

type ActionDialogueActionPayload struct {
	ActionID content.NPCActionID `json:"actionId"`
}

type ActionDialogueChoicePayload struct {
	ChoiceID           string                       `json:"choiceId"`
	Label              string                       `json:"label"`
	Action             *ActionDialogueActionPayload `json:"action,omitempty"`
	NextPageIndex      *int                         `json:"nextPageIndex,omitempty"`
	ClosesConversation bool                         `json:"closesConversation,omitempty"`
}

type ActionDialoguePagePayload struct {
	Text      string                        `json:"text"`
	AllowBack *bool                         `json:"allowBack,omitempty"`
	Choices   []ActionDialogueChoicePayload `json:"choices,omitempty"`
}

type ResolvedActionDialoguePayload struct {
	ActionDialogueID string                      `json:"actionDialogueId"`
	SpeakerName      string                      `json:"speakerName"`
	Pages            []ActionDialoguePagePayload `json:"pages"`
}

type InformationDialogueTopicPayload struct {
	TopicID       string `json:"topicId"`
	ParentTopicID string `json:"parentTopicId,omitempty"`
	Label         string `json:"label"`
	Text          string `json:"text"`
}

type InformationDialoguePayload struct {
	InformationID string                            `json:"informationId"`
	Title         string                            `json:"title"`
	Introduction  string                            `json:"introduction"`
	Topics        []InformationDialogueTopicPayload `json:"topics"`
}

type NPCInteractionPayload struct {
	Type           content.NPCInteractionType     `json:"type"`
	Dialogue       *ResolvedDialoguePayload       `json:"dialogue,omitempty"`
	ActionDialogue *ResolvedActionDialoguePayload `json:"actionDialogue,omitempty"`
	Information    *InformationDialoguePayload    `json:"information,omitempty"`
	Merchant       *MerchantInteractionPayload    `json:"merchant,omitempty"`
}

type InteractNPCPayload struct {
	RequestID   string `json:"requestId"`
	PlacementID string `json:"placementId"`
}

type NPCInteractionStartedPayload struct {
	RequestID   string                `json:"requestId"`
	NPC         NPCSnapshot           `json:"npc"`
	Interaction NPCInteractionPayload `json:"interaction"`
}

type NPCInteractionStartedMessage struct {
	Type    string                       `json:"type"`
	Payload NPCInteractionStartedPayload `json:"payload"`
}

type NPCInteractionFailedPayload struct {
	RequestID   string `json:"requestId"`
	PlacementID string `json:"placementId"`
	Reason      string `json:"reason"`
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
	if npc.PlacementID == "" || npc.NPCID == "" || npc.ZoneID == "" ||
		npc.BodyRadius <= 0 || math.IsNaN(npc.BodyRadius) ||
		math.IsInf(npc.BodyRadius, 0) {
		return NPCSnapshot{}, fmt.Errorf(
			"runtime NPC placement %q is invalid",
			npc.PlacementID,
		)
	}
	return NPCSnapshot{
		PlacementID:         npc.PlacementID,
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
			choicePayload := DialogueChoicePayload{ChoiceID: choice.ChoiceID, Label: choice.Label}
			switch {
			case choice.Action != nil && choice.Navigation == nil:
				choicePayload.Action = &DialogueActionPayload{
					Type:    choice.Action.Type,
					QuestID: choice.Action.QuestID,
				}
				choicePayload.NextPageIndex = copyIntPointer(choice.Action.SuccessPageIndex)
			case choice.Action == nil && choice.Navigation != nil:
				nextPageIndex := choice.Navigation.NextPageIndex
				choicePayload.NextPageIndex = &nextPageIndex
			default:
				return ResolvedDialoguePayload{}, fmt.Errorf("dialogue %q choice %q has invalid semantics", dialogue.ID, choice.ChoiceID)
			}
			pagePayload.Choices = append(pagePayload.Choices, choicePayload)
		}
		payload.Pages = append(payload.Pages, pagePayload)
	}
	return payload, nil
}

func ActionDialogueToPayload(dialogue content.ActionDialogueDefinition) (ResolvedActionDialoguePayload, error) {
	payload := ResolvedActionDialoguePayload{
		ActionDialogueID: dialogue.ID,
		SpeakerName:      dialogue.SpeakerName,
		Pages:            make([]ActionDialoguePagePayload, 0, len(dialogue.Pages)),
	}
	for _, page := range dialogue.Pages {
		pagePayload := ActionDialoguePagePayload{
			Text:      page.Text,
			AllowBack: copyBoolPointer(page.AllowBack),
		}
		for _, choice := range page.Choices {
			choicePayload := ActionDialogueChoicePayload{
				ChoiceID: choice.ChoiceID,
				Label:    choice.Label,
			}
			switch {
			case choice.Action != nil && choice.Navigation == nil && !choice.ClosesConversation:
				if !choice.Action.ActionID.Valid() {
					return ResolvedActionDialoguePayload{}, fmt.Errorf("action dialogue %q choice %q has invalid action", dialogue.ID, choice.ChoiceID)
				}
				if choice.Action.SuccessPageIndex != nil &&
					(*choice.Action.SuccessPageIndex < 0 || *choice.Action.SuccessPageIndex >= len(dialogue.Pages)) {
					return ResolvedActionDialoguePayload{}, fmt.Errorf("action dialogue %q choice %q has invalid success page", dialogue.ID, choice.ChoiceID)
				}
				choicePayload.Action = &ActionDialogueActionPayload{ActionID: choice.Action.ActionID}
				choicePayload.NextPageIndex = copyIntPointer(choice.Action.SuccessPageIndex)
			case choice.Action == nil && choice.Navigation != nil && !choice.ClosesConversation:
				if choice.Navigation.NextPageIndex < 0 || choice.Navigation.NextPageIndex >= len(dialogue.Pages) {
					return ResolvedActionDialoguePayload{}, fmt.Errorf("action dialogue %q choice %q has invalid navigation", dialogue.ID, choice.ChoiceID)
				}
				nextPageIndex := choice.Navigation.NextPageIndex
				choicePayload.NextPageIndex = &nextPageIndex
			case choice.Action == nil && choice.Navigation == nil && choice.ClosesConversation:
				choicePayload.ClosesConversation = true
			default:
				return ResolvedActionDialoguePayload{}, fmt.Errorf("action dialogue %q choice %q has invalid semantics", dialogue.ID, choice.ChoiceID)
			}
			pagePayload.Choices = append(pagePayload.Choices, choicePayload)
		}
		payload.Pages = append(payload.Pages, pagePayload)
	}
	return payload, nil
}

func InformationDialogueToPayload(definition content.InformationDialogueDefinition) InformationDialoguePayload {
	payload := InformationDialoguePayload{
		InformationID: definition.ID,
		Title:         definition.Title,
		Introduction:  definition.Introduction,
		Topics:        make([]InformationDialogueTopicPayload, 0, len(definition.Topics)),
	}
	for _, topic := range definition.Topics {
		payload.Topics = append(payload.Topics, InformationDialogueTopicPayload{
			TopicID:       topic.TopicID,
			ParentTopicID: topic.ParentTopicID,
			Label:         topic.Label,
			Text:          topic.Text,
		})
	}
	return payload
}

func BuildNPCInteractionStartedMessage(requestID string, npc NPCSnapshot, interaction NPCInteractionPayload) (NPCInteractionStartedMessage, error) {
	if err := validateNPCInteractionPayload(interaction); err != nil {
		return NPCInteractionStartedMessage{}, err
	}
	return NPCInteractionStartedMessage{
		Type: "npc_interaction_started",
		Payload: NPCInteractionStartedPayload{
			RequestID:   requestID,
			NPC:         npc,
			Interaction: interaction,
		},
	}, nil
}

func validateNPCInteractionPayload(interaction NPCInteractionPayload) error {
	switch interaction.Type {
	case content.NPCInteractionTypeQuestDialogue:
		if interaction.Dialogue == nil || interaction.ActionDialogue != nil || interaction.Information != nil || interaction.Merchant != nil {
			return fmt.Errorf("quest dialogue interaction must contain only dialogue")
		}
	case content.NPCInteractionTypeActionDialogue:
		if interaction.ActionDialogue == nil || interaction.Dialogue != nil || interaction.Information != nil || interaction.Merchant != nil {
			return fmt.Errorf("action dialogue interaction must contain only action dialogue")
		}
	case content.NPCInteractionTypeInformationDialogue:
		if interaction.Information == nil || interaction.Dialogue != nil || interaction.ActionDialogue != nil || interaction.Merchant != nil {
			return fmt.Errorf("information dialogue interaction must contain only information")
		}
	case content.NPCInteractionTypeMerchant:
		if interaction.Merchant == nil || interaction.Dialogue != nil || interaction.ActionDialogue != nil || interaction.Information != nil {
			return fmt.Errorf("merchant interaction must contain only merchant")
		}
	default:
		return fmt.Errorf("invalid NPC interaction type %q", interaction.Type)
	}
	return nil
}

func BuildNPCInteractionFailedMessage(requestID, placementID, reason string) NPCInteractionFailedMessage {
	return NPCInteractionFailedMessage{
		Type: "npc_interaction_failed",
		Payload: NPCInteractionFailedPayload{
			RequestID:   requestID,
			PlacementID: placementID,
			Reason:      reason,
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

func copyIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
