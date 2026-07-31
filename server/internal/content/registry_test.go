package content

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestRegistriesReturnDeterministicDeepDefensiveCopies(t *testing.T) {
	questRegistry, err := NewQuestRegistry([]QuestDefinition{
		validQuest("quest_z", "npc_z"),
		validQuest("quest_a", "npc_a"),
		validQuest("quest_m", "npc_a"),
	})
	if err != nil {
		t.Fatal(err)
	}
	all := questRegistry.All()
	if got := []string{all[0].QuestID, all[1].QuestID, all[2].QuestID}; !reflect.DeepEqual(got, []string{"quest_a", "quest_m", "quest_z"}) {
		t.Fatalf("quest order is not deterministic: %v", got)
	}
	forGiver := questRegistry.ForGiver("npc_a")
	if got := []string{forGiver[0].QuestID, forGiver[1].QuestID}; !reflect.DeepEqual(got, []string{"quest_a", "quest_m"}) {
		t.Fatalf("giver order is not deterministic: %v", got)
	}
	all[0].Requirements[0].Text = "mutated"
	all[0].AcceptanceItemIDs = append(all[0].AcceptanceItemIDs, "mutated")
	again, _ := questRegistry.Get("quest_a")
	if again.Requirements[0].Text == "mutated" || len(again.AcceptanceItemIDs) != 0 {
		t.Fatal("quest definition slices were not defensively copied")
	}

	registry := mustSyntheticRegistry(t)
	dialogue, _ := registry.Dialogues().Get(DialogueIDRookGuardGatewayOffer)
	dialogue.Pages[0].Text = "mutated page"
	*dialogue.Pages[3].AllowBack = true
	dialogue.Pages[3].TaskStatus.Title = "mutated task"
	dialogue.Pages[3].Choices[0].ChoiceID = "mutated choice"
	dialogue.Pages[3].Choices[0].Action.QuestID = "mutated quest"
	*dialogue.Pages[3].Choices[0].Action.SuccessPageIndex = 0
	againDialogue, _ := registry.Dialogues().Get(DialogueIDRookGuardGatewayOffer)
	if againDialogue.Pages[0].Text == "mutated page" || againDialogue.Pages[3].AllowBack == nil || *againDialogue.Pages[3].AllowBack || againDialogue.Pages[3].TaskStatus.Title == "mutated task" || againDialogue.Pages[3].Choices[0].ChoiceID == "mutated choice" || againDialogue.Pages[3].Choices[0].Action.QuestID == "mutated quest" {
		t.Fatal("dialogue lookup leaked nested registry state")
	}
	information, _ := registry.InformationDialogues().Get(InformationDialogueIDRookGuardCrys)
	information.Topics[0].Text = "mutated information"
	againInformation, _ := registry.InformationDialogues().Get(InformationDialogueIDRookGuardCrys)
	if againInformation.Topics[0].Text == "mutated information" {
		t.Fatal("information dialogue lookup leaked nested registry state")
	}
	merchant, _ := registry.Merchants().Get(MerchantIDRookGuardShopKeeper)
	merchant.Items[0].ItemID = "mutated"
	*merchant.Items[0].PlayerBuyPrice = 99
	*merchant.Items[0].PlayerSellPrice = 99
	againMerchant, _ := registry.Merchants().Get(MerchantIDRookGuardShopKeeper)
	if againMerchant.Items[0].ItemID == "mutated" || *againMerchant.Items[0].PlayerBuyPrice == 99 ||
		*againMerchant.Items[0].PlayerSellPrice == 99 {
		t.Fatal("merchant lookup leaked nested registry state")
	}
	group, _ := registry.Dialogues().Group(DialogueSetIDRookGuardGatewayCrystal)
	group.LessonSetIDs[0] = "mutated"
	againGroup, _ := registry.Dialogues().Group(DialogueSetIDRookGuardGatewayCrystal)
	if againGroup.LessonSetIDs[0] == "mutated" {
		t.Fatal("dialogue group lookup leaked lesson slice state")
	}
	dialogueInputs := registry.Dialogues().All()
	setInputs := registry.Dialogues().Sets()
	groupInputs := registry.Dialogues().Groups()
	rebuilt, err := NewDialogueRegistry(dialogueInputs, setInputs, groupInputs)
	if err != nil {
		t.Fatal(err)
	}
	for index := range dialogueInputs {
		if dialogueInputs[index].ID == againGroup.OfferDialogueID {
			*dialogueInputs[index].Pages[3].Choices[0].Action.SuccessPageIndex = 77
		}
	}
	for index := range groupInputs {
		if groupInputs[index].ID == againGroup.ID {
			groupInputs[index].LessonSetIDs[0] = "mutated_after_construction"
		}
	}
	rebuiltOffer, _ := rebuilt.Get(againGroup.OfferDialogueID)
	rebuiltGroup, _ := rebuilt.Group(againGroup.ID)
	if *rebuiltOffer.Pages[3].Choices[0].Action.SuccessPageIndex == 77 ||
		rebuiltGroup.LessonSetIDs[0] == "mutated_after_construction" {
		t.Fatal("dialogue registry retained caller-owned nested pointers or slices")
	}

	resolved, err := registry.Dialogues().Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantActive, map[string]string{"currentObjective": "First"})
	if err != nil {
		t.Fatal(err)
	}
	resolved.Pages[0].Text = "mutated resolution"
	resolvedAgain, err := registry.Dialogues().Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantActive, map[string]string{"currentObjective": "Second"})
	if err != nil || resolvedAgain.Pages[0].Text != "Your current objective: Second" {
		t.Fatalf("resolved dialogue mutated registry state: %+v err=%v", resolvedAgain, err)
	}
}

