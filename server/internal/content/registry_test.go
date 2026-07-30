package content

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultRegistryContainsCanonicalRookGuardContent(t *testing.T) {
	registry := mustDefaultRegistry(t)

	quests := registry.Quests().All()
	if len(quests) != 11 {
		t.Fatalf("expected Quest 1, eight instructor quests, and two Dual Wielding acquisition quests, got %d", len(quests))
	}
	quest, ok := registry.Quests().Get(QuestIDRookGuardFirstStepsBeyondStone)
	if !ok {
		t.Fatal("missing canonical Quest 1")
	}
	if quest.QuestID != QuestIDRookGuardFirstStepsBeyondStone || quest.Title != "First Steps Beyond Stone" || quest.QuestGiverID != NPCIDRookGuardGatewayCrystal || quest.RewardExperience != 25 {
		t.Fatalf("unexpected quest definition: %+v", quest)
	}
	if len(quest.Requirements) != 2 || quest.Requirements[0].RequirementID != QuestRequirementIDSpeakWithCrys || quest.Requirements[1].RequirementID != QuestRequirementIDReturnToGatewayCrystal {
		t.Fatalf("unexpected requirements: %+v", quest.Requirements)
	}
	if quest.Requirements[0].TargetID != NPCIDRookGuardCrys || quest.Requirements[1].TargetID != NPCIDRookGuardGatewayCrystal {
		t.Fatalf("unexpected requirement targets: %+v", quest.Requirements)
	}

	npcs := registry.NPCs().All()
	if len(npcs) != 10 {
		t.Fatalf("expected Crystal, Crys, five instructors, the instructor's brother, Healer, and Shop Keeper, got %d", len(npcs))
	}
	crystal, _ := registry.NPCs().Get(NPCIDRookGuardGatewayCrystal)
	if crystal.Name != "RookGuard Gateway Crystal" || crystal.BodyRadius != 0.35 || crystal.InteractionDistance != 6 || crystal.VisualID != NPCIDRookGuardGatewayCrystal || crystal.InteractionType != NPCInteractionTypeQuestDialogue || crystal.InteractionContentID != DialogueSetIDRookGuardGatewayCrystal {
		t.Fatalf("unexpected Crystal definition: %+v", crystal)
	}
	crys, _ := registry.NPCs().Get(NPCIDRookGuardCrys)
	if crys.Name != "Crys" || crys.BodyRadius != 0.35 || crys.InteractionDistance != 1 || crys.VisualID != NPCIDRookGuardCrys || crys.InteractionType != NPCInteractionTypeInformationDialogue || crys.InteractionContentID != InformationDialogueIDRookGuardCrys {
		t.Fatalf("unexpected Crys definition: %+v", crys)
	}
	information, ok := registry.InformationDialogues().Get(InformationDialogueIDRookGuardCrys)
	if !ok || information.Title != "Crys, the Zone Guide" || len(information.Topics) != 10 || information.Topics[0].TopicID != "rookguard_gateway_crystal" || information.Topics[4].TopicID != "shops_and_equipment" {
		t.Fatalf("unexpected Crys information: %+v", information)
	}
	if information.Topics[4].Label != "Shops and items" ||
		information.Topics[4].Text != "The Shop Keeper in the north-east village hut buys and sells equipment and potions. Sell loot to earn coins, then spend those coins on any item in the current catalog. Open the Menu's Items tab to inspect your inventory and coin balance." {
		t.Fatalf("unexpected item guidance: %+v", information.Topics[4])
	}
	healer, ok := registry.NPCs().Get(NPCIDRookGuardHealer)
	if !ok || healer.Name != "Healer" || healer.BodyRadius != 0.35 || healer.InteractionDistance != 1 ||
		healer.VisualID != NPCIDRookGuardHealer || healer.InteractionType != NPCInteractionTypeActionDialogue ||
		healer.InteractionContentID != ActionDialogueIDRookGuardHealer {
		t.Fatalf("unexpected Healer definition: %+v", healer)
	}
	actionDialogue, ok := registry.ActionDialogues().Get(ActionDialogueIDRookGuardHealer)
	if !ok || actionDialogue.SpeakerName != "Healer" || len(actionDialogue.Pages) != 2 ||
		len(actionDialogue.Pages[0].Choices) != 2 || actionDialogue.Pages[1].AllowBack == nil ||
		*actionDialogue.Pages[1].AllowBack || !registry.NPCOffersAction(NPCIDRookGuardHealer, NPCActionIDHeal) {
		t.Fatalf("unexpected Healer action dialogue: %+v", actionDialogue)
	}
	merchant, ok := registry.Merchants().Get(MerchantIDRookGuardShopKeeper)
	if !ok || merchant.Greeting != "Buy what you need, or sell what you no longer need." || len(merchant.Items) != 11 {
		t.Fatalf("unexpected Shop Keeper merchant: %+v", merchant)
	}

	sets := registry.Dialogues().Sets()
	if len(sets) != 11 || len(registry.Dialogues().Groups()) != 7 || len(registry.Dialogues().All()) != 44 {
		t.Fatalf("unexpected dialogue catalog: sets=%d groups=%d dialogues=%d", len(sets), len(registry.Dialogues().Groups()), len(registry.Dialogues().All()))
	}
	offer, err := registry.Dialogues().Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantOffer, nil)
	if err != nil {
		t.Fatal(err)
	}
	if offer.ID != DialogueIDRookGuardGatewayOffer || offer.SpeakerName != crystal.Name || len(offer.Pages) != 5 {
		t.Fatalf("unexpected offer dialogue: %+v", offer)
	}
	if offer.Pages[0].Text != "Welcome, adventurer. You have entered Stage 2 of the RookGuard Gateway Crystal." || offer.Pages[3].TaskStatus == nil || offer.Pages[3].TaskStatus.Title != quest.Title || len(offer.Pages[3].Choices) != 1 || offer.Pages[4].Text != "Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed." {
		t.Fatalf("canonical offer content changed: %+v", offer.Pages)
	}
	action := offer.Pages[3].Choices[0].Action
	if action == nil || action.Type != DialogueActionTypeAcceptQuest || action.QuestID != quest.QuestID {
		t.Fatalf("unexpected offer action: %+v", action)
	}

	active, err := registry.Dialogues().Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantActive, map[string]string{"currentObjective": "Speak with Crys and learn more about this zone."})
	if err != nil || active.Pages[0].Text != "Your current objective: Speak with Crys and learn more about this zone." {
		t.Fatalf("unexpected active dialogue: %+v err=%v", active, err)
	}
	ready, err := registry.Dialogues().Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantReadyToTurnIn, nil)
	if err != nil || len(ready.Pages) != 2 || ready.Pages[0].Text != "Your objectives are complete. Finish First Steps Beyond Stone to receive your reward." || len(ready.Pages[0].Choices) != 1 || ready.Pages[0].Choices[0].Action == nil || ready.Pages[0].Choices[0].Action.Type != DialogueActionTypeCompleteQuest {
		t.Fatalf("unexpected ready dialogue: %+v err=%v", ready, err)
	}
	completed, err := registry.Dialogues().Resolve(DialogueSetIDRookGuardGatewayCrystal, DialogueVariantCompleted, nil)
	if err != nil || completed.Pages[0].Text != "First Steps Beyond Stone is complete." {
		t.Fatalf("unexpected completed dialogue: %+v err=%v", completed, err)
	}
}

