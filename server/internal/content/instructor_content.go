package content

const (
	NPCIDRookGuardMeleeWeaponsInstructor    = "rookguard_melee_weapons_instructor"
	NPCIDRookGuardRangedWeaponsInstructor   = "rookguard_ranged_weapons_instructor"
	NPCIDRookGuardSupportSkillsInstructor   = "rookguard_support_skills_instructor"
	NPCIDRookGuardEffectiveCombatInstructor = "rookguard_effective_combat_instructor"

	QuestIDRookGuardAxeFightingInitiation      = "rookguard_axe_fighting_initiation"
	QuestIDRookGuardSwordFightingInitiation    = "rookguard_sword_fighting_initiation"
	QuestIDRookGuardClubFightingInitiation     = "rookguard_club_fighting_initiation"
	QuestIDRookGuardDistanceFightingInitiation = "rookguard_distance_fighting_initiation"
	QuestIDRookGuardRunningInitiation          = "rookguard_running_initiation"
	QuestIDRookGuardShieldInitiation           = "rookguard_shield_initiation"
	QuestIDRookGuardBlockingInitiation         = "rookguard_blocking_initiation"
	QuestIDRookGuardDodgingInitiation          = "rookguard_dodging_initiation"

	DialogueGroupIDRookGuardMeleeWeaponsInstructor    = "rookguard_melee_weapons_instructor_dialogues"
	DialogueGroupIDRookGuardRangedWeaponsInstructor   = "rookguard_ranged_weapons_instructor_dialogues"
	DialogueGroupIDRookGuardSupportSkillsInstructor   = "rookguard_support_skills_instructor_dialogues"
	DialogueGroupIDRookGuardEffectiveCombatInstructor = "rookguard_effective_combat_instructor_dialogues"
)

const instructorAcceptanceConfirmation = "Your lesson is recorded for this session. If I provided training equipment, open Menu → Equipment and equip it. Menu → Quests shows every objective. Use save-and-leave when you want to make your progress durable."

type instructorGroupContent struct {
	groupID   string
	giverID   string
	name      string
	offerText string
	quests    []QuestDefinition
}

