package content

import (
	"reflect"
	"strings"
	"testing"
)

func TestMergeContentDefinitionsPreservesEveryFieldAndSourceOrder(t *testing.T) {
	first := contentDefinitions{
		items:                []ItemDefinition{{ItemID: "item_first"}},
		quests:               []QuestDefinition{{QuestID: "quest_first"}},
		npcs:                 []NPCDefinition{{NPCID: "npc_first"}},
		dialogues:            []DialogueDefinition{{ID: "dialogue_first"}},
		dialogueSets:         []DialogueSetDefinition{{ID: "set_first"}},
		dialogueGroups:       []QuestDialogueGroupDefinition{{ID: "group_first"}},
		informationDialogues: []InformationDialogueDefinition{{ID: "information_first"}},
		actionDialogues:      []ActionDialogueDefinition{{ID: "action_first"}},
		merchants:            []MerchantDefinition{{ID: "merchant_first"}},
	}
	second := contentDefinitions{
		items:                []ItemDefinition{{ItemID: "item_second"}},
		quests:               []QuestDefinition{{QuestID: "quest_second"}},
		npcs:                 []NPCDefinition{{NPCID: "npc_second"}},
		dialogues:            []DialogueDefinition{{ID: "dialogue_second"}},
		dialogueSets:         []DialogueSetDefinition{{ID: "set_second"}},
		dialogueGroups:       []QuestDialogueGroupDefinition{{ID: "group_second"}},
		informationDialogues: []InformationDialogueDefinition{{ID: "information_second"}},
		actionDialogues:      []ActionDialogueDefinition{{ID: "action_second"}},
		merchants:            []MerchantDefinition{{ID: "merchant_second"}},
	}

	merged := mergeContentDefinitions(first, second)

	if got, want := itemIDs(merged.items), []string{"item_first", "item_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged item order = %v, want %v", got, want)
	}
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
	if got, want := actionDialogueIDs(merged.actionDialogues), []string{"action_first", "action_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged action dialogue order = %v, want %v", got, want)
	}
	if got, want := merchantIDs(merged.merchants), []string{"merchant_first", "merchant_second"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("merged merchant order = %v, want %v", got, want)
	}

	if len(first.items) != 1 || first.items[0].ItemID != "item_first" ||
		len(first.quests) != 1 || first.quests[0].QuestID != "quest_first" ||
		len(first.npcs) != 1 || first.npcs[0].NPCID != "npc_first" ||
		len(first.dialogues) != 1 || first.dialogues[0].ID != "dialogue_first" ||
		len(first.dialogueSets) != 1 || first.dialogueSets[0].ID != "set_first" ||
		len(first.dialogueGroups) != 1 || first.dialogueGroups[0].ID != "group_first" ||
		len(first.informationDialogues) != 1 || first.informationDialogues[0].ID != "information_first" ||
		len(first.actionDialogues) != 1 || first.actionDialogues[0].ID != "action_first" ||
		len(first.merchants) != 1 || first.merchants[0].ID != "merchant_first" {
		t.Fatal("merge changed the first source")
	}
	if len(second.items) != 1 || second.items[0].ItemID != "item_second" ||
		len(second.quests) != 1 || second.quests[0].QuestID != "quest_second" ||
		len(second.npcs) != 1 || second.npcs[0].NPCID != "npc_second" ||
		len(second.dialogues) != 1 || second.dialogues[0].ID != "dialogue_second" ||
		len(second.dialogueSets) != 1 || second.dialogueSets[0].ID != "set_second" ||
		len(second.dialogueGroups) != 1 || second.dialogueGroups[0].ID != "group_second" ||
		len(second.informationDialogues) != 1 || second.informationDialogues[0].ID != "information_second" ||
		len(second.actionDialogues) != 1 || second.actionDialogues[0].ID != "action_second" ||
		len(second.merchants) != 1 || second.merchants[0].ID != "merchant_second" {
		t.Fatal("merge changed the second source")
	}
}

