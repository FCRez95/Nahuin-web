package content

const (
	ItemIDDualCoin = "dual_coin"

	NPCIDRookGuardDualWieldingInstructor        = "rookguard_dual_wielding_instructor"
	NPCIDRookGuardDualWieldingInstructorBrother = "rookguard_dual_wielding_instructor_brother"

	QuestIDRookGuardBrothersErrand         = "rookguard_brothers_errand"
	QuestIDRookGuardDualWieldingInitiation = "rookguard_dual_wielding_initiation"

	QuestRequirementIDSpeakWithCrysForInstructorBrother = "speak_with_crys_for_instructor_brother"
	QuestRequirementIDReturnToInstructorBrother         = "return_to_dual_wielding_instructor_brother"
	QuestRequirementIDSpeakWithMeleeForDualWielding     = "speak_with_melee_weapons_instructor_for_dual_wielding"
	QuestRequirementIDReturnToDualWieldingInstructor    = "return_to_dual_wielding_instructor"

	DialogueSetIDRookGuardDualWieldingInstructorBrother = "rookguard_dual_wielding_instructor_brother_dialogues"
	DialogueSetIDRookGuardDualWieldingInstructor        = "rookguard_dual_wielding_instructor_dialogues"

	DialogueGroupIDRookGuardDualWieldingInstructorBrother = DialogueSetIDRookGuardDualWieldingInstructorBrother
	DialogueGroupIDRookGuardDualWieldingInstructor        = DialogueSetIDRookGuardDualWieldingInstructor

	DialogueIDRookGuardInstructorBrotherOffer     = "rookguard_brothers_errand_offer"
	DialogueIDRookGuardInstructorBrotherActive    = "rookguard_brothers_errand_active"
	DialogueIDRookGuardInstructorBrotherReady     = "rookguard_brothers_errand_ready_to_turn_in"
	DialogueIDRookGuardInstructorBrotherCompleted = "rookguard_brothers_errand_completed"

	DialogueIDRookGuardDualWieldingUnavailable = "rookguard_dual_wielding_instructor_unavailable"
	DialogueIDRookGuardDualWieldingOffer       = "rookguard_dual_wielding_initiation_offer"
	DialogueIDRookGuardDualWieldingActive      = "rookguard_dual_wielding_initiation_active"
	DialogueIDRookGuardDualWieldingReady       = "rookguard_dual_wielding_initiation_ready_to_turn_in"
	DialogueIDRookGuardDualWieldingCompleted   = "rookguard_dual_wielding_initiation_completed"
)

