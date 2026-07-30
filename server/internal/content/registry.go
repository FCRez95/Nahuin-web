package content

import (
	"fmt"
	"strings"
)

type Registry struct {
	items                *ItemRegistry
	quests               *QuestRegistry
	npcs                 *NPCRegistry
	dialogues            *DialogueRegistry
	informationDialogues *InformationDialogueRegistry
	actionDialogues      *ActionDialogueRegistry
	merchants            *MerchantRegistry
}

type contentDefinitions struct {
	items                []ItemDefinition
	quests               []QuestDefinition
	npcs                 []NPCDefinition
	dialogues            []DialogueDefinition
	dialogueSets         []DialogueSetDefinition
	dialogueGroups       []QuestDialogueGroupDefinition
	informationDialogues []InformationDialogueDefinition
	actionDialogues      []ActionDialogueDefinition
	merchants            []MerchantDefinition
}

func mergeContentDefinitions(sources ...contentDefinitions) contentDefinitions {
	var merged contentDefinitions
	for _, source := range sources {
		merged.items = append(merged.items, source.items...)
		merged.quests = append(merged.quests, source.quests...)
		merged.npcs = append(merged.npcs, source.npcs...)
		merged.dialogues = append(merged.dialogues, source.dialogues...)
		merged.dialogueSets = append(merged.dialogueSets, source.dialogueSets...)
		merged.dialogueGroups = append(merged.dialogueGroups, source.dialogueGroups...)
		merged.informationDialogues = append(merged.informationDialogues, source.informationDialogues...)
		merged.actionDialogues = append(merged.actionDialogues, source.actionDialogues...)
		merged.merchants = append(merged.merchants, source.merchants...)
	}
	return merged
}

func NewRegistry(
	itemDefinitions []ItemDefinition,
	questDefinitions []QuestDefinition,
	npcDefinitions []NPCDefinition,
	dialogueDefinitions []DialogueDefinition,
	dialogueSetDefinitions []DialogueSetDefinition,
	dialogueGroupDefinitions []QuestDialogueGroupDefinition,
	informationDialogueDefinitions []InformationDialogueDefinition,
	actionDialogueDefinitions []ActionDialogueDefinition,
	merchantDefinitions []MerchantDefinition,
) (*Registry, error) {
	items, err := NewItemRegistry(itemDefinitions)
	if err != nil {
		return nil, fmt.Errorf("item registry: %w", err)
	}
	quests, err := NewQuestRegistry(questDefinitions)
	if err != nil {
		return nil, fmt.Errorf("quest registry: %w", err)
	}
	npcs, err := NewNPCRegistry(npcDefinitions)
	if err != nil {
		return nil, fmt.Errorf("NPC registry: %w", err)
	}
	dialogues, err := NewDialogueRegistry(dialogueDefinitions, dialogueSetDefinitions, dialogueGroupDefinitions)
	if err != nil {
		return nil, fmt.Errorf("dialogue registry: %w", err)
	}
	informationDialogues, err := NewInformationDialogueRegistry(informationDialogueDefinitions)
	if err != nil {
		return nil, fmt.Errorf("information dialogue registry: %w", err)
	}
	actionDialogues, err := NewActionDialogueRegistry(actionDialogueDefinitions)
	if err != nil {
		return nil, fmt.Errorf("action dialogue registry: %w", err)
	}
	merchants, err := NewMerchantRegistry(merchantDefinitions)
	if err != nil {
		return nil, fmt.Errorf("merchant registry: %w", err)
	}

	registry := &Registry{
		items: items, quests: quests, npcs: npcs, dialogues: dialogues,
		informationDialogues: informationDialogues, actionDialogues: actionDialogues,
		merchants: merchants,
	}
	if err := registry.validateCrossReferences(); err != nil {
		return nil, err
	}
	return registry, nil
}

func NewDefaultRegistry() (*Registry, error) {
	definitions := mergeContentDefinitions(
		itemContent(),
		gatewayCrystalContent(),
		informationContent(),
		instructorContent(),
		dualWieldingAcquisitionContent(),
		actionContent(),
		merchantContent(),
	)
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
		return nil, err
	}
	if err := validateMonsterLootTables(MonsterLootTables, registry.Items()); err != nil {
		return nil, fmt.Errorf("monster loot tables: %w", err)
	}
	return registry, nil
}