func TestProductionContentSourcesHaveExactMembershipAndCompose(t *testing.T) {
	tests := []struct {
		name        string
		definitions contentDefinitions
		counts      [9]int
	}{
		{
			name:        "items",
			definitions: itemContent(),
			counts:      [9]int{13, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:        "gateway crystal",
			definitions: gatewayCrystalContent(),
			counts:      [9]int{0, 1, 1, 4, 1, 1, 0, 0, 0},
		},
		{
			name:        "information",
			definitions: informationContent(),
			counts:      [9]int{0, 0, 1, 0, 0, 0, 1, 0, 0},
		},
		{
			name:        "instructors",
			definitions: instructorContent(),
			counts:      [9]int{0, 8, 4, 31, 8, 4, 0, 0, 0},
		},
		{
			name:        "dual wielding acquisition",
			definitions: dualWieldingAcquisitionContent(),
			counts:      [9]int{0, 2, 2, 9, 2, 2, 0, 0, 0},
		},
		{
			name:        "actions",
			definitions: actionContent(),
			counts:      [9]int{0, 0, 1, 0, 0, 0, 0, 1, 0},
		},
		{
			name:        "merchants",
			definitions: merchantContent(),
			counts:      [9]int{0, 0, 1, 0, 0, 0, 0, 0, 1},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := [9]int{
				len(test.definitions.items),
				len(test.definitions.quests),
				len(test.definitions.npcs),
				len(test.definitions.dialogues),
				len(test.definitions.dialogueSets),
				len(test.definitions.dialogueGroups),
				len(test.definitions.informationDialogues),
				len(test.definitions.actionDialogues),
				len(test.definitions.merchants),
			}
			if got != test.counts {
				t.Fatalf("source counts = %v, want %v", got, test.counts)
			}
		})
	}

	items := tests[0].definitions
	if len(items.items) != 13 || items.items[0].ItemID != "cloth_hood" ||
		items.items[10].ItemID != "weak_health_potion" || items.items[11].ItemID != "redvein_root" ||
		items.items[12].ItemID != ItemIDDualCoin {
		t.Fatalf("unexpected item membership: %+v", items.items)
	}

	gateway := tests[1].definitions
	if gateway.quests[0].QuestID != QuestIDRookGuardFirstStepsBeyondStone ||
		gateway.npcs[0].NPCID != NPCIDRookGuardGatewayCrystal ||
		gateway.dialogueSets[0].ID != DialogueSetIDRookGuardGatewayCrystal ||
		gateway.dialogueGroups[0].ID != DialogueSetIDRookGuardGatewayCrystal {
		t.Fatalf("unexpected Gateway Crystal membership: %+v", gateway)
	}
	for _, npc := range gateway.npcs {
		if npc.NPCID == NPCIDRookGuardCrys {
			t.Fatal("Gateway Crystal content must not own Crys")
		}
	}
	if len(gateway.informationDialogues) != 0 {
		t.Fatal("Gateway Crystal content must not own information dialogues")
	}

	information := tests[2].definitions
	if information.npcs[0].NPCID != NPCIDRookGuardCrys ||
		information.informationDialogues[0].ID != InformationDialogueIDRookGuardCrys {
		t.Fatalf("unexpected information membership: %+v", information)
	}
	if len(information.quests) != 0 || len(information.dialogues) != 0 ||
		len(information.dialogueSets) != 0 || len(information.dialogueGroups) != 0 {
		t.Fatal("information content must not own quest dialogue content")
	}

	instructors := tests[3].definitions
	if instructors.quests[0].QuestID != QuestIDRookGuardAxeFightingInitiation ||
		instructors.npcs[0].NPCID != NPCIDRookGuardMeleeWeaponsInstructor ||
		instructors.dialogueGroups[0].ID != DialogueGroupIDRookGuardMeleeWeaponsInstructor {
		t.Fatalf("unexpected instructor membership: %+v", instructors)
	}

	acquisition := tests[4].definitions
	if acquisition.quests[0].QuestID != QuestIDRookGuardBrothersErrand ||
		acquisition.quests[1].QuestID != QuestIDRookGuardDualWieldingInitiation ||
		acquisition.npcs[0].NPCID != NPCIDRookGuardDualWieldingInstructorBrother ||
		acquisition.npcs[1].NPCID != NPCIDRookGuardDualWieldingInstructor {
		t.Fatalf("unexpected Dual Wielding acquisition membership: %+v", acquisition)
	}

	actions := tests[5].definitions
	if actions.npcs[0].NPCID != NPCIDRookGuardHealer ||
		actions.actionDialogues[0].ID != ActionDialogueIDRookGuardHealer {
		t.Fatalf("unexpected action membership: %+v", actions)
	}
	merchants := tests[6].definitions
	if merchants.npcs[0].NPCID != NPCIDRookGuardShopKeeper ||
		merchants.merchants[0].ID != MerchantIDRookGuardShopKeeper {
		t.Fatalf("unexpected merchant membership: %+v", merchants)
	}

	definitions := mergeContentDefinitions(items, gateway, information, instructors, acquisition, actions, merchants)
	registry, err := NewRegistry(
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
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Items().All()) != 13 || len(registry.Quests().All()) != 11 || len(registry.NPCs().All()) != 10 ||
		len(registry.Dialogues().All()) != 44 || len(registry.Dialogues().Sets()) != 11 ||
		len(registry.Dialogues().Groups()) != 7 || len(registry.InformationDialogues().All()) != 1 ||
		len(registry.ActionDialogues().All()) != 1 || len(registry.Merchants().All()) != 1 {
		t.Fatalf(
			"unexpected composed catalog: items=%d quests=%d NPCs=%d dialogues=%d sets=%d groups=%d information=%d actions=%d merchants=%d",
			len(registry.Items().All()),
			len(registry.Quests().All()),
			len(registry.NPCs().All()),
			len(registry.Dialogues().All()),
			len(registry.Dialogues().Sets()),
			len(registry.Dialogues().Groups()),
			len(registry.InformationDialogues().All()),
			len(registry.ActionDialogues().All()),
			len(registry.Merchants().All()),
		)
	}
	crys, ok := registry.InformationDialogues().Get(InformationDialogueIDRookGuardCrys)
	if !ok {
		t.Fatal("composed registry is missing Crys information")
	}
	wantTopicIDs := []string{
		"rookguard_gateway_crystal",
		"people_and_services",
		"hunting_areas",
		"skills",
		"shops_and_equipment",
		"learning_skills",
		"melee_weapons_instructor",
		"ranged_weapons_instructor",
		"support_skills_instructor",
		"effective_combat_instructor",
	}
	if got := informationTopicIDs(crys.Topics); !reflect.DeepEqual(got, wantTopicIDs) {
		t.Fatalf("Crys topic order = %v, want %v", got, wantTopicIDs)
	}
}

