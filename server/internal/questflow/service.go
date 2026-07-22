package questflow

import (
	"fmt"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

type NPCInteractionMutation struct {
	QuestID       string
	RequirementID string
	NextCount     int
	NextStatus    character.QuestStatus
}

type Service struct {
	Registry *content.Registry
}

func (service Service) PlanNPCInteraction(journal []character.QuestProgress, npcID string) (*NPCInteractionMutation, error) {
	if service.Registry == nil || service.Registry.Quests() == nil {
		return nil, fmt.Errorf("quest registry is unavailable")
	}
	var planned *NPCInteractionMutation
	for _, progress := range journal {
		definition, ok := service.Registry.Quests().Get(progress.QuestID)
		if !ok {
			return nil, fmt.Errorf("unknown accepted quest %q", progress.QuestID)
		}
		if err := ValidateProgressSnapshot(definition, progress); err != nil {
			return nil, err
		}
		if progress.Status != character.QuestStatusActive {
			continue
		}
		definitionRequirement, progressRequirement, ok := CurrentObjective(definition, progress)
		if !ok {
			return nil, fmt.Errorf("active quest %q has no current objective", progress.QuestID)
		}
		matches := definitionRequirement.Type == content.QuestRequirementTypeTalkToNPC && definitionRequirement.TargetID == npcID
		if definitionRequirement.Type == content.QuestRequirementTypeReturnToQuestGiver {
			matches = definitionRequirement.TargetID == npcID && definition.QuestGiverID == npcID
		}
		if !matches {
			continue
		}
		if planned != nil {
			return nil, fmt.Errorf("NPC interaction matches multiple active quests")
		}
		nextStatus := character.QuestStatusActive
		if progressRequirement.CurrentCount+1 == progressRequirement.RequiredCount {
			allOtherComplete := true
			for _, requirement := range progress.Requirements {
				if requirement.RequirementID != progressRequirement.RequirementID && requirement.CurrentCount != requirement.RequiredCount {
					allOtherComplete = false
					break
				}
			}
			if allOtherComplete {
				nextStatus = character.QuestStatusReadyToTurnIn
			}
		}
		planned = &NPCInteractionMutation{
			QuestID:       progress.QuestID,
			RequirementID: progressRequirement.RequirementID,
			NextCount:     progressRequirement.CurrentCount + 1,
			NextStatus:    nextStatus,
		}
	}
	return planned, nil
}

func ValidateProgressSnapshot(definition content.QuestDefinition, progress character.QuestProgress) error {
	if progress.QuestID != definition.QuestID || progress.AcceptedAtUnix <= 0 || len(progress.Requirements) != len(definition.Requirements) {
		return fmt.Errorf("quest %q progress does not match definition", progress.QuestID)
	}
	allComplete := true
	earlierIncomplete := false
	for index, expected := range definition.Requirements {
		actual := progress.Requirements[index]
		if actual.RequirementID != expected.RequirementID || actual.RequiredCount != expected.RequiredCount || actual.SequenceIndex != index || actual.CurrentCount < 0 || actual.CurrentCount > actual.RequiredCount {
			return fmt.Errorf("quest %q requirement snapshot mismatch at index %d", progress.QuestID, index)
		}
		if earlierIncomplete && actual.CurrentCount > 0 {
			return fmt.Errorf("quest %q has out-of-order requirement progress at index %d", progress.QuestID, index)
		}
		if actual.CurrentCount != actual.RequiredCount {
			allComplete = false
			earlierIncomplete = true
		}
	}
	if allComplete {
		if progress.Status != character.QuestStatusReadyToTurnIn && progress.Status != character.QuestStatusCompleted {
			return fmt.Errorf("quest %q has invalid complete-count status %q", progress.QuestID, progress.Status)
		}
	} else if progress.Status != character.QuestStatusActive {
		return fmt.Errorf("quest %q has incomplete counts with status %q", progress.QuestID, progress.Status)
	}
	if (progress.Status == character.QuestStatusCompleted) != (progress.CompletedAtUnix > 0) {
		return fmt.Errorf("quest %q has invalid completion timestamp", progress.QuestID)
	}
	return nil
}

func ValidateAdvancementTransition(definition content.QuestDefinition, before, after character.QuestProgress, requirementID string) error {
	if err := ValidateProgressSnapshot(definition, before); err != nil {
		return fmt.Errorf("before advancement: %w", err)
	}
	if err := ValidateProgressSnapshot(definition, after); err != nil {
		return fmt.Errorf("after advancement: %w", err)
	}
	if before.QuestID != after.QuestID || before.AcceptedAtUnix != after.AcceptedAtUnix || before.CompletedAtUnix != after.CompletedAtUnix || len(before.Requirements) != len(after.Requirements) {
		return fmt.Errorf("quest advancement changed immutable progress")
	}
	firstIncomplete := -1
	targetIndex := -1
	for index := range before.Requirements {
		left, right := before.Requirements[index], after.Requirements[index]
		if left.RequirementID != right.RequirementID || left.RequiredCount != right.RequiredCount || left.SequenceIndex != right.SequenceIndex {
			return fmt.Errorf("quest advancement changed accepted requirement metadata")
		}
		if firstIncomplete < 0 && left.CurrentCount < left.RequiredCount {
			firstIncomplete = index
		}
		if left.RequirementID == requirementID {
			targetIndex = index
			continue
		}
		if left.CurrentCount != right.CurrentCount {
			return fmt.Errorf("quest advancement changed non-target requirement %q", left.RequirementID)
		}
	}
	if targetIndex < 0 || before.Status != character.QuestStatusActive || firstIncomplete < 0 {
		return fmt.Errorf("quest advancement has no eligible target")
	}
	beforeTarget, afterTarget := before.Requirements[targetIndex], after.Requirements[targetIndex]
	if beforeTarget.CurrentCount == beforeTarget.RequiredCount && targetIndex < firstIncomplete {
		if afterTarget.CurrentCount != beforeTarget.CurrentCount || after.Status != before.Status {
			return fmt.Errorf("quest advancement replay changed progress")
		}
		return nil
	}
	if targetIndex != firstIncomplete || afterTarget.CurrentCount != beforeTarget.CurrentCount+1 {
		return fmt.Errorf("quest advancement did not increment the first incomplete requirement exactly once")
	}
	return nil
}

func ValidateCompletionTransition(definition content.QuestDefinition, before, after character.QuestProgress) error {
	if err := ValidateProgressSnapshot(definition, before); err != nil {
		return fmt.Errorf("before completion: %w", err)
	}
	if err := ValidateProgressSnapshot(definition, after); err != nil {
		return fmt.Errorf("after completion: %w", err)
	}
	if before.QuestID != after.QuestID || before.AcceptedAtUnix != after.AcceptedAtUnix || after.Status != character.QuestStatusCompleted || len(before.Requirements) != len(after.Requirements) {
		return fmt.Errorf("quest completion changed immutable progress")
	}
	for index := range before.Requirements {
		if before.Requirements[index] != after.Requirements[index] {
			return fmt.Errorf("quest completion changed requirement progress")
		}
	}
	switch before.Status {
	case character.QuestStatusReadyToTurnIn:
		if before.CompletedAtUnix != 0 || after.CompletedAtUnix <= 0 {
			return fmt.Errorf("quest completion did not set completion timestamp")
		}
	case character.QuestStatusCompleted:
		if before.CompletedAtUnix != after.CompletedAtUnix {
			return fmt.Errorf("quest completion replay changed completion timestamp")
		}
	default:
		return fmt.Errorf("quest is not ready to complete")
	}
	return nil
}

func CurrentObjective(definition content.QuestDefinition, progress character.QuestProgress) (content.QuestRequirementDefinition, character.QuestRequirementProgress, bool) {
	for index, requirement := range progress.Requirements {
		if requirement.CurrentCount < requirement.RequiredCount && index < len(definition.Requirements) {
			return definition.Requirements[index], requirement, true
		}
	}
	return content.QuestRequirementDefinition{}, character.QuestRequirementProgress{}, false
}
