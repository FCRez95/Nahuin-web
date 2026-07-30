package interaction

import (
	"errors"
	"fmt"
	"strings"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
	"nahuin/server/internal/questflow"
	"nahuin/server/internal/world"
)

var (
	ErrNPCNotFound = errors.New("NPC not found")
	ErrWrongZone   = errors.New("NPC is in another zone")
	ErrOutOfRange  = errors.New("NPC is out of range")
)

type Result struct {
	NPC         protocol.NPCSnapshot
	Interaction protocol.NPCInteractionPayload
}

type Service struct {
	Registry *content.Registry
}

func (service Service) Interact(player world.RuntimePlayer, npc world.RuntimeNPC) (Result, error) {
	npcDefinition, err := service.Validate(player, npc)
	if err != nil {
		return Result{}, err
	}
	return service.Resolve(npc, npcDefinition, player)
}

func (service Service) Validate(player world.RuntimePlayer, npc world.RuntimeNPC) (content.NPCDefinition, error) {
	if service.Registry == nil || service.Registry.NPCs() == nil {
		return content.NPCDefinition{}, fmt.Errorf("content registry is unavailable")
	}
	npcDefinition, ok := service.Registry.NPCs().Get(npc.NPCID)
	if !ok {
		return content.NPCDefinition{}, ErrNPCNotFound
	}
	if player.ZoneID == "" || player.ZoneID != npc.ZoneID {
		return content.NPCDefinition{}, ErrWrongZone
	}
	if world.DistanceBetween(player.Position, npc.Position) > npcDefinition.InteractionDistance {
		return content.NPCDefinition{}, ErrOutOfRange
	}
	return npcDefinition, nil
}

func (service Service) Resolve(npc world.RuntimeNPC, npcDefinition content.NPCDefinition, player world.RuntimePlayer) (Result, error) {
	if service.Registry == nil || service.Registry.NPCs() == nil || service.Registry.Dialogues() == nil ||
		service.Registry.ActionDialogues() == nil || service.Registry.InformationDialogues() == nil ||
		service.Registry.Quests() == nil || service.Registry.Merchants() == nil {
		return Result{}, fmt.Errorf("content registry is unavailable")
	}
	npcSnapshot, err := protocol.NPCToSnapshot(service.Registry, npc)
	if err != nil {
		return Result{}, err
	}
	switch npcDefinition.InteractionType {
	case content.NPCInteractionTypeQuestDialogue:
		interaction, err := service.resolveQuestDialogue(npcDefinition, player)
		if err != nil {
			return Result{}, err
		}
		return Result{NPC: npcSnapshot, Interaction: interaction}, nil
	case content.NPCInteractionTypeInformationDialogue:
		definition, ok := service.Registry.InformationDialogues().Get(npcDefinition.InteractionContentID)
		if !ok {
			return Result{}, fmt.Errorf("NPC %q references missing information dialogue %q", npc.NPCID, npcDefinition.InteractionContentID)
		}
		information := protocol.InformationDialogueToPayload(definition)
		return Result{NPC: npcSnapshot, Interaction: protocol.NPCInteractionPayload{Type: content.NPCInteractionTypeInformationDialogue, Information: &information}}, nil
	case content.NPCInteractionTypeActionDialogue:
		definition, ok := service.Registry.ActionDialogues().Get(npcDefinition.InteractionContentID)
		if !ok {
			return Result{}, fmt.Errorf("NPC %q references missing action dialogue %q", npc.NPCID, npcDefinition.InteractionContentID)
		}
		dialogue, err := protocol.ActionDialogueToPayload(definition)
		if err != nil {
			return Result{}, err
		}
		return Result{
			NPC: npcSnapshot,
			Interaction: protocol.NPCInteractionPayload{
				Type:           content.NPCInteractionTypeActionDialogue,
				ActionDialogue: &dialogue,
			},
		}, nil
	case content.NPCInteractionTypeMerchant:
		definition, ok := service.Registry.Merchants().Get(npcDefinition.InteractionContentID)
		if !ok {
			return Result{}, fmt.Errorf("NPC %q references missing merchant %q", npc.NPCID, npcDefinition.InteractionContentID)
		}
		merchant, err := protocol.BuildMerchantInteractionPayload(service.Registry.Items(), definition, player)
		if err != nil {
			return Result{}, err
		}
		return Result{
			NPC: npcSnapshot,
			Interaction: protocol.NPCInteractionPayload{
				Type:     content.NPCInteractionTypeMerchant,
				Merchant: &merchant,
			},
		}, nil
	default:
		return Result{}, fmt.Errorf("NPC %q has unsupported interaction type %q", npc.NPCID, npcDefinition.InteractionType)
	}
}