func TestQuestRegistryValidatesActionRequirementsAndRewards(t *testing.T) {
	validWeaponLesson := QuestDefinition{
		QuestID: "weapon_lesson", Title: "Weapon", Description: "Train.", QuestGiverID: "giver",
		Requirements: []QuestRequirementDefinition{
			{RequirementID: "hits", Type: QuestRequirementTypeWeaponHits, RequiredSkillID: SkillIDAxeFighting, RequiredCount: 20, Text: "Hit."},
			{RequirementID: "kills", Type: QuestRequirementTypeMonsterKills, RequiredSkillID: SkillIDAxeFighting, RequiredCount: 5, Text: "Kill."},
			{RequirementID: "return", Type: QuestRequirementTypeReturnToQuestGiver, TargetID: "giver", RequiredCount: 1, Text: "Return."},
		},
		AcceptanceItemIDs:  []string{"training_axe"},
		RewardExperience:   25,
		RewardLearnedSkill: SkillIDAxeFighting,
	}
	if _, err := NewQuestRegistry([]QuestDefinition{validWeaponLesson}); err != nil {
		t.Fatalf("valid weapon lesson failed: %v", err)
	}

	tests := map[string]func(*QuestDefinition){
		"duplicate acceptance item": func(value *QuestDefinition) {
			value.AcceptanceItemIDs = []string{"training_axe", "training_axe"}
		},
		"invalid learned skill": func(value *QuestDefinition) {
			value.RewardLearnedSkill = "unknown"
		},
		"weapon without skill": func(value *QuestDefinition) {
			value.Requirements[0].RequiredSkillID = ""
		},
		"weapon with non-weapon skill": func(value *QuestDefinition) {
			value.Requirements[0].RequiredSkillID = SkillIDRunning
		},
		"weapon with target": func(value *QuestDefinition) {
			value.Requirements[0].TargetID = "monster"
		},
		"talk with skill": func(value *QuestDefinition) {
			value.Requirements[0] = QuestRequirementDefinition{RequirementID: "hits", Type: QuestRequirementTypeTalkToNPC, TargetID: "guide", RequiredSkillID: SkillIDAxeFighting, RequiredCount: 1, Text: "Talk."}
		},
		"distance with qualifier": func(value *QuestDefinition) {
			value.Requirements[0] = QuestRequirementDefinition{RequirementID: "hits", Type: QuestRequirementTypeDistanceTraveled, TargetID: "somewhere", RequiredCount: 20, Text: "Travel."}
		},
		"learned skill without return": func(value *QuestDefinition) {
			value.Requirements = value.Requirements[:2]
		},
		"learned skill with non-final return": func(value *QuestDefinition) {
			value.Requirements[1], value.Requirements[2] = value.Requirements[2], value.Requirements[1]
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			definition := copyQuestDefinition(validWeaponLesson)
			mutate(&definition)
			if _, err := NewQuestRegistry([]QuestDefinition{definition}); err == nil {
				t.Fatal("expected invalid lesson to fail")
			}
		})
	}

	for _, requirementType := range []QuestRequirementType{
		QuestRequirementTypeDistanceTraveled,
		QuestRequirementTypeIncomingHits,
		QuestRequirementTypeSuccessfulBlocks,
		QuestRequirementTypeSuccessfulDodges,
	} {
		definition := QuestDefinition{
			QuestID: "lesson_" + string(requirementType), Title: "Lesson", Description: "Train.", QuestGiverID: "giver",
			Requirements: []QuestRequirementDefinition{
				{RequirementID: "action", Type: requirementType, RequiredCount: 1, Text: "Act."},
				{RequirementID: "return", Type: QuestRequirementTypeReturnToQuestGiver, TargetID: "giver", RequiredCount: 1, Text: "Return."},
			},
			RewardLearnedSkill: SkillIDRunning,
		}
		if _, err := NewQuestRegistry([]QuestDefinition{definition}); err != nil {
			t.Fatalf("valid %q lesson failed: %v", requirementType, err)
		}
	}
}