func TestDefaultRegistryContainsCanonicalInstructorLessonsAndGroups(t *testing.T) {
	registry := mustDefaultRegistry(t)
	tests := []struct {
		questID, title, giverID, skillID, itemID string
		requirementIDs                           []string
		requirementTypes                         []QuestRequirementType
		requiredCounts                           []int
	}{
		{QuestIDRookGuardAxeFightingInitiation, "Axe Fighting Initiation", NPCIDRookGuardMeleeWeaponsInstructor, string(SkillIDAxeFighting), "training_axe", []string{"land_20_axe_hits", "defeat_5_monsters_with_axe", "return_to_melee_weapons_instructor"}, []QuestRequirementType{QuestRequirementTypeWeaponHits, QuestRequirementTypeMonsterKills, QuestRequirementTypeReturnToQuestGiver}, []int{20, 5, 1}},
		{QuestIDRookGuardSwordFightingInitiation, "Sword Fighting Initiation", NPCIDRookGuardMeleeWeaponsInstructor, string(SkillIDSwordFighting), "training_sword", []string{"land_20_sword_hits", "defeat_5_monsters_with_sword", "return_to_melee_weapons_instructor"}, []QuestRequirementType{QuestRequirementTypeWeaponHits, QuestRequirementTypeMonsterKills, QuestRequirementTypeReturnToQuestGiver}, []int{20, 5, 1}},
		{QuestIDRookGuardClubFightingInitiation, "Club Fighting Initiation", NPCIDRookGuardMeleeWeaponsInstructor, string(SkillIDClubFighting), "training_club", []string{"land_20_club_hits", "defeat_5_monsters_with_club", "return_to_melee_weapons_instructor"}, []QuestRequirementType{QuestRequirementTypeWeaponHits, QuestRequirementTypeMonsterKills, QuestRequirementTypeReturnToQuestGiver}, []int{20, 5, 1}},
		{QuestIDRookGuardDistanceFightingInitiation, "Distance Fighting Initiation", NPCIDRookGuardRangedWeaponsInstructor, string(SkillIDDistanceFighting), "training_spear", []string{"land_20_distance_hits", "defeat_5_monsters_with_distance_weapon", "return_to_ranged_weapons_instructor"}, []QuestRequirementType{QuestRequirementTypeWeaponHits, QuestRequirementTypeMonsterKills, QuestRequirementTypeReturnToQuestGiver}, []int{20, 5, 1}},
		{QuestIDRookGuardRunningInitiation, "Running Initiation", NPCIDRookGuardSupportSkillsInstructor, string(SkillIDRunning), "", []string{"travel_200_world_units", "return_to_support_skills_instructor"}, []QuestRequirementType{QuestRequirementTypeDistanceTraveled, QuestRequirementTypeReturnToQuestGiver}, []int{200, 1}},
		{QuestIDRookGuardShieldInitiation, "Shield Initiation", NPCIDRookGuardSupportSkillsInstructor, string(SkillIDShield), "", []string{"receive_30_connected_attacks", "return_to_support_skills_instructor_after_shield"}, []QuestRequirementType{QuestRequirementTypeIncomingHits, QuestRequirementTypeReturnToQuestGiver}, []int{30, 1}},
		{QuestIDRookGuardBlockingInitiation, "Blocking Initiation", NPCIDRookGuardEffectiveCombatInstructor, string(SkillIDBlocking), "wooden_shield", []string{"block_5_enemy_attacks", "return_to_effective_combat_instructor_after_blocking"}, []QuestRequirementType{QuestRequirementTypeSuccessfulBlocks, QuestRequirementTypeReturnToQuestGiver}, []int{5, 1}},
		{QuestIDRookGuardDodgingInitiation, "Dodging Initiation", NPCIDRookGuardEffectiveCombatInstructor, string(SkillIDDodging), "", []string{"dodge_5_enemy_attacks", "return_to_effective_combat_instructor_after_dodging"}, []QuestRequirementType{QuestRequirementTypeSuccessfulDodges, QuestRequirementTypeReturnToQuestGiver}, []int{5, 1}},
	}
	for _, test := range tests {
		t.Run(test.questID, func(t *testing.T) {
			quest, ok := registry.Quests().Get(test.questID)
			if !ok {
				t.Fatal("missing quest")
			}
			if quest.Title != test.title || quest.QuestGiverID != test.giverID ||
				quest.RewardExperience != 25 || string(quest.RewardLearnedSkill) != test.skillID {
				t.Fatalf("unexpected quest identity/reward: %+v", quest)
			}
			if len(quest.AcceptanceItemIDs) != boolInt(test.itemID != "") ||
				(test.itemID != "" && quest.AcceptanceItemIDs[0] != test.itemID) {
				t.Fatalf("unexpected acceptance items: %+v", quest.AcceptanceItemIDs)
			}
			if len(quest.Requirements) != len(test.requirementIDs) {
				t.Fatalf("unexpected requirements: %+v", quest.Requirements)
			}
			for index, requirement := range quest.Requirements {
				if requirement.RequirementID != test.requirementIDs[index] ||
					requirement.Type != test.requirementTypes[index] ||
					requirement.RequiredCount != test.requiredCounts[index] {
					t.Fatalf("unexpected requirement %d: %+v", index, requirement)
				}
				if requirement.Type == QuestRequirementTypeWeaponHits || requirement.Type == QuestRequirementTypeMonsterKills {
					if string(requirement.RequiredSkillID) != test.skillID {
						t.Fatalf("unexpected weapon qualifier: %+v", requirement)
					}
				}
			}
		})
	}

	for _, npcID := range []string{
		NPCIDRookGuardMeleeWeaponsInstructor,
		NPCIDRookGuardRangedWeaponsInstructor,
		NPCIDRookGuardSupportSkillsInstructor,
		NPCIDRookGuardEffectiveCombatInstructor,
	} {
		npc, ok := registry.NPCs().Get(npcID)
		if !ok || npc.BodyRadius != .35 || npc.InteractionDistance != 1 ||
			npc.VisualID != npcID || npc.InteractionType != NPCInteractionTypeQuestDialogue {
			t.Fatalf("unexpected instructor definition for %q: %+v", npcID, npc)
		}
	}

	melee, _ := registry.Dialogues().Group(DialogueGroupIDRookGuardMeleeWeaponsInstructor)
	if !reflect.DeepEqual(melee.LessonSetIDs, []string{
		QuestIDRookGuardAxeFightingInitiation + "_dialogues",
		QuestIDRookGuardSwordFightingInitiation + "_dialogues",
		QuestIDRookGuardClubFightingInitiation + "_dialogues",
	}) {
		t.Fatalf("unexpected melee lesson order: %+v", melee)
	}
	offer, _ := registry.Dialogues().Get(melee.OfferDialogueID)
	if len(offer.Pages) != 5 || len(offer.Pages[0].Choices) != 3 ||
		offer.Pages[0].Choices[0].Navigation == nil ||
		offer.Pages[0].Choices[0].Navigation.NextPageIndex != 1 ||
		offer.Pages[1].Choices[0].Action == nil ||
		offer.Pages[1].Choices[0].Action.SuccessPageIndex == nil ||
		*offer.Pages[1].Choices[0].Action.SuccessPageIndex != 4 ||
		offer.Pages[4].AllowBack == nil || *offer.Pages[4].AllowBack {
		t.Fatalf("unexpected multi-lesson navigation: %+v", offer)
	}
	ranged, _ := registry.Dialogues().Group(DialogueGroupIDRookGuardRangedWeaponsInstructor)
	rangedSet, _ := registry.Dialogues().Set(ranged.LessonSetIDs[0])
	if ranged.OfferDialogueID != QuestIDRookGuardDistanceFightingInitiation+"_offer" ||
		ranged.AllCompletedDialogueID != QuestIDRookGuardDistanceFightingInitiation+"_completed" ||
		ranged.OfferDialogueID != rangedSet.OfferDialogueID ||
		ranged.AllCompletedDialogueID != rangedSet.CompletedDialogueID {
		t.Fatalf("one-lesson Ranged identities changed: group=%+v set=%+v", ranged, rangedSet)
	}
}

