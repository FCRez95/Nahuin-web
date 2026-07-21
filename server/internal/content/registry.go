package content

import "fmt"

type Registry struct {
	quests    *QuestRegistry
	npcs      *NPCRegistry
	dialogues *DialogueRegistry
}

func NewRegistry(
	questDefinitions []QuestDefinition,
	npcDefinitions []NPCDefinition,
	dialogueDefinitions []DialogueDefinition,
	dialogueSetDefinitions []DialogueSetDefinition,
) (*Registry, error) {
	quests, err := NewQuestRegistry(questDefinitions)
	if err != nil {
		return nil, fmt.Errorf("quest registry: %w", err)
	}
	npcs, err := NewNPCRegistry(npcDefinitions)
	if err != nil {
		return nil, fmt.Errorf("NPC registry: %w", err)
	}
	dialogues, err := NewDialogueRegistry(dialogueDefinitions, dialogueSetDefinitions)
	if err != nil {
		return nil, fmt.Errorf("dialogue registry: %w", err)
	}

	registry := &Registry{quests: quests, npcs: npcs, dialogues: dialogues}
	if err := registry.validateCrossReferences(); err != nil {
		return nil, err
	}
	return registry, nil
}

func NewDefaultRegistry() (*Registry, error) {
	quest := QuestDefinition{
		QuestID:      QuestIDRookGuardFirstStepsBeyondStone,
		Title:        "First Steps Beyond Stone",
		Description:  "Speak with Crys, the guide for this new stage of the Crystal trials, to learn more about this zone, then return to the RookGuard Gateway Crystal.",
		QuestGiverID: NPCIDRookGuardGatewayCrystal,
		Requirements: []QuestRequirementDefinition{
			{RequirementID: QuestRequirementIDSpeakWithCrys, Type: QuestRequirementTypeTalkToNPC, TargetID: QuestTargetIDRookGuardCrys, RequiredCount: 1, Text: "Speak with Crys and learn more about this zone."},
			{RequirementID: QuestRequirementIDReturnToGatewayCrystal, Type: QuestRequirementTypeReturnToQuestGiver, TargetID: NPCIDRookGuardGatewayCrystal, RequiredCount: 1, Text: "Return to the RookGuard Gateway Crystal."},
		},
		Rewards: QuestRewardDefinition{Experience: 25},
	}
	npc := NPCDefinition{
		NPCID:               NPCIDRookGuardGatewayCrystal,
		Name:                "RookGuard Gateway Crystal",
		BodyRadius:          0.35,
		InteractionDistance: 6,
		VisualID:            NPCIDRookGuardGatewayCrystal,
		DialogueSetID:       DialogueSetIDRookGuardGatewayCrystal,
	}
	allowBack := false
	action := &DialogueActionDefinition{Type: DialogueActionTypeAcceptQuest, QuestID: QuestIDRookGuardFirstStepsBeyondStone}
	dialogues := []DialogueDefinition{
		{
			ID: DialogueIDRookGuardGatewayOffer, SpeakerName: npc.Name,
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
						Action:   action,
					}},
				},
				{Text: "Quest accepted. Open the Menu button, then choose the Quests tab. Active Quests shows what you are doing now; Quest History records quests you have completed.", AllowBack: &allowBack},
			},
		},
		{ID: DialogueIDRookGuardGatewayActive, SpeakerName: npc.Name, Pages: []DialoguePageDefinition{{Text: "Your current objective: " + currentObjectiveMarker}}},
		{ID: DialogueIDRookGuardGatewayReady, SpeakerName: npc.Name, Pages: []DialoguePageDefinition{{Text: "Your objectives are complete."}}},
		{ID: DialogueIDRookGuardGatewayCompleted, SpeakerName: npc.Name, Pages: []DialoguePageDefinition{{Text: "First Steps Beyond Stone is complete."}}},
	}
	set := DialogueSetDefinition{
		ID:                  DialogueSetIDRookGuardGatewayCrystal,
		QuestID:             quest.QuestID,
		OfferDialogueID:     DialogueIDRookGuardGatewayOffer,
		ActiveDialogueID:    DialogueIDRookGuardGatewayActive,
		ReadyDialogueID:     DialogueIDRookGuardGatewayReady,
		CompletedDialogueID: DialogueIDRookGuardGatewayCompleted,
	}
	return NewRegistry([]QuestDefinition{quest}, []NPCDefinition{npc}, dialogues, []DialogueSetDefinition{set})
}