func TestProductionContentSourcesReturnFreshNestedDefinitions(t *testing.T) {
	itemFirst := itemContent()
	itemFirst.items[0].Description = "mutated"
	itemFirst.items[0].Equipment.AllowedSlots[0] = EquipmentSlotMainHand
	itemSecond := itemContent()
	if itemSecond.items[0].Description == "mutated" ||
		itemSecond.items[0].Equipment.AllowedSlots[0] != EquipmentSlotHead {
		t.Fatal("item content leaked between source calls")
	}

	gatewayFirst := gatewayCrystalContent()
	gatewayFirst.quests[0].Requirements[0].TargetID = "mutated"
	gatewayFirst.dialogues[0].Pages[3].Choices[0].Action.QuestID = "mutated"
	gatewaySecond := gatewayCrystalContent()
	if gatewaySecond.quests[0].Requirements[0].TargetID != NPCIDRookGuardCrys {
		t.Fatal("Gateway quest requirements leaked between source calls")
	}
	if gatewaySecond.dialogues[0].Pages[3].Choices[0].Action.QuestID != QuestIDRookGuardFirstStepsBeyondStone {
		t.Fatal("Gateway dialogue actions leaked between source calls")
	}

	instructorFirst := instructorContent()
	instructorFirst.dialogueGroups[0].LessonSetIDs[0] = "mutated"
	instructorSecond := instructorContent()
	if instructorSecond.dialogueGroups[0].LessonSetIDs[0] != QuestIDRookGuardAxeFightingInitiation+"_dialogues" {
		t.Fatal("instructor dialogue groups leaked between source calls")
	}
	acquisitionFirst := dualWieldingAcquisitionContent()
	acquisitionFirst.quests[1].RevealItemRequirements[0].RequiredQuantity = 99
	acquisitionFirst.dialogueGroups[1].LessonSetIDs[0] = "mutated"
	acquisitionSecond := dualWieldingAcquisitionContent()
	if acquisitionSecond.quests[1].RevealItemRequirements[0].RequiredQuantity != 1 ||
		acquisitionSecond.dialogueGroups[1].LessonSetIDs[0] != DialogueSetIDRookGuardDualWieldingInstructor {
		t.Fatal("Dual Wielding acquisition content leaked between source calls")
	}

	informationFirst := informationContent()
	informationFirst.informationDialogues[0].Topics[0].Text = "mutated"
	informationSecond := informationContent()
	if informationSecond.informationDialogues[0].Topics[0].Text == "mutated" {
		t.Fatal("information topics leaked between source calls")
	}

	actionFirst := actionContent()
	actionFirst.actionDialogues[0].Pages[0].Choices[0].Action.ActionID = "mutated"
	*actionFirst.actionDialogues[0].Pages[0].Choices[0].Action.SuccessPageIndex = 0
	actionFirst.actionDialogues[0].Pages[0].Choices[1].ClosesConversation = false
	actionSecond := actionContent()
	if actionSecond.actionDialogues[0].Pages[0].Choices[0].Action.ActionID != NPCActionIDHeal ||
		*actionSecond.actionDialogues[0].Pages[0].Choices[0].Action.SuccessPageIndex != 1 ||
		!actionSecond.actionDialogues[0].Pages[0].Choices[1].ClosesConversation {
		t.Fatal("action dialogue content leaked between source calls")
	}
	merchantFirst := merchantContent()
	*merchantFirst.merchants[0].Items[0].PlayerBuyPrice = 99
	merchantFirst.merchants[0].Items[0].ItemID = "mutated"
	merchantSecond := merchantContent()
	if merchantSecond.merchants[0].Items[0].ItemID != "cloth_hood" ||
		*merchantSecond.merchants[0].Items[0].PlayerBuyPrice != 1 {
		t.Fatal("merchant content leaked between source calls")
	}
}