func (service Service) resolveQuestDialogue(npcDefinition content.NPCDefinition, player world.RuntimePlayer) (protocol.NPCInteractionPayload, error) {
	group, ok := service.Registry.Dialogues().Group(npcDefinition.InteractionContentID)
	if !ok {
		return protocol.NPCInteractionPayload{}, fmt.Errorf("NPC %q references missing dialogue group %q", npcDefinition.NPCID, npcDefinition.InteractionContentID)
	}

	var currentSet *content.DialogueSetDefinition
	var currentProgress *character.QuestProgress
	completedQuestIDs := map[string]struct{}{}
	for _, setID := range group.LessonSetIDs {
		set, exists := service.Registry.Dialogues().Set(setID)
		if !exists {
			return protocol.NPCInteractionPayload{}, fmt.Errorf("dialogue group %q references missing set %q", group.ID, setID)
		}
		progress, found := findQuestProgress(player.Quests, set.QuestID)
		if !found {
			continue
		}
		switch progress.Status {
		case character.QuestStatusActive, character.QuestStatusReadyToTurnIn:
			if currentSet != nil {
				return protocol.NPCInteractionPayload{}, fmt.Errorf("dialogue group %q has multiple current lessons", group.ID)
			}
			setCopy, progressCopy := set, progress
			currentSet, currentProgress = &setCopy, &progressCopy
		case character.QuestStatusCompleted:
			completedQuestIDs[set.QuestID] = struct{}{}
		default:
			return protocol.NPCInteractionPayload{}, fmt.Errorf("quest %q has invalid status %q", progress.QuestID, progress.Status)
		}
	}

	var dialogueDefinition content.DialogueDefinition
	var err error
	if currentSet != nil && currentProgress != nil {
		questDefinition, exists := service.Registry.Quests().Get(currentSet.QuestID)
		if !exists {
			return protocol.NPCInteractionPayload{}, fmt.Errorf("dialogue set %q references missing quest %q", currentSet.ID, currentSet.QuestID)
		}
		switch currentProgress.Status {
		case character.QuestStatusActive:
			replacements := map[string]string{}
			if len(group.LessonSetIDs) == 1 && questDefinition.RewardLearnedSkill == "" {
				replacements["currentObjective"] = currentObjective(questDefinition, *currentProgress)
			} else {
				replacements["currentObjectives"] = currentObjectives(questDefinition, *currentProgress)
			}
			dialogueDefinition, err = service.Registry.Dialogues().Resolve(currentSet.ID, content.DialogueVariantActive, replacements)
		case character.QuestStatusReadyToTurnIn:
			replacements := map[string]string{}
			if questDefinition.RewardLearnedSkill != "" {
				skillName, _ := content.SkillDisplayName(questDefinition.RewardLearnedSkill)
				replacements["questTitle"] = questDefinition.Title
				replacements["skillName"] = skillName
			}
			dialogueDefinition, err = service.Registry.Dialogues().Resolve(currentSet.ID, content.DialogueVariantReadyToTurnIn, replacements)
		}
	} else if len(completedQuestIDs) == len(group.LessonSetIDs) {
		dialogueDefinition, err = service.Registry.Dialogues().ResolveDialogue(group.AllCompletedDialogueID, nil)
	} else {
		dialogueID := group.OfferDialogueID
		if len(group.LessonSetIDs) == 1 && group.UnavailableDialogueID != "" {
			set, _ := service.Registry.Dialogues().Set(group.LessonSetIDs[0])
			quest, _ := service.Registry.Quests().Get(set.QuestID)
			if !questflow.MeetsQuestRevealItemRequirements(quest, player.Inventory) {
				dialogueID = group.UnavailableDialogueID
			}
		}
		dialogueDefinition, err = service.Registry.Dialogues().ResolveDialogue(dialogueID, nil)
		if err == nil && len(group.LessonSetIDs) > 1 {
			choices := dialogueDefinition.Pages[0].Choices[:0]
			for _, choice := range dialogueDefinition.Pages[0].Choices {
				if choice.Navigation == nil {
					continue
				}
				if _, completed := completedQuestIDs[choice.Navigation.QuestID]; !completed {
					choices = append(choices, choice)
				}
			}
			dialogueDefinition.Pages[0].Choices = choices
		}
	}
	if err != nil {
		return protocol.NPCInteractionPayload{}, err
	}
	dialogue, err := protocol.DialogueToPayload(dialogueDefinition)
	if err != nil {
		return protocol.NPCInteractionPayload{}, err
	}
	return protocol.NPCInteractionPayload{Type: content.NPCInteractionTypeQuestDialogue, Dialogue: &dialogue}, nil
}

func findQuestProgress(journal []character.QuestProgress, questID string) (character.QuestProgress, bool) {
	for _, progress := range journal {
		if progress.QuestID == questID {
			return progress, true
		}
	}
	return character.QuestProgress{}, false
}

func currentObjective(definition content.QuestDefinition, progress character.QuestProgress) string {
	counts := make(map[string]int, len(progress.Requirements))
	for _, requirement := range progress.Requirements {
		counts[requirement.RequirementID] = requirement.CurrentCount
	}
	for _, requirement := range definition.Requirements {
		if counts[requirement.RequirementID] < requirement.RequiredCount {
			return requirement.Text
		}
	}
	return "Continue your quest."
}

func currentObjectives(definition content.QuestDefinition, progress character.QuestProgress) string {
	counts := make(map[string]int, len(progress.Requirements))
	for _, requirement := range progress.Requirements {
		counts[requirement.RequirementID] = requirement.CurrentCount
	}
	objectives := make([]string, 0, len(definition.Requirements))
	for _, requirement := range definition.Requirements {
		if requirement.Type == content.QuestRequirementTypeReturnToQuestGiver ||
			counts[requirement.RequirementID] >= requirement.RequiredCount {
			continue
		}
		objectives = append(objectives, formatCurrentObjective(requirement.Text, counts[requirement.RequirementID], requirement.RequiredCount))
	}
	if len(objectives) == 0 {
		for _, requirement := range definition.Requirements {
			if requirement.Type == content.QuestRequirementTypeReturnToQuestGiver &&
				counts[requirement.RequirementID] < requirement.RequiredCount {
				objectives = append(objectives, formatCurrentObjective(requirement.Text, counts[requirement.RequirementID], requirement.RequiredCount))
			}
		}
	}
	if len(objectives) == 0 {
		return "Continue your quest."
	}
	return strings.Join(objectives, "; ") + "."
}

func formatCurrentObjective(text string, current, required int) string {
	return fmt.Sprintf("%s (%d/%d)", strings.TrimSuffix(strings.TrimSpace(text), "."), current, required)
}