func instructorContent() contentDefinitions {
	groups := []instructorGroupContent{
		{
			groupID: DialogueGroupIDRookGuardMeleeWeaponsInstructor, giverID: NPCIDRookGuardMeleeWeaponsInstructor,
			name:      "Melee Weapons Instructor",
			offerText: "I teach Axe Fighting, Sword Fighting, and Club Fighting. You may have only one of my lessons underway at a time. I provide the matching basic weapon when you accept.",
			quests: []QuestDefinition{
				weaponInstructorQuest(
					QuestIDRookGuardAxeFightingInitiation, "Axe Fighting Initiation",
					"Land 20 damaging hits and defeat 5 monsters with an axe, then return to the Melee Weapons Instructor.",
					NPCIDRookGuardMeleeWeaponsInstructor, SkillIDAxeFighting, "training_axe",
					"land_20_axe_hits", "Land 20 damaging hits with an axe.",
					"defeat_5_monsters_with_axe", "Defeat 5 monsters with an axe.",
					"return_to_melee_weapons_instructor", "Return to the Melee Weapons Instructor.",
				),
				weaponInstructorQuest(
					QuestIDRookGuardSwordFightingInitiation, "Sword Fighting Initiation",
					"Land 20 damaging hits and defeat 5 monsters with a sword, then return to the Melee Weapons Instructor.",
					NPCIDRookGuardMeleeWeaponsInstructor, SkillIDSwordFighting, "training_sword",
					"land_20_sword_hits", "Land 20 damaging hits with a sword.",
					"defeat_5_monsters_with_sword", "Defeat 5 monsters with a sword.",
					"return_to_melee_weapons_instructor", "Return to the Melee Weapons Instructor.",
				),
				weaponInstructorQuest(
					QuestIDRookGuardClubFightingInitiation, "Club Fighting Initiation",
					"Land 20 damaging hits and defeat 5 monsters with a club, then return to the Melee Weapons Instructor.",
					NPCIDRookGuardMeleeWeaponsInstructor, SkillIDClubFighting, "training_club",
					"land_20_club_hits", "Land 20 damaging hits with a club.",
					"defeat_5_monsters_with_club", "Defeat 5 monsters with a club.",
					"return_to_melee_weapons_instructor", "Return to the Melee Weapons Instructor.",
				),
			},
		},
		{
			groupID: DialogueGroupIDRookGuardRangedWeaponsInstructor, giverID: NPCIDRookGuardRangedWeaponsInstructor,
			name:      "Ranged Weapons Instructor",
			offerText: "I teach Distance Fighting. You may have only one of my lessons underway at a time. I provide a basic distance weapon when you accept.",
			quests: []QuestDefinition{
				weaponInstructorQuest(
					QuestIDRookGuardDistanceFightingInitiation, "Distance Fighting Initiation",
					"Land 20 damaging hits and defeat 5 monsters with a distance weapon, then return to the Ranged Weapons Instructor.",
					NPCIDRookGuardRangedWeaponsInstructor, SkillIDDistanceFighting, "training_spear",
					"land_20_distance_hits", "Land 20 damaging hits with a distance weapon.",
					"defeat_5_monsters_with_distance_weapon", "Defeat 5 monsters with a distance weapon.",
					"return_to_ranged_weapons_instructor", "Return to the Ranged Weapons Instructor.",
				),
			},
		},
		{
			groupID: DialogueGroupIDRookGuardSupportSkillsInstructor, giverID: NPCIDRookGuardSupportSkillsInstructor,
			name:      "Essencial Skills Instructor",
			offerText: "I teach Running and Shield. You may have only one of my lessons underway at a time. Choose the lesson you want to begin.",
			quests: []QuestDefinition{
				actionInstructorQuest(
					QuestIDRookGuardRunningInitiation, "Running Initiation",
					"Travel 200 world units through valid movement, then return to the Essencial Skills Instructor.",
					NPCIDRookGuardSupportSkillsInstructor, SkillIDRunning,
					"travel_200_world_units", QuestRequirementTypeDistanceTraveled, 200,
					"Travel 200 world units through valid movement.",
					"return_to_support_skills_instructor", "Return to the Essencial Skills Instructor.", "",
				),
				actionInstructorQuest(
					QuestIDRookGuardShieldInitiation, "Shield Initiation",
					"Receive 30 connected enemy attacks, using your equipment and positioning to reduce their impact, then return to the Essencial Skills Instructor.",
					NPCIDRookGuardSupportSkillsInstructor, SkillIDShield,
					"receive_30_connected_attacks", QuestRequirementTypeIncomingHits, 30,
					"Receive 30 connected enemy attacks.",
					"return_to_support_skills_instructor_after_shield", "Return to the Essencial Skills Instructor.", "",
				),
			},
		},
		{
			groupID: DialogueGroupIDRookGuardEffectiveCombatInstructor, giverID: NPCIDRookGuardEffectiveCombatInstructor,
			name:      "Effective Combat Instructor",
			offerText: "I teach Blocking and Dodging. You may have only one of my lessons underway at a time. I provide basic equipment when a lesson requires it.",
			quests: []QuestDefinition{
				actionInstructorQuest(
					QuestIDRookGuardBlockingInitiation, "Blocking Initiation",
					"Successfully block 5 enemy attacks, then return to the Effective Combat Instructor.",
					NPCIDRookGuardEffectiveCombatInstructor, SkillIDBlocking,
					"block_5_enemy_attacks", QuestRequirementTypeSuccessfulBlocks, 5,
					"Successfully block 5 enemy attacks.",
					"return_to_effective_combat_instructor_after_blocking", "Return to the Effective Combat Instructor.", "wooden_shield",
				),
				actionInstructorQuest(
					QuestIDRookGuardDodgingInitiation, "Dodging Initiation",
					"Successfully dodge 5 enemy attacks, then return to the Effective Combat Instructor.",
					NPCIDRookGuardEffectiveCombatInstructor, SkillIDDodging,
					"dodge_5_enemy_attacks", QuestRequirementTypeSuccessfulDodges, 5,
					"Successfully dodge 5 enemy attacks.",
					"return_to_effective_combat_instructor_after_dodging", "Return to the Effective Combat Instructor.", "",
				),
			},
		},
	}

	quests := make([]QuestDefinition, 0, 8)
	npcs := make([]NPCDefinition, 0, 4)
	dialogues := make([]DialogueDefinition, 0, 32)
	sets := make([]DialogueSetDefinition, 0, 8)
	dialogueGroups := make([]QuestDialogueGroupDefinition, 0, 4)
	for _, group := range groups {
		groupQuests, groupDialogues, groupSets, dialogueGroup := buildInstructorDialogueGroup(group)
		quests = append(quests, groupQuests...)
		dialogues = append(dialogues, groupDialogues...)
		sets = append(sets, groupSets...)
		dialogueGroups = append(dialogueGroups, dialogueGroup)
		npcs = append(npcs, NPCDefinition{
			NPCID: group.giverID, Name: group.name, BodyRadius: .35, InteractionDistance: 1,
			VisualID: group.giverID, InteractionType: NPCInteractionTypeQuestDialogue,
			InteractionContentID: group.groupID,
		})
	}
	return contentDefinitions{
		quests:         quests,
		npcs:           npcs,
		dialogues:      dialogues,
		dialogueSets:   sets,
		dialogueGroups: dialogueGroups,
	}
}