func TestContentSourceOrderDoesNotChangePublicRegistries(t *testing.T) {
	production := mustRegistryFromDefinitions(t, mergeContentDefinitions(
		itemContent(),
		gatewayCrystalContent(),
		informationContent(),
		instructorContent(),
		dualWieldingAcquisitionContent(),
		actionContent(),
		merchantContent(),
	))
	reversed := mustRegistryFromDefinitions(t, mergeContentDefinitions(
		actionContent(),
		merchantContent(),
		dualWieldingAcquisitionContent(),
		instructorContent(),
		informationContent(),
		gatewayCrystalContent(),
		itemContent(),
	))

	comparisons := []struct {
		name string
		got  any
		want any
	}{
		{name: "items", got: reversed.Items().All(), want: production.Items().All()},
		{name: "quests", got: reversed.Quests().All(), want: production.Quests().All()},
		{name: "NPCs", got: reversed.NPCs().All(), want: production.NPCs().All()},
		{name: "dialogues", got: reversed.Dialogues().All(), want: production.Dialogues().All()},
		{name: "dialogue sets", got: reversed.Dialogues().Sets(), want: production.Dialogues().Sets()},
		{name: "dialogue groups", got: reversed.Dialogues().Groups(), want: production.Dialogues().Groups()},
		{name: "information dialogues", got: reversed.InformationDialogues().All(), want: production.InformationDialogues().All()},
		{name: "action dialogues", got: reversed.ActionDialogues().All(), want: production.ActionDialogues().All()},
		{name: "merchants", got: reversed.Merchants().All(), want: production.Merchants().All()},
	}
	for _, comparison := range comparisons {
		t.Run(comparison.name, func(t *testing.T) {
			if !reflect.DeepEqual(comparison.got, comparison.want) {
				t.Fatalf("reversed source order changed %s:\ngot:  %+v\nwant: %+v", comparison.name, comparison.got, comparison.want)
			}
		})
	}
}

