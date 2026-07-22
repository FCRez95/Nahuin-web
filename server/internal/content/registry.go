package content

import "fmt"

type Registry struct {
	quests               *QuestRegistry
	npcs                 *NPCRegistry
	dialogues            *DialogueRegistry
	informationDialogues *InformationDialogueRegistry
}

func NewRegistry(
	questDefinitions []QuestDefinition,
	npcDefinitions []NPCDefinition,
	dialogueDefinitions []DialogueDefinition,
	dialogueSetDefinitions []DialogueSetDefinition,
	informationDialogueDefinitions []InformationDialogueDefinition,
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
	informationDialogues, err := NewInformationDialogueRegistry(informationDialogueDefinitions)
	if err != nil {
		return nil, fmt.Errorf("information dialogue registry: %w", err)
	}

	registry := &Registry{quests: quests, npcs: npcs, dialogues: dialogues, informationDialogues: informationDialogues}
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
			{RequirementID: QuestRequirementIDSpeakWithCrys, Type: QuestRequirementTypeTalkToNPC, TargetID: NPCIDRookGuardCrys, RequiredCount: 1, Text: "Speak with Crys and learn more about this zone."},
			{RequirementID: QuestRequirementIDReturnToGatewayCrystal, Type: QuestRequirementTypeReturnToQuestGiver, TargetID: NPCIDRookGuardGatewayCrystal, RequiredCount: 1, Text: "Return to the RookGuard Gateway Crystal."},
		},
		Rewards: QuestRewardDefinition{Experience: 25},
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
	crys := NPCDefinition{
		NPCID:                NPCIDRookGuardCrys,
		Name:                 "Crys",
		BodyRadius:           0.35,
		InteractionDistance:  1,
		VisualID:             NPCIDRookGuardCrys,
		InteractionType:      NPCInteractionTypeInformationDialogue,
		InteractionContentID: "rookguard_crys_information",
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
	information := InformationDialogueDefinition{
		ID:           crys.InteractionContentID,
		Title:        "Crys, the Zone Guide",
		Introduction: "I am Crys, a humanoid construct shaped by the RookGuard Gateway Crystal to represent the people you will meet beyond this trial. Ask me about this simulated world and the systems an adventurer must understand.",
		Topics: []InformationDialogueTopicDefinition{
			{TopicID: "rookguard_gateway_crystal", Label: "The Gateway Crystal", Text: "The RookGuard Gateway Crystal creates this trial, gives you its main quests, records your readiness, and judges when you may advance. Return to the central Crystal whenever a quest asks you to report your progress."},
			{TopicID: "people_and_services", Label: "People and services", Text: "As the trial expands, the Crystal will simulate instructors, quartermasters, healers, scouts, and other people who represent roles found in the outside world. Speak with them to learn what service or lesson each one provides."},
			{TopicID: "hunting_areas", Label: "Hunting areas", Text: "This chamber is only the beginning. The Crystal will reveal controlled hunting grounds as your trials advance. Those areas will let you practice targeting, combat, survival, and collecting loot without entering the outside world."},
			{TopicID: "skills", Label: "Skills", Text: "Skills improve through relevant practice. Weapons train their fighting skills, defensive actions train defensive skills, and magic practice develops Magic. Open the Menu to review your current skill levels and experience."},
			{TopicID: "shops_and_equipment", Label: "Shops and equipment", Text: "Future simulated merchants will teach you to compare, buy, and sell equipment. You can already inspect your inventory and equipped items in the Menu; the Crystal will introduce trading when that part of the trial is ready."},
		},
	}
	return NewRegistry([]QuestDefinition{quest}, []NPCDefinition{crystal, crys}, dialogues, []DialogueSetDefinition{set}, []InformationDialogueDefinition{information})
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

func (registry *Registry) InformationDialogues() *InformationDialogueRegistry {
	if registry == nil {
		return nil
	}
	return registry.informationDialogues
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
				if _, ok := registry.npcs.Get(requirement.TargetID); !ok {
					return fmt.Errorf("quest %q talk requirement %q references missing NPC %q", quest.QuestID, requirement.RequirementID, requirement.TargetID)
				}
			}
		}
	}

	for _, npc := range registry.npcs.All() {
		switch npc.InteractionType {
		case NPCInteractionTypeQuestDialogue:
			set, ok := registry.dialogues.Set(npc.InteractionContentID)
			if !ok {
				return fmt.Errorf("NPC %q references missing dialogue set %q", npc.NPCID, npc.InteractionContentID)
			}
			quest, ok := registry.quests.Get(set.QuestID)
			if !ok {
				return fmt.Errorf("dialogue set %q references missing quest %q", set.ID, set.QuestID)
			}
			if quest.QuestGiverID != npc.NPCID {
				return fmt.Errorf("NPC %q dialogue set %q belongs to quest giver %q", npc.NPCID, set.ID, quest.QuestGiverID)
			}
		case NPCInteractionTypeInformationDialogue:
			if _, ok := registry.informationDialogues.Get(npc.InteractionContentID); !ok {
				return fmt.Errorf("NPC %q references missing information dialogue %q", npc.NPCID, npc.InteractionContentID)
			}
		default:
			return fmt.Errorf("NPC %q has unsupported interaction type %q", npc.NPCID, npc.InteractionType)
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
		completionActions := 0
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
					if choice.Action == nil {
						continue
					}
					if choice.Action.QuestID != quest.QuestID {
						return fmt.Errorf("dialogue %q action references quest %q instead of %q", dialogue.ID, choice.Action.QuestID, quest.QuestID)
					}
					switch choice.Action.Type {
					case DialogueActionTypeAcceptQuest:
						if variantIndex != 0 || pageIndex == len(dialogue.Pages)-1 {
							return fmt.Errorf("dialogue %q contains an invalid acceptance action", dialogue.ID)
						}
						acceptanceActions++
					case DialogueActionTypeCompleteQuest:
						if variantIndex != 2 || pageIndex == len(dialogue.Pages)-1 {
							return fmt.Errorf("dialogue %q contains an invalid completion action", dialogue.ID)
						}
						completionActions++
					}
				}
			}
		}
		if acceptanceActions != 1 {
			return fmt.Errorf("dialogue set %q offer must contain exactly one acceptance action, got %d", set.ID, acceptanceActions)
		}
		if completionActions != 1 {
			return fmt.Errorf("dialogue set %q ready variant must contain exactly one completion action, got %d", set.ID, completionActions)
		}
	}
	return nil
}
