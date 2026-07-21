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
	NPC      protocol.NPCSnapshot
	Dialogue protocol.ResolvedDialoguePayload
}

type Service struct {
	Registry *content.Registry
}

func (service Service) Interact(player world.RuntimePlayer, npc world.RuntimeNPC, journal []character.QuestProgress) (Result, error) {
	if service.Registry == nil || service.Registry.NPCs() == nil || service.Registry.Dialogues() == nil || service.Registry.Quests() == nil {
		return Result{}, fmt.Errorf("content registry is unavailable")
	}
	npcDefinition, ok := service.Registry.NPCs().Get(npc.NPCID)
	if !ok {
		return Result{}, ErrNPCNotFound
	}
	if player.ZoneID == "" || player.ZoneID != npc.ZoneID {
		return Result{}, ErrWrongZone
	}
	if world.DistanceBetween(player.Position, npc.Position) > npcDefinition.InteractionDistance {
		return Result{}, ErrOutOfRange
	}

	dialogueSet, ok := service.Registry.Dialogues().Set(npcDefinition.DialogueSetID)
	if !ok {
		return Result{}, fmt.Errorf("NPC %q references missing dialogue set %q", npc.NPCID, npcDefinition.DialogueSetID)
	}
	questDefinition, ok := service.Registry.Quests().Get(dialogueSet.QuestID)
	if !ok {
		return Result{}, fmt.Errorf("dialogue set %q references missing quest %q", dialogueSet.ID, dialogueSet.QuestID)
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
			return Result{}, fmt.Errorf("quest %q has invalid status %q", progress.QuestID, progress.Status)
		}
	}

	dialogueDefinition, err := service.Registry.Dialogues().Resolve(dialogueSet.ID, variant, replacements)
	if err != nil {
		return Result{}, err
	}
	npcSnapshot, err := protocol.NPCToSnapshot(service.Registry, npc)
	if err != nil {
		return Result{}, err
	}
	dialogue, err := protocol.DialogueToPayload(dialogueDefinition)
	if err != nil {
		return Result{}, err
	}
	return Result{NPC: npcSnapshot, Dialogue: dialogue}, nil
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