func TestQuestRegistryRejectsInvalidDefinitions(t *testing.T) {
	tests := map[string]func(*QuestDefinition){
		"empty quest ID":              func(value *QuestDefinition) { value.QuestID = "" },
		"whitespace quest ID":         func(value *QuestDefinition) { value.QuestID = " quest " },
		"empty title":                 func(value *QuestDefinition) { value.Title = "" },
		"empty description":           func(value *QuestDefinition) { value.Description = "" },
		"empty giver":                 func(value *QuestDefinition) { value.QuestGiverID = "" },
		"no requirements":             func(value *QuestDefinition) { value.Requirements = nil },
		"empty requirement ID":        func(value *QuestDefinition) { value.Requirements[0].RequirementID = "" },
		"duplicate requirement ID":    func(value *QuestDefinition) { value.Requirements = append(value.Requirements, value.Requirements[0]) },
		"invalid requirement type":    func(value *QuestDefinition) { value.Requirements[0].Type = "collect_everything" },
		"empty requirement target":    func(value *QuestDefinition) { value.Requirements[0].TargetID = "" },
		"non-positive required count": func(value *QuestDefinition) { value.Requirements[0].RequiredCount = 0 },
		"empty requirement text":      func(value *QuestDefinition) { value.Requirements[0].Text = "" },
		"negative XP":                 func(value *QuestDefinition) { value.RewardExperience = -1 },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			definition := validQuest("quest", "npc")
			mutate(&definition)
			if _, err := NewQuestRegistry([]QuestDefinition{definition}); err == nil {
				t.Fatal("expected construction to fail")
			}
		})
	}
	definition := validQuest("quest", "npc")
	if _, err := NewQuestRegistry([]QuestDefinition{definition, definition}); err == nil {
		t.Fatal("duplicate quest IDs must fail")
	}
}

func TestNPCRegistryRejectsInvalidDefinitions(t *testing.T) {
	tests := map[string]func(*NPCDefinition){
		"empty ID":                     func(value *NPCDefinition) { value.NPCID = "" },
		"empty name":                   func(value *NPCDefinition) { value.Name = "" },
		"zero body":                    func(value *NPCDefinition) { value.BodyRadius = 0 },
		"infinite body":                func(value *NPCDefinition) { value.BodyRadius = math.Inf(1) },
		"NaN interaction":              func(value *NPCDefinition) { value.InteractionDistance = math.NaN() },
		"empty visual":                 func(value *NPCDefinition) { value.VisualID = "" },
		"empty interaction type":       func(value *NPCDefinition) { value.InteractionType = "" },
		"unknown interaction type":     func(value *NPCDefinition) { value.InteractionType = "shop" },
		"empty interaction content ID": func(value *NPCDefinition) { value.InteractionContentID = "" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			definition := validNPC("npc", "set")
			mutate(&definition)
			if _, err := NewNPCRegistry([]NPCDefinition{definition}); err == nil {
				t.Fatal("expected construction to fail")
			}
		})
	}
	definition := validNPC("npc", "set")
	if _, err := NewNPCRegistry([]NPCDefinition{definition, definition}); err == nil {
		t.Fatal("duplicate NPC IDs must fail")
	}
}