func (registry *Registry) Quests() *QuestRegistry {
	if registry == nil {
		return nil
	}
	return registry.quests
}

func (registry *Registry) NPCs() *NPCRegistry {
	if registry == nil {
		return nil
	}
	return registry.npcs
}

func (registry *Registry) Dialogues() *DialogueRegistry {
	if registry == nil {
		return nil
	}
	return registry.dialogues
}

func (registry *Registry) validateCrossReferences() error {
	for _, quest := range registry.quests.All() {
		if _, ok := registry.npcs.Get(quest.QuestGiverID); !ok {
			return fmt.Errorf("quest %q references missing giver %q", quest.QuestID, quest.QuestGiverID)
		}
		for _, requirement := range quest.Requirements {
			switch requirement.Type {
			case QuestRequirementTypeReturnToQuestGiver:
				if requirement.TargetID != quest.QuestGiverID {
					return fmt.Errorf("quest %q return requirement %q targets %q instead of giver %q", quest.QuestID, requirement.RequirementID, requirement.TargetID, quest.QuestGiverID)
				}
				if _, ok := registry.npcs.Get(requirement.TargetID); !ok {
					return fmt.Errorf("quest %q return requirement %q references missing NPC %q", quest.QuestID, requirement.RequirementID, requirement.TargetID)
				}
			case QuestRequirementTypeTalkToNPC:
				if requirement.TargetID == QuestTargetIDRookGuardCrys {
					continue
				}
				if _, ok := registry.npcs.Get(requirement.TargetID); !ok {
					return fmt.Errorf("quest %q talk requirement %q references missing NPC %q", quest.QuestID, requirement.RequirementID, requirement.TargetID)
				}
			}
		}
	}

	for _, npc := range registry.npcs.All() {
		set, ok := registry.dialogues.Set(npc.DialogueSetID)
		if !ok {
			return fmt.Errorf("NPC %q references missing dialogue set %q", npc.NPCID, npc.DialogueSetID)
		}
		quest, ok := registry.quests.Get(set.QuestID)
		if !ok {
			return fmt.Errorf("dialogue set %q references missing quest %q", set.ID, set.QuestID)
		}
		if quest.QuestGiverID != npc.NPCID {
			return fmt.Errorf("NPC %q dialogue set %q belongs to quest giver %q", npc.NPCID, set.ID, quest.QuestGiverID)
		}
	}

	for _, set := range registry.dialogues.Sets() {
		quest, ok := registry.quests.Get(set.QuestID)
		if !ok {
			return fmt.Errorf("dialogue set %q references missing quest %q", set.ID, set.QuestID)
		}
		variantIDs := []string{set.OfferDialogueID, set.ActiveDialogueID, set.ReadyDialogueID, set.CompletedDialogueID}
		variants := []DialogueVariant{DialogueVariantOffer, DialogueVariantActive, DialogueVariantReadyToTurnIn, DialogueVariantCompleted}
		acceptanceActions := 0
		for variantIndex, dialogueID := range variantIDs {
			dialogue, ok := registry.dialogues.Get(dialogueID)
			if !ok {
				return fmt.Errorf("dialogue set %q references missing dialogue %q", set.ID, dialogueID)
			}
			var replacements map[string]string
			if variants[variantIndex] == DialogueVariantActive {
				replacements = map[string]string{"currentObjective": "Continue your quest."}
			}
			if _, err := registry.dialogues.Resolve(set.ID, variants[variantIndex], replacements); err != nil {
				return fmt.Errorf("dialogue set %q cannot resolve %s variant: %w", set.ID, variants[variantIndex], err)
			}
			for pageIndex, page := range dialogue.Pages {
				for _, choice := range page.Choices {
					if choice.Action == nil || choice.Action.Type != DialogueActionTypeAcceptQuest {
						continue
					}
					if choice.Action.QuestID != quest.QuestID {
						return fmt.Errorf("dialogue %q acceptance action references quest %q instead of %q", dialogue.ID, choice.Action.QuestID, quest.QuestID)
					}
					if variantIndex != 0 {
						return fmt.Errorf("non-offer dialogue %q contains an acceptance action", dialogue.ID)
					}
					if pageIndex == len(dialogue.Pages)-1 {
						return fmt.Errorf("offer dialogue %q acceptance action is on the last page", dialogue.ID)
					}
					acceptanceActions++
				}
			}
		}
		if acceptanceActions != 1 {
			return fmt.Errorf("dialogue set %q offer must contain exactly one acceptance action, got %d", set.ID, acceptanceActions)
		}
	}
	return nil
}
