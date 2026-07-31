package content

import "testing"

func mustSyntheticRegistry(t testing.TB) *Registry {
	t.Helper()
	registry, err := NewRegistry(syntheticRegistryDefinitions())
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func syntheticRegistryDefinitions() RegistryDefinitions {
	acceptSuccessPage := 4
	completeSuccessPage := 1
	allowBack := false
	quest := QuestDefinition{
		QuestID:          QuestIDRookGuardFirstStepsBeyondStone,
		Title:            "First Steps Beyond Stone",
		Description:      "Speak with Crys and return.",
		QuestGiverID:     NPCIDRookGuardGatewayCrystal,
		RewardExperience: 10,
		Requirements: []QuestRequirementDefinition{
			{
				RequirementID: QuestRequirementIDSpeakWithCrys,
				Type:          QuestRequirementTypeTalkToNPC,
				TargetID:      NPCIDRookGuardCrys,
				RequiredCount: 1,
				Text:          "Speak with Crys.",
			},
			{
				RequirementID: QuestRequirementIDReturnToGatewayCrystal,
				Type:          QuestRequirementTypeReturnToQuestGiver,
				TargetID:      NPCIDRookGuardGatewayCrystal,
				RequiredCount: 1,
				Text:          "Return to the Gateway Crystal.",
			},
		},
	}
	dialogues := []DialogueDefinition{
		{
			ID: DialogueIDRookGuardGatewayOffer, SpeakerName: "Gateway Crystal",
			Pages: []DialoguePageDefinition{
				{Text: "Welcome."},
				{Text: "Crys can guide you."},
				{Text: "Will you help?"},
				{
					Text:      "Speak with Crys.",
					AllowBack: &allowBack,
					TaskStatus: &DialogueTaskStatusDefinition{
						Title:       "First Steps",
						Description: "Speak with Crys and return.",
					},
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "accept",
						Label:    "Accept",
						Action: &DialogueActionDefinition{
							Type:             DialogueActionTypeAcceptQuest,
							QuestID:          quest.QuestID,
							SuccessPageIndex: &acceptSuccessPage,
						},
					}},
				},
				{Text: "Find Crys nearby."},
			},
		},
		{
			ID: DialogueIDRookGuardGatewayActive, SpeakerName: "Gateway Crystal",
			Pages: []DialoguePageDefinition{{
				Text: "Your current objective: {{currentObjective}}",
			}},
		},
		{
			ID: DialogueIDRookGuardGatewayReady, SpeakerName: "Gateway Crystal",
			Pages: []DialoguePageDefinition{
				{
					Text: "You are ready.",
					Choices: []DialogueChoiceDefinition{{
						ChoiceID: "complete",
						Label:    "Complete",
						Action: &DialogueActionDefinition{
							Type:             DialogueActionTypeCompleteQuest,
							QuestID:          quest.QuestID,
							SuccessPageIndex: &completeSuccessPage,
						},
					}},
				},
				{Text: "Well done."},
			},
		},
		{
			ID: DialogueIDRookGuardGatewayCompleted, SpeakerName: "Gateway Crystal",
			Pages: []DialoguePageDefinition{{Text: "The path is open."}},
		},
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
		LessonSetIDs:           []string{set.ID},
		OfferDialogueID:        set.OfferDialogueID,
		AllCompletedDialogueID: set.CompletedDialogueID,
	}
	information := InformationDialogueDefinition{
		ID:           InformationDialogueIDRookGuardCrys,
		Title:        "Crys",
		Introduction: "What do you want to know?",
		Topics: []InformationDialogueTopicDefinition{{
			TopicID: "world",
			Label:   "World",
			Text:    "The world is larger than it first appears.",
		}},
	}
	action := validActionDialogue()
	merchant := validMerchant(MerchantIDRookGuardShopKeeper)

	return RegistryDefinitions{
		Items: []ItemDefinition{
			validEquipmentItem("cloth_hood", EquipmentTypeHelmet, EquipmentSlotHead),
			validEquipmentItem("cloth_tunic", EquipmentTypeChest, EquipmentSlotChest),
			validEquipmentItem("cloth_pants", EquipmentTypeLegs, EquipmentSlotLegs),
			validEquipmentItem("cloth_boots", EquipmentTypeBoots, EquipmentSlotFeet),
			validEquipmentItem("training_axe", EquipmentTypeWeapon, EquipmentSlotMainHand),
			validEquipmentItem("wooden_shield", EquipmentTypeShield, EquipmentSlotOffHand),
		},
		Monsters: []MonsterDefinition{{
			MonsterID: "slime",
			Stats:     validMonsterStats(),
		}},
		MonsterLootTables: []MonsterLootTableDefinition{{MonsterID: "slime"}},
		Quests:            []QuestDefinition{quest},
		NPCs: []NPCDefinition{
			{
				NPCID: NPCIDRookGuardGatewayCrystal, Name: "Gateway Crystal",
				BodyRadius: .35, InteractionDistance: 6, VisualID: "gateway_crystal",
				InteractionType:      NPCInteractionTypeQuestDialogue,
				InteractionContentID: group.ID,
			},
			{
				NPCID: NPCIDRookGuardCrys, Name: "Crys",
				BodyRadius: .35, InteractionDistance: 6, VisualID: "crys",
				InteractionType:      NPCInteractionTypeInformationDialogue,
				InteractionContentID: information.ID,
			},
			{
				NPCID: NPCIDRookGuardHealer, Name: "Healer",
				BodyRadius: .35, InteractionDistance: 6, VisualID: "healer",
				InteractionType:      NPCInteractionTypeActionDialogue,
				InteractionContentID: action.ID,
			},
			{
				NPCID: NPCIDRookGuardShopKeeper, Name: "Shopkeeper",
				BodyRadius: .35, InteractionDistance: 6, VisualID: "shop_keeper",
				InteractionType:      NPCInteractionTypeMerchant,
				InteractionContentID: merchant.ID,
			},
		},
		Dialogues:            dialogues,
		DialogueSets:         []DialogueSetDefinition{set},
		DialogueGroups:       []QuestDialogueGroupDefinition{group},
		InformationDialogues: []InformationDialogueDefinition{information},
		ActionDialogues:      []ActionDialogueDefinition{action},
		Merchants:            []MerchantDefinition{merchant},
	}
}