func (registry *Registry) Items() *ItemRegistry {
	if registry == nil {
		return nil
	}
	return registry.items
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

func (registry *Registry) ActionDialogues() *ActionDialogueRegistry {
	if registry == nil {
		return nil
	}
	return registry.actionDialogues
}

func (registry *Registry) Merchants() *MerchantRegistry {
	if registry == nil {
		return nil
	}
	return registry.merchants
}

func (registry *Registry) NPCOffersAction(npcID string, actionID NPCActionID) bool {
	if registry == nil || registry.npcs == nil || registry.actionDialogues == nil || !actionID.Valid() {
		return false
	}
	npc, ok := registry.npcs.Get(npcID)
	if !ok || npc.InteractionType != NPCInteractionTypeActionDialogue {
		return false
	}
	dialogue, ok := registry.actionDialogues.Get(npc.InteractionContentID)
	if !ok {
		return false
	}
	for _, page := range dialogue.Pages {
		for _, choice := range page.Choices {
			if choice.Action != nil && choice.Action.ActionID == actionID {
				return true
			}
		}
	}
	return false
}

func (registry *Registry) validateCrossReferences() error {
	questSetIDs := make(map[string][]string)
	for _, set := range registry.dialogues.Sets() {
		questSetIDs[set.QuestID] = append(questSetIDs[set.QuestID], set.ID)
	}
	setGroupIDs := make(map[string][]string)
	for _, group := range registry.dialogues.Groups() {
		for _, setID := range group.LessonSetIDs {
			setGroupIDs[setID] = append(setGroupIDs[setID], group.ID)
		}
	}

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
		for _, itemID := range quest.AcceptanceItemIDs {
			if _, ok := registry.items.Get(itemID); !ok {
				return fmt.Errorf("quest %q references missing acceptance item %q", quest.QuestID, itemID)
			}
		}
		for _, requirement := range quest.RevealItemRequirements {
			if _, ok := registry.items.Get(requirement.ItemID); !ok {
				return fmt.Errorf("quest %q references missing reveal item %q", quest.QuestID, requirement.ItemID)
			}
		}
		for _, reward := range quest.RewardItems {
			if _, ok := registry.items.Get(reward.ItemID); !ok {
				return fmt.Errorf("quest %q references missing reward item %q", quest.QuestID, reward.ItemID)
			}
		}
		if len(quest.RevealItemRequirements) == 0 {
			continue
		}
		setIDs := questSetIDs[quest.QuestID]
		if len(setIDs) != 1 {
			return fmt.Errorf("reveal-gated quest %q must have exactly one dialogue set, got %d", quest.QuestID, len(setIDs))
		}
		groupIDs := setGroupIDs[setIDs[0]]
		if len(groupIDs) != 1 {
			return fmt.Errorf("reveal-gated quest %q dialogue set %q must belong to exactly one group, got %d", quest.QuestID, setIDs[0], len(groupIDs))
		}
		group, ok := registry.dialogues.Group(groupIDs[0])
		if !ok {
			return fmt.Errorf("reveal-gated quest %q references missing dialogue group %q", quest.QuestID, groupIDs[0])
		}
		if len(group.LessonSetIDs) != 1 {
			return fmt.Errorf("reveal-gated quest %q dialogue group %q must contain exactly one set", quest.QuestID, group.ID)
		}
		if group.QuestGiverID != quest.QuestGiverID {
			return fmt.Errorf("reveal-gated quest %q dialogue group %q belongs to giver %q", quest.QuestID, group.ID, group.QuestGiverID)
		}
		giver, ok := registry.npcs.Get(quest.QuestGiverID)
		if !ok || giver.InteractionType != NPCInteractionTypeQuestDialogue || giver.InteractionContentID != group.ID {
			return fmt.Errorf("reveal-gated quest %q dialogue group %q is not owned by giver %q", quest.QuestID, group.ID, quest.QuestGiverID)
		}
		if err := registry.validateUnavailableDialogue(group); err != nil {
			return err
		}
	}

	for _, npc := range registry.npcs.All() {
		switch npc.InteractionType {
		case NPCInteractionTypeQuestDialogue:
			group, ok := registry.dialogues.Group(npc.InteractionContentID)
			if !ok {
				return fmt.Errorf("NPC %q references missing dialogue group %q", npc.NPCID, npc.InteractionContentID)
			}
			if group.QuestGiverID != npc.NPCID {
				return fmt.Errorf("NPC %q dialogue group %q belongs to quest giver %q", npc.NPCID, group.ID, group.QuestGiverID)
			}
		case NPCInteractionTypeInformationDialogue:
			if _, ok := registry.informationDialogues.Get(npc.InteractionContentID); !ok {
				return fmt.Errorf("NPC %q references missing information dialogue %q", npc.NPCID, npc.InteractionContentID)
			}
		case NPCInteractionTypeActionDialogue:
			dialogue, ok := registry.actionDialogues.Get(npc.InteractionContentID)
			if !ok {
				return fmt.Errorf("NPC %q references missing action dialogue %q", npc.NPCID, npc.InteractionContentID)
			}
			actionCount := 0
			for _, page := range dialogue.Pages {
				for _, choice := range page.Choices {
					if choice.Action != nil {
						actionCount++
						if !choice.Action.ActionID.Valid() {
							return fmt.Errorf("NPC %q action dialogue %q contains invalid action %q", npc.NPCID, dialogue.ID, choice.Action.ActionID)
						}
					}
				}
			}
			if actionCount == 0 {
				return fmt.Errorf("NPC %q action dialogue %q contains no actions", npc.NPCID, dialogue.ID)
			}
		case NPCInteractionTypeMerchant:
			if _, ok := registry.merchants.Get(npc.InteractionContentID); !ok {
				return fmt.Errorf("NPC %q references missing merchant %q", npc.NPCID, npc.InteractionContentID)
			}
		default:
			return fmt.Errorf("NPC %q has unsupported interaction type %q", npc.NPCID, npc.InteractionType)
		}
	}

	for _, merchant := range registry.merchants.All() {
		for _, item := range merchant.Items {
			if _, ok := registry.items.Get(item.ItemID); !ok {
				return fmt.Errorf("merchant %q references missing item %q", merchant.ID, item.ItemID)
			}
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
				dialogue, _ := registry.dialogues.Get(dialogueID)
				if strings.Contains(dialogue.Pages[0].Text, currentObjectivesMarker) {
					replacements = map[string]string{"currentObjectives": "Continue your quest."}
				} else {
					replacements = map[string]string{"currentObjective": "Continue your quest."}
				}
			}
			if variants[variantIndex] == DialogueVariantReadyToTurnIn {
				dialogue, _ := registry.dialogues.Get(dialogueID)
				replacements = map[string]string{}
				if strings.Contains(dialogue.Pages[0].Text, questTitleMarker) {
					replacements["questTitle"] = quest.Title
				}
				if strings.Contains(dialogue.Pages[0].Text, skillNameMarker) {
					skillName, ok := SkillDisplayName(quest.RewardLearnedSkill)
					if !ok {
						return fmt.Errorf("dialogue set %q cannot display reward skill %q", set.ID, quest.RewardLearnedSkill)
					}
					replacements["skillName"] = skillName
				}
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
						if variantIndex == 0 && choice.Action.Type == DialogueActionTypeAcceptQuest {
							continue
						}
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
	for _, group := range registry.dialogues.Groups() {
		giver, ok := registry.npcs.Get(group.QuestGiverID)
		if !ok || giver.InteractionType != NPCInteractionTypeQuestDialogue || giver.InteractionContentID != group.ID {
			return fmt.Errorf("dialogue group %q is not owned by its giver %q", group.ID, group.QuestGiverID)
		}
		offer, _ := registry.dialogues.Get(group.OfferDialogueID)
		gated := false
		for lessonIndex, setID := range group.LessonSetIDs {
			set, _ := registry.dialogues.Set(setID)
			quest, ok := registry.quests.Get(set.QuestID)
			if !ok {
				return fmt.Errorf("dialogue group %q references missing quest %q", group.ID, set.QuestID)
			}
			if quest.QuestGiverID != group.QuestGiverID {
				return fmt.Errorf("dialogue group %q lesson %q belongs to giver %q", group.ID, quest.QuestID, quest.QuestGiverID)
			}
			if len(quest.RevealItemRequirements) > 0 {
				gated = true
			}
			if len(group.LessonSetIDs) > 1 {
				skillName, ok := SkillDisplayName(quest.RewardLearnedSkill)
				if !ok || offer.Pages[0].Choices[lessonIndex].Label != skillName {
					return fmt.Errorf("dialogue group %q lesson %q has invalid selection label", group.ID, quest.QuestID)
				}
			}
		}
		if gated {
			if err := registry.validateUnavailableDialogue(group); err != nil {
				return err
			}
		} else if group.UnavailableDialogueID != "" {
			return fmt.Errorf("non-gated dialogue group %q cannot define unavailable dialogue %q", group.ID, group.UnavailableDialogueID)
		}
	}
	return nil
}

func (registry *Registry) validateUnavailableDialogue(group QuestDialogueGroupDefinition) error {
	if group.UnavailableDialogueID == "" {
		return fmt.Errorf("reveal-gated dialogue group %q must define an unavailable dialogue", group.ID)
	}
	dialogue, ok := registry.dialogues.Get(group.UnavailableDialogueID)
	if !ok {
		return fmt.Errorf("dialogue group %q references missing unavailable dialogue %q", group.ID, group.UnavailableDialogueID)
	}
	ordinaryIDs := map[string]struct{}{
		group.OfferDialogueID:        {},
		group.AllCompletedDialogueID: {},
	}
	for _, setID := range group.LessonSetIDs {
		set, ok := registry.dialogues.Set(setID)
		if !ok {
			continue
		}
		ordinaryIDs[set.OfferDialogueID] = struct{}{}
		ordinaryIDs[set.ActiveDialogueID] = struct{}{}
		ordinaryIDs[set.ReadyDialogueID] = struct{}{}
		ordinaryIDs[set.CompletedDialogueID] = struct{}{}
	}
	if _, aliased := ordinaryIDs[group.UnavailableDialogueID]; aliased {
		return fmt.Errorf("dialogue group %q unavailable dialogue %q aliases an ordinary dialogue", group.ID, group.UnavailableDialogueID)
	}
	if len(dialogue.Pages) != 1 {
		return fmt.Errorf("dialogue group %q unavailable dialogue must contain exactly one page", group.ID)
	}
	page := dialogue.Pages[0]
	if page.AllowBack != nil || page.TaskStatus != nil || len(page.Choices) != 0 || hasDialoguePlaceholder(page.Text) {
		return fmt.Errorf("dialogue group %q unavailable dialogue must contain one inert page", group.ID)
	}
	return nil
}