func TestInformationDialogueRegistryValidatesAndCopiesTopics(t *testing.T) {
	definition := InformationDialogueDefinition{
		ID: "information_z", Title: "Title", Introduction: "Introduction",
		Topics: []InformationDialogueTopicDefinition{{TopicID: "one", Label: "One", Text: "Text"}},
	}
	registry, err := NewInformationDialogueRegistry([]InformationDialogueDefinition{
		definition,
		{ID: "information_a", Title: "Other", Introduction: "Other introduction", Topics: []InformationDialogueTopicDefinition{{TopicID: "two", Label: "Two", Text: "Other text"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if all := registry.All(); len(all) != 2 || all[0].ID != "information_a" || all[1].ID != "information_z" {
		t.Fatalf("information order is not deterministic: %+v", all)
	}
	loaded, _ := registry.Get(definition.ID)
	loaded.Topics[0].Text = "mutated"
	again, _ := registry.Get(definition.ID)
	if again.Topics[0].Text == "mutated" {
		t.Fatal("information topics were not defensively copied")
	}
	for name, mutate := range map[string]func(*InformationDialogueDefinition){
		"no topics":       func(value *InformationDialogueDefinition) { value.Topics = nil },
		"duplicate topic": func(value *InformationDialogueDefinition) { value.Topics = append(value.Topics, value.Topics[0]) },
		"placeholder":     func(value *InformationDialogueDefinition) { value.Topics[0].Text = "{{unsupported}}" },
		"untrimmed label": func(value *InformationDialogueDefinition) { value.Topics[0].Label = " One " },
		"missing parent": func(value *InformationDialogueDefinition) {
			value.Topics[0].ParentTopicID = "missing"
		},
		"parent after child": func(value *InformationDialogueDefinition) {
			value.Topics = []InformationDialogueTopicDefinition{
				{TopicID: "child", ParentTopicID: "parent", Label: "Child", Text: "Child."},
				{TopicID: "parent", Label: "Parent", Text: "Parent."},
			}
		},
		"nested child": func(value *InformationDialogueDefinition) {
			value.Topics = []InformationDialogueTopicDefinition{
				{TopicID: "parent", Label: "Parent", Text: "Parent."},
				{TopicID: "child", ParentTopicID: "parent", Label: "Child", Text: "Child."},
				{TopicID: "grandchild", ParentTopicID: "child", Label: "Grandchild", Text: "Grandchild."},
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			invalid := copyInformationDialogueDefinition(definition)
			mutate(&invalid)
			if _, err := NewInformationDialogueRegistry([]InformationDialogueDefinition{invalid}); err == nil {
				t.Fatal("expected invalid information dialogue to fail")
			}
		})
	}
}

func TestDialogueRegistryRejectsInvalidDefinitionsAndResolution(t *testing.T) {
	dialogue := validDialogue("dialogue")
	invalid := map[string]func(*DialogueDefinition){
		"empty dialogue ID": func(value *DialogueDefinition) { value.ID = "" },
		"empty speaker":     func(value *DialogueDefinition) { value.SpeakerName = "" },
		"no pages":          func(value *DialogueDefinition) { value.Pages = nil },
		"too many pages": func(value *DialogueDefinition) {
			value.Pages = make([]DialoguePageDefinition, maxDialoguePages+1)
			for index := range value.Pages {
				value.Pages[index].Text = "page"
			}
		},
		"empty page":     func(value *DialogueDefinition) { value.Pages[0].Text = "" },
		"oversized page": func(value *DialogueDefinition) { value.Pages[0].Text = strings.Repeat("x", maxDialogueTextBytes+1) },
		"unknown placeholder": func(value *DialogueDefinition) {
			value.Pages[0].Text = "Unknown {{unsupported}}"
		},
		"malformed placeholder": func(value *DialogueDefinition) {
			value.Pages[0].Text = "Malformed {{currentObjective"
		},
		"too many choices": func(value *DialogueDefinition) {
			value.Pages[0].Choices = make([]DialogueChoiceDefinition, maxDialogueChoices+1)
		},
		"empty task title": func(value *DialogueDefinition) {
			value.Pages[0].TaskStatus = &DialogueTaskStatusDefinition{Description: "description"}
		},
		"empty task description": func(value *DialogueDefinition) {
			value.Pages[0].TaskStatus = &DialogueTaskStatusDefinition{Title: "title"}
		},
		"task placeholder": func(value *DialogueDefinition) {
			value.Pages[0].TaskStatus = &DialogueTaskStatusDefinition{Title: "{{currentObjective}}", Description: "description"}
		},
		"empty choice ID": func(value *DialogueDefinition) { value.Pages[0].Choices[0].ChoiceID = "" },
		"duplicate choice ID": func(value *DialogueDefinition) {
			value.Pages[0].Choices = append(value.Pages[0].Choices, value.Pages[0].Choices[0])
		},
		"empty choice label": func(value *DialogueDefinition) { value.Pages[0].Choices[0].Label = "" },
		"missing choice action": func(value *DialogueDefinition) {
			value.Pages[0].Choices[0].Action = nil
		},
		"invalid action":       func(value *DialogueDefinition) { value.Pages[0].Choices[0].Action.Type = "open_shop" },
		"missing action quest": func(value *DialogueDefinition) { value.Pages[0].Choices[0].Action.QuestID = "" },
	}
	for name, mutate := range invalid {
		t.Run(name, func(t *testing.T) {
			value := copyDialogueDefinition(dialogue)
			mutate(&value)
			if _, err := NewDialogueRegistry([]DialogueDefinition{value}, []DialogueSetDefinition{validSet("set", value.ID)}, nil); err == nil {
				t.Fatal("expected construction to fail")
			}
		})
	}
	if _, err := NewDialogueRegistry([]DialogueDefinition{dialogue, dialogue}, nil, nil); err == nil {
		t.Fatal("duplicate dialogue IDs must fail")
	}
	set := validSet("set", dialogue.ID)
	if _, err := NewDialogueRegistry([]DialogueDefinition{dialogue}, []DialogueSetDefinition{set, set}, nil); err == nil {
		t.Fatal("duplicate dialogue-set IDs must fail")
	}

	registry := mustSyntheticRegistry(t).Dialogues()
	if _, err := registry.Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantActive, nil); err == nil {
		t.Fatal("missing replacement must fail")
	}
	if _, err := registry.Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantOffer, map[string]string{"unknown": "value"}); err == nil {
		t.Fatal("unknown replacement must fail")
	}
	if _, err := registry.Resolve(DialogueSetIDRookGuardGatewayCrystal, "unknown", nil); err == nil {
		t.Fatal("unknown variant must fail")
	}
}

func TestAggregateRegistryRejectsBrokenCrossReferences(t *testing.T) {
	tests := map[string]func([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition){
		"missing giver": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			quests[0].QuestGiverID = "missing"
			return quests, npcs, dialogues, sets
		},
		"invalid return target": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			quests[0].Requirements[1].TargetID = QuestTargetIDRookGuardCrys
			return quests, npcs, dialogues, sets
		},
		"missing dialogue set": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			for index := range npcs {
				if npcs[index].NPCID == NPCIDRookGuardGatewayCrystal {
					npcs[index].InteractionContentID = "missing"
				}
			}
			return quests, npcs, dialogues, sets
		},
		"missing linked dialogue": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			sets[0].CompletedDialogueID = "missing"
			return quests, npcs, dialogues, sets
		},
		"wrong action quest": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			dialogues[0].Pages[3].Choices[0].Action.QuestID = "different"
			return quests, npcs, dialogues, sets
		},
		"acceptance on last page": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			dialogues[0].Pages[4].Choices = dialogues[0].Pages[3].Choices
			dialogues[0].Pages[3].Choices = nil
			return quests, npcs, dialogues, sets
		},
		"acceptance outside offer": func(quests []QuestDefinition, npcs []NPCDefinition, dialogues []DialogueDefinition, sets []DialogueSetDefinition) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
			dialogues[1].Pages[0].Choices = dialogues[0].Pages[3].Choices
			return quests, npcs, dialogues, sets
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			quests, npcs, dialogues, sets := defaultParts(t)
			quests, npcs, dialogues, sets = mutate(quests, npcs, dialogues, sets)
			if _, err := NewRegistry(RegistryDefinitions{
				Quests:               quests,
				NPCs:                 npcs,
				Dialogues:            dialogues,
				DialogueSets:         sets,
				DialogueGroups:       defaultGatewayGroups(t),
				InformationDialogues: mustSyntheticRegistry(t).InformationDialogues().All(),
			}); err == nil {
				t.Fatal("expected cross-reference validation to fail")
			}
		})
	}

	quests, npcs, dialogues, sets := defaultParts(t)
	quests[0].Requirements[0].TargetID = "missing"
	if _, err := NewRegistry(RegistryDefinitions{
		Quests:               quests,
		NPCs:                 npcs,
		Dialogues:            dialogues,
		DialogueSets:         sets,
		DialogueGroups:       defaultGatewayGroups(t),
		InformationDialogues: mustSyntheticRegistry(t).InformationDialogues().All(),
	}); err == nil {
		t.Fatal("every talk-to-NPC target must name a registered NPC")
	}
}