func TestContentCompositionRejectsMissingAndDuplicateSourceDefinitions(t *testing.T) {
	tests := []struct {
		name        string
		definitions func() contentDefinitions
		wantError   string
	}{
		{
			name:        "Gateway without Crys",
			definitions: gatewayCrystalContent,
			wantError:   "talk requirement",
		},
		{
			name: "Crys without information dialogue",
			definitions: func() contentDefinitions {
				definitions := mergeContentDefinitions(gatewayCrystalContent(), informationContent())
				definitions.informationDialogues = nil
				return definitions
			},
			wantError: "references missing information dialogue",
		},
		{
			name: "duplicate Gateway source",
			definitions: func() contentDefinitions {
				return mergeContentDefinitions(gatewayCrystalContent(), gatewayCrystalContent())
			},
			wantError: "duplicate quest ID",
		},
		{
			name: "duplicate information dialogue",
			definitions: func() contentDefinitions {
				definitions := mergeContentDefinitions(gatewayCrystalContent(), informationContent(), instructorContent())
				definitions.informationDialogues = append(definitions.informationDialogues, definitions.informationDialogues[0])
				return definitions
			},
			wantError: "duplicate information dialogue ID",
		},
		{
			name: "duplicate dialogue group",
			definitions: func() contentDefinitions {
				definitions := mergeContentDefinitions(gatewayCrystalContent(), informationContent(), instructorContent())
				definitions.dialogueGroups = append(definitions.dialogueGroups, definitions.dialogueGroups[0])
				return definitions
			},
			wantError: "duplicate dialogue group ID",
		},
		{
			name: "duplicate action dialogue",
			definitions: func() contentDefinitions {
				definitions := mergeContentDefinitions(gatewayCrystalContent(), informationContent(), instructorContent(), actionContent())
				definitions.actionDialogues = append(definitions.actionDialogues, definitions.actionDialogues[0])
				return definitions
			},
			wantError: "duplicate action dialogue ID",
		},
		{
			name: "duplicate merchant",
			definitions: func() contentDefinitions {
				definitions := mergeContentDefinitions(gatewayCrystalContent(), informationContent(), instructorContent(), actionContent(), merchantContent())
				definitions.merchants = append(definitions.merchants, definitions.merchants[0])
				return definitions
			},
			wantError: "duplicate merchant ID",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definitions := test.definitions()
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
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("NewRegistry error = %v, want substring %q", err, test.wantError)
			}
		})
	}
}

func mustRegistryFromDefinitions(t *testing.T, definitions contentDefinitions) *Registry {
	t.Helper()
	registry, err := NewRegistry(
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
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func itemIDs(definitions []ItemDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ItemID
	}
	return ids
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

func actionDialogueIDs(definitions []ActionDialogueDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}

func merchantIDs(definitions []MerchantDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ID
	}
	return ids
}

func informationTopicIDs(definitions []InformationDialogueTopicDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.TopicID
	}
	return ids
}
