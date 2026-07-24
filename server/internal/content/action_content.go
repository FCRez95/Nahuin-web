package content

const (
	NPCIDRookGuardHealer            = "rookguard_healer"
	ActionDialogueIDRookGuardHealer = "rookguard_healer_dialogue"
)

func actionContent() contentDefinitions {
	successPage := 1
	allowBack := false
	return contentDefinitions{
		npcs: []NPCDefinition{{
			NPCID:                NPCIDRookGuardHealer,
			Name:                 "Healer",
			BodyRadius:           0.35,
			InteractionDistance:  1,
			VisualID:             NPCIDRookGuardHealer,
			InteractionType:      NPCInteractionTypeActionDialogue,
			InteractionContentID: ActionDialogueIDRookGuardHealer,
		}},
		actionDialogues: []ActionDialogueDefinition{{
			ID:          ActionDialogueIDRookGuardHealer,
			SpeakerName: "Healer",
			Pages: []ActionDialoguePageDefinition{
				{
					Text: "I am the village Healer. I can restore your health. Would you like to be healed?",
					Choices: []ActionDialogueChoiceDefinition{
						{
							ChoiceID: "accept_healing",
							Label:    "Yes, please!",
							Action: &ActionDialogueActionDefinition{
								ActionID:         NPCActionIDHeal,
								SuccessPageIndex: &successPage,
							},
						},
						{
							ChoiceID:           "decline_healing",
							Label:              "No, thanks",
							ClosesConversation: true,
						},
					},
				},
				{
					Text:      "There, you are fully healed.",
					AllowBack: &allowBack,
				},
			},
		}},
	}
}