func defaultParts(t *testing.T) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
	t.Helper()
	registry := mustSyntheticRegistry(t)
	dialogues := make([]DialogueDefinition, 0, 4)
	for _, dialogueID := range []string{
		DialogueIDRookGuardGatewayOffer,
		DialogueIDRookGuardGatewayActive,
		DialogueIDRookGuardGatewayReady,
		DialogueIDRookGuardGatewayCompleted,
	} {
		dialogue, ok := registry.Dialogues().Get(dialogueID)
		if !ok {
			t.Fatalf("missing default dialogue %q", dialogueID)
		}
		dialogues = append(dialogues, dialogue)
	}
	quest, _ := registry.Quests().Get(QuestIDRookGuardFirstStepsBeyondStone)
	crystal, _ := registry.NPCs().Get(NPCIDRookGuardGatewayCrystal)
	crys, _ := registry.NPCs().Get(NPCIDRookGuardCrys)
	set, _ := registry.Dialogues().Set(DialogueSetIDRookGuardGatewayCrystal)
	return []QuestDefinition{quest}, []NPCDefinition{crystal, crys}, dialogues, []DialogueSetDefinition{set}
}

func defaultGatewayGroups(t *testing.T) []QuestDialogueGroupDefinition {
	t.Helper()
	group, ok := mustSyntheticRegistry(t).Dialogues().Group(DialogueSetIDRookGuardGatewayCrystal)
	if !ok {
		t.Fatal("missing Gateway Crystal group")
	}
	return []QuestDialogueGroupDefinition{group}
}