func TestProductionCrysSkillsHierarchyIsExact(t *testing.T) {
	registry := mustDefaultRegistry(t)
	future, _ := registry.InformationDialogues().Get(InformationDialogueIDRookGuardCrys)
	roots := []string{}
	children := []string{}
	for _, topic := range future.Topics {
		if topic.ParentTopicID == "" {
			roots = append(roots, topic.TopicID)
		} else {
			if topic.ParentTopicID != "skills" {
				t.Fatalf("unexpected hierarchy parent: %+v", topic)
			}
			children = append(children, topic.TopicID)
		}
	}
	if !reflect.DeepEqual(roots, []string{"rookguard_gateway_crystal", "people_and_services", "hunting_areas", "skills", "shops_and_equipment"}) ||
		!reflect.DeepEqual(children, []string{"learning_skills", "melee_weapons_instructor", "ranged_weapons_instructor", "support_skills_instructor", "effective_combat_instructor"}) {
		t.Fatalf("unexpected future hierarchy order: roots=%v children=%v", roots, children)
	}
	encoded := ""
	for _, topic := range future.Topics {
		encoded += topic.Text
	}
	if !strings.Contains(encoded, "Unarmed Combat") || !strings.Contains(encoded, "first 5 skill experience") ||
		!strings.Contains(encoded, "Once learned, Shield") || strings.Contains(encoded, "Magic") {
		t.Fatalf("future Skills copy violates canonical rules: %s", encoded)
	}
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestRegistriesReturnDeterministicDeepDefensiveCopies(t *testing.T) {
	questRegistry, err := NewQuestRegistry([]QuestDefinition{
		validQuest("quest-z", "npc-z"),
		validQuest("quest-a", "npc-a"),
		validQuest("quest-m", "npc-a"),
	})
	if err != nil {
		t.Fatal(err)
	}
	all := questRegistry.All()
	if got := []string{all[0].QuestID, all[1].QuestID, all[2].QuestID}; !reflect.DeepEqual(got, []string{"quest-a", "quest-m", "quest-z"}) {
		t.Fatalf("quest order is not deterministic: %v", got)
	}
	forGiver := questRegistry.ForGiver("npc-a")
	if got := []string{forGiver[0].QuestID, forGiver[1].QuestID}; !reflect.DeepEqual(got, []string{"quest-a", "quest-m"}) {
		t.Fatalf("giver order is not deterministic: %v", got)
	}
	all[0].Requirements[0].Text = "mutated"
	all[0].AcceptanceItemIDs = append(all[0].AcceptanceItemIDs, "mutated")
	again, _ := questRegistry.Get("quest-a")
	if again.Requirements[0].Text == "mutated" || len(again.AcceptanceItemIDs) != 0 {
		t.Fatal("quest definition slices were not defensively copied")
	}

	registry := mustDefaultRegistry(t)
	dialogue, _ := registry.Dialogues().Get(DialogueIDRookGuardGatewayOffer)
	dialogue.Pages[0].Text = "mutated page"
	*dialogue.Pages[3].AllowBack = true
	dialogue.Pages[3].TaskStatus.Title = "mutated task"
	dialogue.Pages[3].Choices[0].ChoiceID = "mutated choice"
	dialogue.Pages[3].Choices[0].Action.QuestID = "mutated quest"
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
	group, _ := registry.Dialogues().Group(DialogueGroupIDRookGuardMeleeWeaponsInstructor)
	group.LessonSetIDs[0] = "mutated"
	againGroup, _ := registry.Dialogues().Group(DialogueGroupIDRookGuardMeleeWeaponsInstructor)
	if againGroup.LessonSetIDs[0] == "mutated" {
		t.Fatal("dialogue group lookup leaked lesson slice state")
	}
	groupOffer, _ := registry.Dialogues().Get(againGroup.OfferDialogueID)
	groupOffer.Pages[0].Choices[0].Navigation.NextPageIndex = 99
	*groupOffer.Pages[1].Choices[0].Action.SuccessPageIndex = 99
	againGroupOffer, _ := registry.Dialogues().Get(againGroup.OfferDialogueID)
	if againGroupOffer.Pages[0].Choices[0].Navigation.NextPageIndex == 99 ||
		*againGroupOffer.Pages[1].Choices[0].Action.SuccessPageIndex == 99 {
		t.Fatal("dialogue navigation or success pointer leaked registry state")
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
			dialogueInputs[index].Pages[0].Choices[0].Navigation.NextPageIndex = 77
			*dialogueInputs[index].Pages[1].Choices[0].Action.SuccessPageIndex = 77
		}
	}
	for index := range groupInputs {
		if groupInputs[index].ID == againGroup.ID {
			groupInputs[index].LessonSetIDs[0] = "mutated_after_construction"
		}
	}
	rebuiltOffer, _ := rebuilt.Get(againGroup.OfferDialogueID)
	rebuiltGroup, _ := rebuilt.Group(againGroup.ID)
	if rebuiltOffer.Pages[0].Choices[0].Navigation.NextPageIndex == 77 ||
		*rebuiltOffer.Pages[1].Choices[0].Action.SuccessPageIndex == 77 ||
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
		ID: "information-z", Title: "Title", Introduction: "Introduction",
		Topics: []InformationDialogueTopicDefinition{{TopicID: "one", Label: "One", Text: "Text"}},
	}
	registry, err := NewInformationDialogueRegistry([]InformationDialogueDefinition{
		definition,
		{ID: "information-a", Title: "Other", Introduction: "Other introduction", Topics: []InformationDialogueTopicDefinition{{TopicID: "two", Label: "Two", Text: "Other text"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if all := registry.All(); len(all) != 2 || all[0].ID != "information-a" || all[1].ID != "information-z" {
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

	registry := mustDefaultRegistry(t).Dialogues()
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
			if _, err := NewRegistry(nil, quests, npcs, dialogues, sets, defaultGatewayGroups(t), mustDefaultRegistry(t).InformationDialogues().All(), nil, nil); err == nil {
				t.Fatal("expected cross-reference validation to fail")
			}
		})
	}

	quests, npcs, dialogues, sets := defaultParts(t)
	quests[0].Requirements[0].TargetID = "missing"
	if _, err := NewRegistry(nil, quests, npcs, dialogues, sets, defaultGatewayGroups(t), mustDefaultRegistry(t).InformationDialogues().All(), nil, nil); err == nil {
		t.Fatal("every talk-to-NPC target must name a registered NPC")
	}
}

func mustDefaultRegistry(t *testing.T) *Registry {
	t.Helper()
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func defaultParts(t *testing.T) ([]QuestDefinition, []NPCDefinition, []DialogueDefinition, []DialogueSetDefinition) {
	t.Helper()
	registry := mustDefaultRegistry(t)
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
	group, ok := mustDefaultRegistry(t).Dialogues().Group(DialogueSetIDRookGuardGatewayCrystal)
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
