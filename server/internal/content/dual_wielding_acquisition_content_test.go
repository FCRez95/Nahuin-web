package content

import (
	"reflect"
	"strings"
	"testing"
)

func TestDefaultRegistryContainsCanonicalDualWieldingAcquisition(t *testing.T) {
	registry := mustDefaultRegistry(t)

	coin, ok := registry.Items().Get(ItemIDDualCoin)
	if !ok || coin.Name != "Dual Coin" || coin.Description != "Mysterious coin" ||
		coin.ItemKind != ItemKindIngredient || coin.Equipment != nil || coin.Consumable != nil {
		t.Fatalf("unexpected Dual Coin: %+v", coin)
	}
	brotherQuest, ok := registry.Quests().Get(QuestIDRookGuardBrothersErrand)
	if !ok || brotherQuest.Title != "Brother's Errand" ||
		brotherQuest.QuestGiverID != NPCIDRookGuardDualWieldingInstructorBrother ||
		brotherQuest.RewardExperience != 25 ||
		!reflect.DeepEqual(brotherQuest.RewardItems, []QuestItemRewardDefinition{{
			ItemID: ItemIDDualCoin, Quantity: 1,
		}}) {
		t.Fatalf("unexpected brother quest: %+v", brotherQuest)
	}
	if got := []string{
		brotherQuest.Requirements[0].RequirementID,
		brotherQuest.Requirements[1].RequirementID,
	}; !reflect.DeepEqual(got, []string{
		QuestRequirementIDSpeakWithCrysForInstructorBrother,
		QuestRequirementIDReturnToInstructorBrother,
	}) {
		t.Fatalf("unexpected brother objectives: %+v", brotherQuest.Requirements)
	}

	initiation, ok := registry.Quests().Get(QuestIDRookGuardDualWieldingInitiation)
	if !ok || initiation.Title != "Dual Wielding Initiation" ||
		initiation.QuestGiverID != NPCIDRookGuardDualWieldingInstructor ||
		initiation.RewardExperience != 25 ||
		initiation.RewardLearnedSkill != SkillIDDualWielding ||
		!reflect.DeepEqual(initiation.RevealItemRequirements, []QuestRevealItemRequirementDefinition{{
			ItemID: ItemIDDualCoin, RequiredQuantity: 1, ConsumeOnAcceptance: true,
		}}) {
		t.Fatalf("unexpected Dual Wielding lesson: %+v", initiation)
	}
	if got := []string{
		initiation.Requirements[0].RequirementID,
		initiation.Requirements[1].RequirementID,
	}; !reflect.DeepEqual(got, []string{
		QuestRequirementIDSpeakWithMeleeForDualWielding,
		QuestRequirementIDReturnToDualWieldingInstructor,
	}) {
		t.Fatalf("unexpected Dual Wielding objectives: %+v", initiation.Requirements)
	}

	for _, test := range []struct {
		npcID, name, groupID string
	}{
		{
			NPCIDRookGuardDualWieldingInstructorBrother,
			"Dual Wielding Instructor's Brother",
			DialogueGroupIDRookGuardDualWieldingInstructorBrother,
		},
		{
			NPCIDRookGuardDualWieldingInstructor,
			"Dual Wielding Instructor",
			DialogueGroupIDRookGuardDualWieldingInstructor,
		},
	} {
		npc, found := registry.NPCs().Get(test.npcID)
		if !found || npc.Name != test.name || npc.BodyRadius != .35 ||
			npc.InteractionDistance != 1 || npc.VisualID != test.npcID ||
			npc.InteractionType != NPCInteractionTypeQuestDialogue ||
			npc.InteractionContentID != test.groupID {
			t.Fatalf("unexpected acquisition NPC %q: %+v", test.npcID, npc)
		}
	}

	brotherGroup, _ := registry.Dialogues().Group(DialogueGroupIDRookGuardDualWieldingInstructorBrother)
	if brotherGroup.UnavailableDialogueID != "" || len(brotherGroup.LessonSetIDs) != 1 {
		t.Fatalf("unexpected brother group: %+v", brotherGroup)
	}
	instructorGroup, _ := registry.Dialogues().Group(DialogueGroupIDRookGuardDualWieldingInstructor)
	if instructorGroup.UnavailableDialogueID != DialogueIDRookGuardDualWieldingUnavailable ||
		!reflect.DeepEqual(instructorGroup.LessonSetIDs, []string{DialogueSetIDRookGuardDualWieldingInstructor}) {
		t.Fatalf("unexpected hidden group: %+v", instructorGroup)
	}
	unavailable, _ := registry.Dialogues().Get(DialogueIDRookGuardDualWieldingUnavailable)
	if unavailable.SpeakerName != "Dual Wielding Instructor" ||
		len(unavailable.Pages) != 1 ||
		unavailable.Pages[0].Text != "I have nothing to say to you." ||
		unavailable.Pages[0].AllowBack != nil ||
		unavailable.Pages[0].TaskStatus != nil ||
		len(unavailable.Pages[0].Choices) != 0 {
		t.Fatalf("unexpected unavailable dialogue: %+v", unavailable)
	}
}

