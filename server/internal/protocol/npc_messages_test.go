package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"nahuin/server/internal/content"
)

func TestNPCInteractionPayloadIsDiscriminated(t *testing.T) {
	dialogue := ResolvedDialoguePayload{DialogueID: "dialogue", SpeakerName: "NPC", Pages: []DialoguePagePayload{{Text: "Hello"}}}
	questMessage, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{NPCID: "npc"}, NPCInteractionPayload{Type: content.NPCInteractionTypeQuestDialogue, Dialogue: &dialogue})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(questMessage)
	if !strings.Contains(string(encoded), `"type":"quest_dialogue"`) || strings.Contains(string(encoded), `"information":`) {
		t.Fatalf("unexpected quest interaction JSON: %s", encoded)
	}
	information := InformationDialoguePayload{InformationID: "information", Title: "Title", Introduction: "Intro", Topics: []InformationDialogueTopicPayload{{TopicID: "one", Label: "One", Text: "Text"}}}
	infoMessage, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{NPCID: "npc"}, NPCInteractionPayload{Type: content.NPCInteractionTypeInformationDialogue, Information: &information})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ = json.Marshal(infoMessage)
	if !strings.Contains(string(encoded), `"type":"information_dialogue"`) || strings.Contains(string(encoded), `"dialogue":`) {
		t.Fatalf("unexpected information interaction JSON: %s", encoded)
	}
	if _, err := BuildNPCInteractionStartedMessage("request", NPCSnapshot{}, NPCInteractionPayload{Type: content.NPCInteractionTypeQuestDialogue, Dialogue: &dialogue, Information: &information}); err == nil {
		t.Fatal("mixed interaction payload must fail")
	}
}