func dualWieldingAcquisitionContent() contentDefinitions {
	brotherQuest := QuestDefinition{
		QuestID:      QuestIDRookGuardBrothersErrand,
		Title:        "Brother's Errand",
		Description:  "Speak with Crys, then return to the Dual Wielding Instructor's Brother.",
		QuestGiverID: NPCIDRookGuardDualWieldingInstructorBrother,
		Requirements: []QuestRequirementDefinition{
			{
				RequirementID: QuestRequirementIDSpeakWithCrysForInstructorBrother,
				Type:          QuestRequirementTypeTalkToNPC,
				TargetID:      NPCIDRookGuardCrys,
				RequiredCount: 1,
				Text:          "Speak with Crys.",
			},
			{
				RequirementID: QuestRequirementIDReturnToInstructorBrother,
				Type:          QuestRequirementTypeReturnToQuestGiver,
				TargetID:      NPCIDRookGuardDualWieldingInstructorBrother,
				RequiredCount: 1,
				Text:          "Return to the Dual Wielding Instructor's Brother.",
			},
		},
		RewardExperience: 25,
		RewardItems: []QuestItemRewardDefinition{{
			ItemID: ItemIDDualCoin, Quantity: 1,
		}},
	}
	dualWieldingQuest := QuestDefinition{
		QuestID:      QuestIDRookGuardDualWieldingInitiation,
		Title:        "Dual Wielding Initiation",
		Description:  "Speak with the Melee Weapons Instructor, then return to the Dual Wielding Instructor.",
		QuestGiverID: NPCIDRookGuardDualWieldingInstructor,
		Requirements: []QuestRequirementDefinition{
			{
				RequirementID: QuestRequirementIDSpeakWithMeleeForDualWielding,
				Type:          QuestRequirementTypeTalkToNPC,
				TargetID:      NPCIDRookGuardMeleeWeaponsInstructor,
				RequiredCount: 1,
				Text:          "Speak with the Melee Weapons Instructor.",
			},
			{
				RequirementID: QuestRequirementIDReturnToDualWieldingInstructor,
				Type:          QuestRequirementTypeReturnToQuestGiver,
				TargetID:      NPCIDRookGuardDualWieldingInstructor,
				RequiredCount: 1,
				Text:          "Return to the Dual Wielding Instructor.",
			},
		},
		RevealItemRequirements: []QuestRevealItemRequirementDefinition{{
			ItemID:              ItemIDDualCoin,
			RequiredQuantity:    1,
			ConsumeOnAcceptance: true,
		}},
		RewardExperience:   25,
		RewardLearnedSkill: SkillIDDualWielding,
	}

	brother := NPCDefinition{
		NPCID:                NPCIDRookGuardDualWieldingInstructorBrother,
		Name:                 "Dual Wielding Instructor's Brother",
		BodyRadius:           .35,
		InteractionDistance:  1,
		VisualID:             NPCIDRookGuardDualWieldingInstructorBrother,
		InteractionType:      NPCInteractionTypeQuestDialogue,
		InteractionContentID: DialogueGroupIDRookGuardDualWieldingInstructorBrother,
	}
	instructor := NPCDefinition{
		NPCID:                NPCIDRookGuardDualWieldingInstructor,
		Name:                 "Dual Wielding Instructor",
		BodyRadius:           .35,
		InteractionDistance:  1,
		VisualID:             NPCIDRookGuardDualWieldingInstructor,
		InteractionType:      NPCInteractionTypeQuestDialogue,
		InteractionContentID: DialogueGroupIDRookGuardDualWieldingInstructor,
	}

	falseValue := false
	brotherAcceptSuccess := 1
	brotherCompleteSuccess := 1
	instructorAcceptSuccess := 1
	instructorCompleteSuccess := 1
	dialogues := []DialogueDefinition{
		{
			ID: DialogueIDRookGuardInstructorBrotherOffer, SpeakerName: brother.Name,
			Pages: []DialoguePageDefinition{
				{
					Text:      "I need you to speak with Crys. Return when you are done.",
					AllowBack: &falseValue,
					TaskStatus: &DialogueTaskStatusDefinition{
						Title: brotherQuest.Title, Description: brotherQuest.Description,
					},
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "accept_rookguard_brothers_errand",
						Label:    "Accept quest",
						Action: &DialogueActionDefinition{
							Type: DialogueActionTypeAcceptQuest, QuestID: brotherQuest.QuestID,
							SuccessPageIndex: &brotherAcceptSuccess,
						},
					}},
				},
				{Text: "Come back after you speak with Crys.", AllowBack: &falseValue},
			},
		},
		{
			ID: DialogueIDRookGuardInstructorBrotherActive, SpeakerName: brother.Name,
			Pages: []DialoguePageDefinition{{Text: "Your current objective: " + currentObjectiveMarker}},
		},
		{
			ID: DialogueIDRookGuardInstructorBrotherReady, SpeakerName: brother.Name,
			Pages: []DialoguePageDefinition{
				{
					Text:      "You completed Brother's Errand. Complete the quest to receive your reward.",
					AllowBack: &falseValue,
					TaskStatus: &DialogueTaskStatusDefinition{
						Title: brotherQuest.Title, Description: brotherQuest.Description,
					},
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "complete_rookguard_brothers_errand",
						Label:    "Complete quest",
						Action: &DialogueActionDefinition{
							Type: DialogueActionTypeCompleteQuest, QuestID: brotherQuest.QuestID,
							SuccessPageIndex: &brotherCompleteSuccess,
						},
					}},
				},
				{Text: "Take this coin. You receive a Dual Coin and 25 experience.", AllowBack: &falseValue},
			},
		},
		{
			ID: DialogueIDRookGuardInstructorBrotherCompleted, SpeakerName: brother.Name,
			Pages: []DialoguePageDefinition{{Text: "Keep the coin safe."}},
		},
		{
			ID: DialogueIDRookGuardDualWieldingUnavailable, SpeakerName: instructor.Name,
			Pages: []DialoguePageDefinition{{Text: "I have nothing to say to you."}},
		},
		{
			ID: DialogueIDRookGuardDualWieldingOffer, SpeakerName: instructor.Name,
			Pages: []DialoguePageDefinition{
				{
					Text:      "That coin has meaning. Speak with the Melee Weapons Instructor, then return to me.",
					AllowBack: &falseValue,
					TaskStatus: &DialogueTaskStatusDefinition{
						Title: dualWieldingQuest.Title, Description: dualWieldingQuest.Description,
					},
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "accept_rookguard_dual_wielding_initiation",
						Label:    "Accept lesson",
						Action: &DialogueActionDefinition{
							Type: DialogueActionTypeAcceptQuest, QuestID: dualWieldingQuest.QuestID,
							SuccessPageIndex: &instructorAcceptSuccess,
						},
					}},
				},
				{Text: "Return after you speak with the Melee Weapons Instructor.", AllowBack: &falseValue},
			},
		},
		{
			ID: DialogueIDRookGuardDualWieldingActive, SpeakerName: instructor.Name,
			Pages: []DialoguePageDefinition{{Text: "Your unfinished objectives: " + currentObjectivesMarker}},
		},
		{
			ID: DialogueIDRookGuardDualWieldingReady, SpeakerName: instructor.Name,
			Pages: []DialoguePageDefinition{
				{
					Text:      "You completed " + questTitleMarker + ". Complete the lesson to learn " + skillNameMarker + " and receive 25 experience.",
					AllowBack: &falseValue,
					TaskStatus: &DialogueTaskStatusDefinition{
						Title: dualWieldingQuest.Title, Description: dualWieldingQuest.Description,
					},
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "complete_rookguard_dual_wielding_initiation",
						Label:    "Complete lesson",
						Action: &DialogueActionDefinition{
							Type: DialogueActionTypeCompleteQuest, QuestID: dualWieldingQuest.QuestID,
							SuccessPageIndex: &instructorCompleteSuccess,
						},
					}},
				},
				{Text: "You have learned Dual Wielding.", AllowBack: &falseValue},
			},
		},
		{
			ID: DialogueIDRookGuardDualWieldingCompleted, SpeakerName: instructor.Name,
			Pages: []DialoguePageDefinition{{Text: "You have learned Dual Wielding."}},
		},
	}

	brotherSet := DialogueSetDefinition{
		ID: DialogueSetIDRookGuardDualWieldingInstructorBrother, QuestID: brotherQuest.QuestID,
		OfferDialogueID:     DialogueIDRookGuardInstructorBrotherOffer,
		ActiveDialogueID:    DialogueIDRookGuardInstructorBrotherActive,
		ReadyDialogueID:     DialogueIDRookGuardInstructorBrotherReady,
		CompletedDialogueID: DialogueIDRookGuardInstructorBrotherCompleted,
	}
	instructorSet := DialogueSetDefinition{
		ID: DialogueSetIDRookGuardDualWieldingInstructor, QuestID: dualWieldingQuest.QuestID,
		OfferDialogueID:     DialogueIDRookGuardDualWieldingOffer,
		ActiveDialogueID:    DialogueIDRookGuardDualWieldingActive,
		ReadyDialogueID:     DialogueIDRookGuardDualWieldingReady,
		CompletedDialogueID: DialogueIDRookGuardDualWieldingCompleted,
	}
	return contentDefinitions{
		quests:       []QuestDefinition{brotherQuest, dualWieldingQuest},
		npcs:         []NPCDefinition{brother, instructor},
		dialogues:    dialogues,
		dialogueSets: []DialogueSetDefinition{brotherSet, instructorSet},
		dialogueGroups: []QuestDialogueGroupDefinition{
			{
				ID:                     DialogueGroupIDRookGuardDualWieldingInstructorBrother,
				QuestGiverID:           brother.NPCID,
				LessonSetIDs:           []string{brotherSet.ID},
				OfferDialogueID:        brotherSet.OfferDialogueID,
				AllCompletedDialogueID: brotherSet.CompletedDialogueID,
			},
			{
				ID:                     DialogueGroupIDRookGuardDualWieldingInstructor,
				QuestGiverID:           instructor.NPCID,
				LessonSetIDs:           []string{instructorSet.ID},
				OfferDialogueID:        instructorSet.OfferDialogueID,
				AllCompletedDialogueID: instructorSet.CompletedDialogueID,
				UnavailableDialogueID:  DialogueIDRookGuardDualWieldingUnavailable,
			},
		},
	}
}