func weaponInstructorQuest(
	questID, title, description, giverID string,
	skillID SkillID, itemID, hitID, hitText, killID, killText, returnID, returnText string,
) QuestDefinition {
	return QuestDefinition{
		QuestID: questID, Title: title, Description: description, QuestGiverID: giverID,
		Requirements: []QuestRequirementDefinition{
			{RequirementID: hitID, Type: QuestRequirementTypeWeaponHits, RequiredSkillID: skillID, RequiredCount: 20, Text: hitText},
			{RequirementID: killID, Type: QuestRequirementTypeMonsterKills, RequiredSkillID: skillID, RequiredCount: 5, Text: killText},
			{RequirementID: returnID, Type: QuestRequirementTypeReturnToQuestGiver, TargetID: giverID, RequiredCount: 1, Text: returnText},
		},
		AcceptanceItemIDs: []string{itemID}, RewardExperience: 25, RewardLearnedSkill: skillID,
	}
}

func actionInstructorQuest(
	questID, title, description, giverID string,
	skillID SkillID, actionID string, actionType QuestRequirementType, requiredCount int,
	actionText, returnID, returnText, itemID string,
) QuestDefinition {
	acceptanceItems := []string{}
	if itemID != "" {
		acceptanceItems = append(acceptanceItems, itemID)
	}
	return QuestDefinition{
		QuestID: questID, Title: title, Description: description, QuestGiverID: giverID,
		Requirements: []QuestRequirementDefinition{
			{RequirementID: actionID, Type: actionType, RequiredCount: requiredCount, Text: actionText},
			{RequirementID: returnID, Type: QuestRequirementTypeReturnToQuestGiver, TargetID: giverID, RequiredCount: 1, Text: returnText},
		},
		AcceptanceItemIDs: acceptanceItems, RewardExperience: 25, RewardLearnedSkill: skillID,
	}
}

func buildInstructorDialogueGroup(group instructorGroupContent) (
	[]QuestDefinition,
	[]DialogueDefinition,
	[]DialogueSetDefinition,
	QuestDialogueGroupDefinition,
) {
	multiLesson := len(group.quests) > 1
	offerID := group.quests[0].QuestID + "_offer"
	allCompletedID := group.quests[0].QuestID + "_completed"
	if multiLesson {
		offerID = replaceDialogueGroupSuffix(group.groupID, "_offer")
		allCompletedID = replaceDialogueGroupSuffix(group.groupID, "_all_completed")
	}
	lessonSetIDs := make([]string, 0, len(group.quests))
	sets := make([]DialogueSetDefinition, 0, len(group.quests))
	dialogues := make([]DialogueDefinition, 0, len(group.quests)*3+2)

	for _, quest := range group.quests {
		setID := quest.QuestID + "_dialogues"
		lessonSetIDs = append(lessonSetIDs, setID)
		sets = append(sets, DialogueSetDefinition{
			ID: setID, QuestID: quest.QuestID, OfferDialogueID: offerID,
			ActiveDialogueID:    quest.QuestID + "_active",
			ReadyDialogueID:     quest.QuestID + "_ready_to_turn_in",
			CompletedDialogueID: quest.QuestID + "_completed",
		})
		dialogues = append(dialogues,
			instructorActiveDialogue(group.name, quest),
			instructorReadyDialogue(group.name, quest),
			DialogueDefinition{ID: quest.QuestID + "_completed", SpeakerName: group.name, Pages: []DialoguePageDefinition{{Text: quest.Title + " is complete."}}},
		)
	}

	if multiLesson {
		dialogues = append(dialogues,
			instructorMultiLessonOffer(group, offerID),
			DialogueDefinition{ID: allCompletedID, SpeakerName: group.name, Pages: []DialoguePageDefinition{{Text: "You have completed every lesson I offer."}}},
		)
	} else {
		dialogues = append(dialogues, instructorSingleLessonOffer(group, offerID))
	}
	return group.quests, dialogues, sets, QuestDialogueGroupDefinition{
		ID: group.groupID, QuestGiverID: group.giverID, LessonSetIDs: lessonSetIDs,
		OfferDialogueID: offerID, AllCompletedDialogueID: allCompletedID,
	}
}