func validQuest(questID, giverID string) QuestDefinition {
	return QuestDefinition{
		QuestID: questID, Title: "Quest", Description: "Description", QuestGiverID: giverID,
		Requirements: []QuestRequirementDefinition{{RequirementID: "requirement", Type: QuestRequirementTypeTalkToNPC, TargetID: giverID, RequiredCount: 1, Text: "Do the thing."}},
	}
}

func validNPC(npcID, dialogueSetID string) NPCDefinition {
	return NPCDefinition{NPCID: npcID, Name: "NPC", BodyRadius: 0.35, InteractionDistance: 6, VisualID: "visual", InteractionType: NPCInteractionTypeQuestDialogue, InteractionContentID: dialogueSetID}
}

func validDialogue(dialogueID string) DialogueDefinition {
	return DialogueDefinition{
		ID: dialogueID, SpeakerName: "NPC",
		Pages: []DialoguePageDefinition{{Text: "Page", Choices: []DialogueChoiceDefinition{{ChoiceID: "choice", Label: "Accept", Action: &DialogueActionDefinition{Type: DialogueActionTypeAcceptQuest, QuestID: "quest"}}}}, {Text: "Teaching"}},
	}
}

func validSet(setID, dialogueID string) DialogueSetDefinition {
	return DialogueSetDefinition{ID: setID, QuestID: "quest", OfferDialogueID: dialogueID, ActiveDialogueID: dialogueID, ReadyDialogueID: dialogueID, CompletedDialogueID: dialogueID}
}
