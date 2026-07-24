package content

import (
	"reflect"
	"testing"
)

func TestMergeContentDefinitionsPreservesEveryFieldAndSourceOrder(t *testing.T) {
	first := contentDefinitions{
		quests:               []QuestDefinition{{QuestID: "quest_first"}},
		npcs:                 []NPCDefinition{{NPCID: "npc_first"}},
		dialogues:            []DialogueDefinition{{ID: "dialogue_first"}},
		dialogueSets:         []DialogueSetDefinition{{ID: "set_first"}},
		dialogueGroups:       []QuestDialogueGroupDefinition{{ID: "group_first"}},
		informationDialogues: []InformationDialogueDefinition{{ID: "information_first"}},
	}
	second := contentDefinitions{
		quests:               []QuestDefinition{{QuestID: "quest_second"}},
		npcs:                 []NPCDefinition{{NPCID: "npc_second"}},
		dialogues:            []DialogueDefinition{{ID: "dialogue_second"}},
		dialogueSets:         []DialogueSetDefinition{{ID: "set_second"}},
		dialogueGroups:       []QuestDialogueGroupDefinition{{ID: "group_second"}},
		informationDialogues: []InformationDialogueDefinition{{ID: "information_second"}},
	}

	merged := mergeContentDefinitions(first, second)

	if got, want := questIDs(merged.quests), []string{"quest_first", "quest_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged quest order = %v, want %v", got, want)
	}
	if got, want := npcIDs(merged.npcs), []string{"npc_first", "npc_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged NPC order = %v, want %v", got, want)
	}
	if got, want := dialogueIDs(merged.dialogues), []string{"dialogue_first", "dialogue_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged dialogue order = %v, want %v", got, want)
	}
	if got, want := dialogueSetIDs(merged.dialogueSets), []string{"set_first", "set_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged dialogue set order = %v, want %v", got, want)
	}
	if got, want := dialogueGroupIDs(merged.dialogueGroups), []string{"group_first", "group_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged dialogue group order = %v, want %v", got, want)
	}
	if got, want := informationDialogueIDs(merged.informationDialogues), []string{"information_first", "information_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged information dialogue order = %v, want %v", got, want)
	}

	if len(first.quests) != 1 || first.quests[0].QuestID != "quest_first" ||
		len(first.npcs) != 1 || first.npcs[0].NPCID != "npc_first" ||
		len(first.dialogues) != 1 || first.dialogues[0].ID != "dialogue_first" ||
		len(first.dialogueSets) != 1 || first.dialogueSets[0].ID != "set_first" ||
		len(first.dialogueGroups) != 1 || first.dialogueGroups[0].ID != "group_first" ||
		len(first.informationDialogues) != 1 || first.informationDialogues[0].ID != "information_first" {
		t.Fatal("merge changed the first source")
	}
	if len(second.quests) != 1 || second.quests[0].QuestID != "quest_second" ||
		len(second.npcs) != 1 || second.npcs[0].NPCID != "npc_second" ||
		len(second.dialogues) != 1 || second.dialogues[0].ID != "dialogue_second" ||
		len(second.dialogueSets) != 1 || second.dialogueSets[0].ID != "set_second" ||
		len(second.dialogueGroups) != 1 || second.dialogueGroups[0].ID != "group_second" ||
		len(second.informationDialogues) != 1 || second.informationDialogues[0].ID != "information_second" {
		t.Fatal("merge changed the second source")
	}
}

func questIDs(definitions []QuestDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.QuestID
	}
	return ids
}

func npcIDs(definitions []NPCDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.NPCID
	}
	return ids
}

func dialogueIDs(definitions []DialogueDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}

func dialogueSetIDs(definitions []DialogueSetDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}

func dialogueGroupIDs(definitions []QuestDialogueGroupDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}

func informationDialogueIDs(definitions []InformationDialogueDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}