func instructorMultiLessonOffer(group instructorGroupContent, offerID string) DialogueDefinition {
	falseValue := false
	finalIndex := len(group.quests) + 1
	pages := make([]DialoguePageDefinition, 0, finalIndex+1)
	selection := DialoguePageDefinition{Text: group.offerText}
	for index, quest := range group.quests {
		skillName, _ := SkillDisplayName(quest.RewardLearnedSkill)
		selection.Choices = append(selection.Choices, DialogueChoiceDefinition{
			ChoiceID: "view_" + quest.QuestID, Label: skillName,
			Navigation: &DialogueNavigationDefinition{QuestID: quest.QuestID, NextPageIndex: index + 1},
		})
	}
	pages = append(pages, selection)
	for _, quest := range group.quests {
		successIndex := finalIndex
		pages = append(pages, DialoguePageDefinition{
			Text: quest.Description, AllowBack: &falseValue,
			TaskStatus: &DialogueTaskStatusDefinition{Title: quest.Title, Description: questRequirementSummary(quest)},
			Choices: []DialogueChoiceDefinition{
				{
					ChoiceID: "accept_" + quest.QuestID, Label: "Accept lesson",
					Action: &DialogueActionDefinition{Type: DialogueActionTypeAcceptQuest, QuestID: quest.QuestID, SuccessPageIndex: &successIndex},
				},
				{
					ChoiceID: "back_" + quest.QuestID, Label: "Back",
					Navigation: &DialogueNavigationDefinition{QuestID: quest.QuestID, NextPageIndex: 0},
				},
			},
		})
	}
	pages = append(pages, DialoguePageDefinition{Text: instructorAcceptanceConfirmation, AllowBack: &falseValue})
	return DialogueDefinition{ID: offerID, SpeakerName: group.name, Pages: pages}
}

func instructorSingleLessonOffer(group instructorGroupContent, offerID string) DialogueDefinition {
	falseValue := false
	quest := group.quests[0]
	return DialogueDefinition{
		ID: offerID, SpeakerName: group.name,
		Pages: []DialoguePageDefinition{
			{
				Text: group.offerText + " " + quest.Description, AllowBack: &falseValue,
				TaskStatus: &DialogueTaskStatusDefinition{Title: quest.Title, Description: questRequirementSummary(quest)},
				Choices: []DialogueChoiceDefinition{{
					ChoiceID: "accept_" + quest.QuestID, Label: "Accept lesson",
					Action: &DialogueActionDefinition{Type: DialogueActionTypeAcceptQuest, QuestID: quest.QuestID},
				}},
			},
			{Text: instructorAcceptanceConfirmation, AllowBack: &falseValue},
		},
	}
}

func instructorActiveDialogue(speaker string, quest QuestDefinition) DialogueDefinition {
	return DialogueDefinition{
		ID: quest.QuestID + "_active", SpeakerName: speaker,
		Pages: []DialoguePageDefinition{{Text: "Your unfinished objectives: " + currentObjectivesMarker}},
	}
}

func instructorReadyDialogue(speaker string, quest QuestDefinition) DialogueDefinition {
	falseValue := false
	return DialogueDefinition{
		ID: quest.QuestID + "_ready_to_turn_in", SpeakerName: speaker,
		Pages: []DialoguePageDefinition{
			{
				Text:       "You completed " + questTitleMarker + ". Complete the lesson to learn " + skillNameMarker + " and receive 25 experience.",
				AllowBack:  &falseValue,
				TaskStatus: &DialogueTaskStatusDefinition{Title: quest.Title, Description: quest.Description},
				Choices: []DialogueChoiceDefinition{{
					ChoiceID: "complete_" + quest.QuestID, Label: "Complete lesson",
					Action: &DialogueActionDefinition{Type: DialogueActionTypeCompleteQuest, QuestID: quest.QuestID},
				}},
			},
			{Text: quest.Title + " is complete.", AllowBack: &falseValue},
		},
	}
}

func questRequirementSummary(quest QuestDefinition) string {
	result := ""
	for index, requirement := range quest.Requirements {
		if index > 0 {
			result += " "
		}
		result += requirement.Text
	}
	return result
}

func replaceDialogueGroupSuffix(groupID, suffix string) string {
	const dialogueSuffix = "_dialogues"
	return groupID[:len(groupID)-len(dialogueSuffix)] + suffix
}