func TestQuestRevealAndRewardDefinitionsAreValidatedAndDetached(t *testing.T) {
	base := validQuest("quest", "giver")
	base.RevealItemRequirements = []QuestRevealItemRequirementDefinition{{
		ItemID: "key", RequiredQuantity: 1, ConsumeOnAcceptance: true,
	}}
	base.RewardItems = []QuestItemRewardDefinition{{ItemID: "reward", Quantity: 2}}

	registry, err := NewQuestRegistry([]QuestDefinition{base})
	if err != nil {
		t.Fatal(err)
	}
	base.RevealItemRequirements[0].RequiredQuantity = 99
	base.RewardItems[0].Quantity = 99
	got, _ := registry.Get("quest")
	if got.RevealItemRequirements[0].RequiredQuantity != 1 || got.RewardItems[0].Quantity != 2 {
		t.Fatalf("registry retained input aliases: %+v", got)
	}
	got.RevealItemRequirements[0].RequiredQuantity = 77
	got.RewardItems[0].Quantity = 77
	again, _ := registry.Get("quest")
	if again.RevealItemRequirements[0].RequiredQuantity != 1 || again.RewardItems[0].Quantity != 2 {
		t.Fatalf("registry getter leaked aliases: %+v", again)
	}

	tests := []struct {
		name   string
		mutate func(*QuestDefinition)
		want   string
	}{
		{
			name: "non-positive reveal quantity",
			mutate: func(quest *QuestDefinition) {
				quest.RevealItemRequirements[0].RequiredQuantity = 0
			},
			want: "non-positive required quantity",
		},
		{
			name: "duplicate reveal item",
			mutate: func(quest *QuestDefinition) {
				quest.RevealItemRequirements = append(
					quest.RevealItemRequirements,
					quest.RevealItemRequirements[0],
				)
			},
			want: "duplicate reveal item",
		},
		{
			name: "non-positive reward quantity",
			mutate: func(quest *QuestDefinition) {
				quest.RewardItems[0].Quantity = -1
			},
			want: "non-positive quantity",
		},
		{
			name: "duplicate reward item",
			mutate: func(quest *QuestDefinition) {
				quest.RewardItems = append(quest.RewardItems, quest.RewardItems[0])
			},
			want: "duplicate reward item",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition := copyQuestDefinition(again)
			test.mutate(&definition)
			if _, err := NewQuestRegistry([]QuestDefinition{definition}); err == nil ||
				!strings.Contains(err.Error(), test.want) {
				t.Fatalf("NewQuestRegistry error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestRegistryRejectsInvalidRevealGatedDialogueGraphs(t *testing.T) {
	build := func() contentDefinitions {
		return mergeContentDefinitions(
			itemContent(),
			gatewayCrystalContent(),
			informationContent(),
			instructorContent(),
			dualWieldingAcquisitionContent(),
		)
	}
	tests := []struct {
		name   string
		mutate func(*contentDefinitions)
		want   string
	}{
		{
			name: "orphaned gated quest",
			mutate: func(definitions *contentDefinitions) {
				definitions.dialogueSets = removeDialogueSet(
					definitions.dialogueSets,
					DialogueSetIDRookGuardDualWieldingInstructor,
				)
				definitions.dialogueGroups = removeDialogueGroup(
					definitions.dialogueGroups,
					DialogueGroupIDRookGuardDualWieldingInstructor,
				)
			},
			want: "must have exactly one dialogue set",
		},
		{
			name: "duplicate gated quest set",
			mutate: func(definitions *contentDefinitions) {
				for _, set := range definitions.dialogueSets {
					if set.ID == DialogueSetIDRookGuardDualWieldingInstructor {
						set.ID += "_duplicate"
						definitions.dialogueSets = append(definitions.dialogueSets, set)
						return
					}
				}
			},
			want: "must have exactly one dialogue set",
		},
		{
			name: "ungrouped gated set",
			mutate: func(definitions *contentDefinitions) {
				definitions.dialogueGroups = removeDialogueGroup(
					definitions.dialogueGroups,
					DialogueGroupIDRookGuardDualWieldingInstructor,
				)
			},
			want: "must belong to exactly one group",
		},
		{
			name: "missing unavailable dialogue",
			mutate: func(definitions *contentDefinitions) {
				group := findDialogueGroup(definitions, DialogueGroupIDRookGuardDualWieldingInstructor)
				group.UnavailableDialogueID = ""
			},
			want: "must define an unavailable dialogue",
		},
		{
			name: "aliased unavailable dialogue",
			mutate: func(definitions *contentDefinitions) {
				group := findDialogueGroup(definitions, DialogueGroupIDRookGuardDualWieldingInstructor)
				group.UnavailableDialogueID = group.OfferDialogueID
			},
			want: "aliases an ordinary dialogue",
		},
		{
			name: "non-gated unavailable dialogue",
			mutate: func(definitions *contentDefinitions) {
				group := findDialogueGroup(definitions, DialogueGroupIDRookGuardDualWieldingInstructorBrother)
				group.UnavailableDialogueID = DialogueIDRookGuardDualWieldingUnavailable
			},
			want: "non-gated dialogue group",
		},
		{
			name: "unavailable dialogue with Back configuration",
			mutate: func(definitions *contentDefinitions) {
				dialogue := findDialogue(definitions, DialogueIDRookGuardDualWieldingUnavailable)
				value := false
				dialogue.Pages[0].AllowBack = &value
			},
			want: "one inert page",
		},
		{
			name: "unavailable dialogue with placeholder",
			mutate: func(definitions *contentDefinitions) {
				dialogue := findDialogue(definitions, DialogueIDRookGuardDualWieldingUnavailable)
				dialogue.Pages[0].Text = "No " + questTitleMarker
			},
			want: "one inert page",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definitions := build()
			test.mutate(&definitions)
			_, err := NewRegistry(
				definitions.items,
				definitions.quests,
				definitions.npcs,
				definitions.dialogues,
				definitions.dialogueSets,
				definitions.dialogueGroups,
				definitions.informationDialogues,
				definitions.actionDialogues,
				definitions.merchants,
			)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("NewRegistry error = %v, want %q", err, test.want)
			}
		})
	}
}

func removeDialogueSet(definitions []DialogueSetDefinition, id string) []DialogueSetDefinition {
	result := definitions[:0]
	for _, definition := range definitions {
		if definition.ID != id {
			result = append(result, definition)
		}
	}
	return result
}

func removeDialogueGroup(definitions []QuestDialogueGroupDefinition, id string) []QuestDialogueGroupDefinition {
	result := definitions[:0]
	for _, definition := range definitions {
		if definition.ID != id {
			result = append(result, definition)
		}
	}
	return result
}

func findDialogueGroup(definitions *contentDefinitions, id string) *QuestDialogueGroupDefinition {
	for index := range definitions.dialogueGroups {
		if definitions.dialogueGroups[index].ID == id {
			return &definitions.dialogueGroups[index]
		}
	}
	return nil
}

func findDialogue(definitions *contentDefinitions, id string) *DialogueDefinition {
	for index := range definitions.dialogues {
		if definitions.dialogues[index].ID == id {
			return &definitions.dialogues[index]
		}
	}
	return nil
}
