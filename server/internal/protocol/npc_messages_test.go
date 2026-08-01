package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"nahuin/server/internal/content"
)

func TestNPCInteractionPayloadIsDiscriminated(t *testing.T) {
	dialogue := ResolvedDialoguePayload{DialogueID: "dialogue", SpeakerName: "NPC", Pages: []DialoguePagePayload{{Text: "Hello"}}}
	questMessage, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{PlacementID: "npc_1", NPCID: "npc"}, NPCInteractionPayload{Type: content.NPCInteractionTypeQuestDialogue, Dialogue: &dialogue})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(questMessage)
	if !strings.Contains(string(encoded), `"type":"quest_dialogue"`) ||
		strings.Contains(string(encoded), `"actionDialogue":`) || strings.Contains(string(encoded), `"information":`) {
		t.Fatalf("unexpected quest interaction JSON: %s", encoded)
	}
	actionDialogue := ResolvedActionDialoguePayload{
		ActionDialogueID: "action", SpeakerName: "NPC",
		Pages: []ActionDialoguePagePayload{{Text: "Act."}},
	}
	actionMessage, err := BuildNPCInteractionStartedMessage(
		"request",
		NPCSnapshot{PlacementID: "npc_1", NPCID: "npc"},
		NPCInteractionPayload{Type: content.NPCInteractionTypeActionDialogue, ActionDialogue: &actionDialogue},
	)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ = json.Marshal(actionMessage)
	if !strings.Contains(string(encoded), `"type":"action_dialogue"`) ||
		!strings.Contains(string(encoded), `"actionDialogue":`) ||
		strings.Contains(string(encoded), `"dialogue":`) || strings.Contains(string(encoded), `"information":`) {
		t.Fatalf("unexpected action interaction JSON: %s", encoded)
	}
	information := InformationDialoguePayload{InformationID: "information", Title: "Title", Introduction: "Intro", Topics: []InformationDialogueTopicPayload{{TopicID: "one", Label: "One", Text: "Text"}}}
	infoMessage, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{PlacementID: "npc_1", NPCID: "npc"}, NPCInteractionPayload{Type: content.NPCInteractionTypeInformationDialogue, Information: &information})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ = json.Marshal(infoMessage)
	if !strings.Contains(string(encoded), `"type":"information_dialogue"`) ||
		strings.Contains(string(encoded), `"dialogue":`) || strings.Contains(string(encoded), `"actionDialogue":`) {
		t.Fatalf("unexpected information interaction JSON: %s", encoded)
	}
	if _, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{}, NPCInteractionPayload{Type: content.NPCInteractionTypeQuestDialogue, Dialogue: &dialogue, Information: &information}); err == nil {
		t.Fatal("mixed interaction payload must fail")
	}
}

func TestDialogueAndInformationPayloadsPreserveServerAuthoredNavigation(t *testing.T) {
	success := 2
	dialogue, err := DialogueToPayload(content.DialogueDefinition{
		ID: "lessons", SpeakerName: "Instructor",
		Pages: []content.DialoguePageDefinition{
			{
				Text: "Choose.", Choices: []content.DialogueChoiceDefinition{{
					ChoiceID: "view", Label: "View",
					Navigation: &content.DialogueNavigationDefinition{QuestID: "quest", NextPageIndex: 1},
				}},
			},
			{
				Text: "Accept.", Choices: []content.DialogueChoiceDefinition{{
					ChoiceID: "accept", Label: "Accept",
					Action: &content.DialogueActionDefinition{
						Type: content.DialogueActionTypeAcceptQuest, QuestID: "quest",
						SuccessPageIndex: &success,
					},
				}},
			},
			{Text: "Recorded."},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	navigation := dialogue.Pages[0].Choices[0]
	if navigation.Action != nil || navigation.NextPageIndex == nil || *navigation.NextPageIndex != 1 {
		t.Fatalf("unexpected navigation payload: %+v", navigation)
	}
	action := dialogue.Pages[1].Choices[0]
	if action.Action == nil || action.Action.QuestID != "quest" ||
		action.NextPageIndex == nil || *action.NextPageIndex != 2 {
		t.Fatalf("unexpected action payload: %+v", action)
	}

	information := InformationDialogueToPayload(content.InformationDialogueDefinition{
		ID: "information", Title: "Title", Introduction: "Intro",
		Topics: []content.InformationDialogueTopicDefinition{
			{TopicID: "skills", Label: "Skills", Text: "Skills."},
			{TopicID: "learning", ParentTopicID: "skills", Label: "Learning", Text: "Learn."},
		},
	})
	if information.Topics[1].ParentTopicID != "skills" {
		t.Fatalf("information parent was lost: %+v", information)
	}
}

func TestActionDialoguePayloadPreservesActionNavigationCloseAndTerminalPage(t *testing.T) {
	success := 1
	allowBack := false
	dialogue, err := ActionDialogueToPayload(content.ActionDialogueDefinition{
		ID: "healer", SpeakerName: "Healer",
		Pages: []content.ActionDialoguePageDefinition{
			{
				Text: "Choose.",
				Choices: []content.ActionDialogueChoiceDefinition{
					{
						ChoiceID: "heal", Label: "Heal",
						Action: &content.ActionDialogueActionDefinition{
							ActionID: content.NPCActionIDHeal, SuccessPageIndex: &success,
						},
					},
					{
						ChoiceID: "navigate", Label: "Next",
						Navigation: &content.ActionDialogueNavigationDefinition{NextPageIndex: 1},
					},
					{ChoiceID: "close", Label: "Close", ClosesConversation: true},
				},
			},
			{Text: "Done.", AllowBack: &allowBack},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if dialogue.ActionDialogueID != "healer" || len(dialogue.Pages) != 2 ||
		dialogue.Pages[1].AllowBack == nil || *dialogue.Pages[1].AllowBack {
		t.Fatalf("unexpected action dialogue payload: %+v", dialogue)
	}
	action := dialogue.Pages[0].Choices[0]
	if action.Action == nil || action.Action.ActionID != content.NPCActionIDHeal ||
		action.NextPageIndex == nil || *action.NextPageIndex != 1 || action.ClosesConversation {
		t.Fatalf("unexpected action payload: %+v", action)
	}
	navigation := dialogue.Pages[0].Choices[1]
	if navigation.Action != nil || navigation.NextPageIndex == nil || *navigation.NextPageIndex != 1 ||
		navigation.ClosesConversation {
		t.Fatalf("unexpected navigation payload: %+v", navigation)
	}
	closeChoice := dialogue.Pages[0].Choices[2]
	if closeChoice.Action != nil || closeChoice.NextPageIndex != nil || !closeChoice.ClosesConversation {
		t.Fatalf("unexpected close payload: %+v", closeChoice)
	}
}
