package content

const (
	QuestIDRookGuardFirstStepsBeyondStone    = "rookguard_first_steps_beyond_stone"
	NPCIDRookGuardGatewayCrystal             = "rookguard_gateway_crystal"
	QuestTargetIDRookGuardCrys               = NPCIDRookGuardCrys
	QuestRequirementIDSpeakWithCrys          = "speak_with_crys"
	QuestRequirementIDReturnToGatewayCrystal = "return_to_gateway_crystal"

	DialogueSetIDRookGuardGatewayCrystal = "rookguard_gateway_crystal_dialogues"
	DialogueIDRookGuardGatewayOffer      = "rookguard_gateway_crystal_offer"
	DialogueIDRookGuardGatewayActive     = "rookguard_gateway_crystal_active"
	DialogueIDRookGuardGatewayReady      = "rookguard_gateway_crystal_ready_to_turn_in"
	DialogueIDRookGuardGatewayCompleted  = "rookguard_gateway_crystal_completed"
)

func gatewayCrystalContent() contentDefinitions {
	quest := QuestDefinition{
		QuestID:      QuestIDRookGuardFirstStepsBeyondStone,
		Title:        "First Steps Beyond Stone",
		Description:  "Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal.",
		QuestGiverID: NPCIDRookGuardGatewayCrystal,
		Requirements: []QuestRequirementDefinition{
			{RequirementID: QuestRequirementIDSpeakWithCrys, Type: QuestRequirementTypeTalkToNPC, TargetID: NPCIDRookGuardCrys, RequiredCount: 1, Text: "Speak with Crys and learn more about this zone."},
			{RequirementID: QuestRequirementIDReturnToGatewayCrystal, Type: QuestRequirementTypeReturnToQuestGiver, TargetID: NPCIDRookGuardGatewayCrystal, RequiredCount: 1, Text: "Return to the RookGuard Gateway Crystal."},
		},
		RewardExperience: 25,
	}
	crystal := NPCDefinition{
		NPCID:                NPCIDRookGuardGatewayCrystal,
		Name:                 "RookGuard Gateway Crystal",
		BodyRadius:           0.35,
		InteractionDistance:  6,
		VisualID:             NPCIDRookGuardGatewayCrystal,
		InteractionType:      NPCInteractionTypeQuestDialogue,
		InteractionContentID: DialogueSetIDRookGuardGatewayCrystal,
	}
	allowBack := false
	acceptAction := &DialogueActionDefinition{Type: DialogueActionTypeAcceptQuest, QuestID: QuestIDRookGuardFirstStepsBeyondStone}
	completeAction := &DialogueActionDefinition{Type: DialogueActionTypeCompleteQuest, QuestID: QuestIDRookGuardFirstStepsBeyondStone}
	dialogues := []DialogueDefinition{
		{
			ID: DialogueIDRookGuardGatewayOffer, SpeakerName: crystal.Name,
			Pages: []DialoguePageDefinition{
				{Text: "Welcome, adventurer. You have entered Stage 2 of the RookGuard Gateway Crystal."},
				{Text: "This chamber is a controlled echo of the world beyond. Here, you will learn the main mechanics needed to survive outside the Crystal."},
				{Text: "Your first lesson is quests. A quest gives you an objective, records your progress, and asks you to return when the work is done."},
				{
					Text:      "First Steps Beyond Stone asks you to speak with Crys, the guide for this new stage of the Crystal trials. He can teach you more about this zone. Then return to me for your reward.",
					AllowBack: &allowBack,
					TaskStatus: &DialogueTaskStatusDefinition{
						Title:       quest.Title,
						Description: quest.Description,
					},
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "accept_rookguard_first_steps_beyond_stone",
						Label:    "Accept quest",
						Action:   acceptAction,
					}},
				},
				{Text: "Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed.", AllowBack: &allowBack},
			},
		},
		{ID: DialogueIDRookGuardGatewayActive, SpeakerName: crystal.Name, Pages: []DialoguePageDefinition{{Text: "Your current objective: " + currentObjectiveMarker}}},
		{ID: DialogueIDRookGuardGatewayReady, SpeakerName: crystal.Name, Pages: []DialoguePageDefinition{
			{Text: "Your objectives are complete. Finish First Steps Beyond Stone to receive your reward.", AllowBack: &allowBack, TaskStatus: &DialogueTaskStatusDefinition{Title: quest.Title, Description: "Speak with Crys and return to the RookGuard Gateway Crystal."}, Choices: []DialogueChoiceDefinition{{ChoiceID: "complete_rookguard_first_steps_beyond_stone", Label: "Complete quest", Action: completeAction}}},
			{Text: "First Steps Beyond Stone is complete. You receive 25 experience.", AllowBack: &allowBack},
		}},
		{ID: DialogueIDRookGuardGatewayCompleted, SpeakerName: crystal.Name, Pages: []DialoguePageDefinition{{Text: "First Steps Beyond Stone is complete."}}},
	}
	set := DialogueSetDefinition{
		ID:                  DialogueSetIDRookGuardGatewayCrystal,
		QuestID:             quest.QuestID,
		OfferDialogueID:     DialogueIDRookGuardGatewayOffer,
		ActiveDialogueID:    DialogueIDRookGuardGatewayActive,
		ReadyDialogueID:     DialogueIDRookGuardGatewayReady,
		CompletedDialogueID: DialogueIDRookGuardGatewayCompleted,
	}
	group := QuestDialogueGroupDefinition{
		ID:                     DialogueSetIDRookGuardGatewayCrystal,
		QuestGiverID:           NPCIDRookGuardGatewayCrystal,
		LessonSetIDs:           []string{DialogueSetIDRookGuardGatewayCrystal},
		OfferDialogueID:        DialogueIDRookGuardGatewayOffer,
		AllCompletedDialogueID: DialogueIDRookGuardGatewayCompleted,
	}
	return contentDefinitions{
		quests:         []QuestDefinition{quest},
		npcs:           []NPCDefinition{crystal},
		dialogues:      dialogues,
		dialogueSets:   []DialogueSetDefinition{set},
		dialogueGroups: []QuestDialogueGroupDefinition{group},
	}
}
