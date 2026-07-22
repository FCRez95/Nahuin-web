package interaction

import (
	"errors"
	"fmt"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/protocol"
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

func (service Service) Interact(player world.RuntimePlayer, npc world.RuntimeNPC, journal []character.QuestProgress) (Result, error) {
	npcDefinition, err := service.Validate(player, npc)
	if err != nil {
		return Result{}, err
	}
	return service.Resolve(npc, npcDefinition, journal)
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

func (service Service) Resolve(npc world.RuntimeNPC, npcDefinition content.NPCDefinition, journal []character.QuestProgress) (Result, error) {
	if service.Registry == nil || service.Registry.NPCs() == nil || service.Registry.Dialogues() == nil || service.Registry.InformationDialogues() == nil || service.Registry.Quests() == nil {
		return Result{}, fmt.Errorf("content registry is unavailable")
	}
	npcSnapshot, err := protocol.NPCToSnapshot(service.Registry, npc)
	if err != nil {
		return Result{}, err
	}
	switch npcDefinition.InteractionType {
	case content.NPCInteractionTypeQuestDialogue:
		interaction, err := service.resolveQuestDialogue(npcDefinition, journal)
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
	default:
		return Result{}, fmt.Errorf("NPC %q has unsupported interaction type %q", npc.NPCID, npcDefinition.InteractionType)
	}
}

func (service Service) resolveQuestDialogue(npcDefinition content.NPCDefinition, journal []character.QuestProgress) (protocol.NPCInteractionPayload, error) {
	dialogueSet, ok := service.Registry.Dialogues().Set(npcDefinition.InteractionContentID)
	if !ok {
		return protocol.NPCInteractionPayload{}, fmt.Errorf("NPC %q references missing dialogue set %q", npcDefinition.NPCID, npcDefinition.InteractionContentID)
	}
	questDefinition, ok := service.Registry.Quests().Get(dialogueSet.QuestID)
	if !ok {
		return protocol.NPCInteractionPayload{}, fmt.Errorf("dialogue set %q references missing quest %q", dialogueSet.ID, dialogueSet.QuestID)
	}

	variant := content.DialogueVariantOffer
	var replacements map[string]string
	if progress, found := findQuestProgress(journal, dialogueSet.QuestID); found {
		switch progress.Status {
		case character.QuestStatusActive:
			variant = content.DialogueVariantActive
			replacements = map[string]string{"currentObjective": currentObjective(questDefinition, progress)}
		case character.QuestStatusReadyToTurnIn:
			variant = content.DialogueVariantReadyToTurnIn
		case character.QuestStatusCompleted:
			variant = content.DialogueVariantCompleted
		default:
			return protocol.NPCInteractionPayload{}, fmt.Errorf("quest %q has invalid status %q", progress.QuestID, progress.Status)
		}
	}

	dialogueDefinition, err := service.Registry.Dialogues().Resolve(dialogueSet.ID, variant, replacements)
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
