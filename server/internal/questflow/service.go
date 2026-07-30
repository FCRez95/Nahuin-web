package questflow

import (
	"fmt"
	"math"
	"strings"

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

type ActionFactType string

const (
	ActionFactWeaponHit        ActionFactType = "weapon_hit"
	ActionFactMonsterKill      ActionFactType = "monster_kill"
	ActionFactDistanceTraveled ActionFactType = "distance_traveled"
	ActionFactIncomingHit      ActionFactType = "incoming_hit"
	ActionFactSuccessfulBlock  ActionFactType = "successful_block"
	ActionFactSuccessfulDodge  ActionFactType = "successful_dodge"
	ActionFactNPCInteraction   ActionFactType = "npc_interaction"
)

type ActionFact struct {
	Type          ActionFactType
	WeaponSkillID content.SkillID
	Distance      float64
	NPCID         string
}

type EventApplication struct {
	Quest                 character.QuestProgress
	ChangedRequirementIDs []string
}

func MeetsQuestRevealItemRequirements(
	definition content.QuestDefinition,
	inventory []character.InventoryItem,
) bool {
	for _, requirement := range definition.RevealItemRequirements {
		if requirement.ItemID == "" || requirement.RequiredQuantity <= 0 {
			return false
		}
		total := int64(0)
		for _, item := range inventory {
			if item.ItemID != requirement.ItemID {
				continue
			}
			if item.Quantity <= 0 {
				return false
			}
			total += int64(item.Quantity)
		}
		if total < int64(requirement.RequiredQuantity) {
			return false
		}
	}
	return true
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
	for index, expected := range definition.Requirements {
		actual := progress.Requirements[index]
		if actual.RequirementID != expected.RequirementID || actual.RequiredCount != expected.RequiredCount || actual.SequenceIndex != index || actual.CurrentCount < 0 || actual.CurrentCount > actual.RequiredCount {
			return fmt.Errorf("quest %q requirement snapshot mismatch at index %d", progress.QuestID, index)
		}
		if math.IsNaN(actual.PartialCount) || math.IsInf(actual.PartialCount, 0) || actual.PartialCount < 0 || actual.PartialCount >= 1 {
			return fmt.Errorf("quest %q has invalid partial count at index %d", progress.QuestID, index)
		}
		if expected.Type != content.QuestRequirementTypeDistanceTraveled && actual.PartialCount != 0 {
			return fmt.Errorf("quest %q has partial progress on non-distance requirement at index %d", progress.QuestID, index)
		}
		if actual.CurrentCount == actual.RequiredCount && actual.PartialCount != 0 {
			return fmt.Errorf("quest %q completed requirement has partial progress at index %d", progress.QuestID, index)
		}
		if expected.Type == content.QuestRequirementTypeReturnToQuestGiver && actual.CurrentCount > 0 {
			for earlierIndex := 0; earlierIndex < index; earlierIndex++ {
				earlier := progress.Requirements[earlierIndex]
				if earlier.CurrentCount != earlier.RequiredCount {
					return fmt.Errorf("quest %q has early return progress at index %d", progress.QuestID, index)
				}
			}
		}
		if actual.CurrentCount != actual.RequiredCount {
			allComplete = false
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
	if progress.Status != character.QuestStatusCompleted && progress.CompletedAtUnix != 0 {
		return fmt.Errorf("quest %q has completion timestamp before completion", progress.QuestID)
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
	targetIndex := -1
	for index := range before.Requirements {
		left, right := before.Requirements[index], after.Requirements[index]
		if left.RequirementID != right.RequirementID || left.RequiredCount != right.RequiredCount || left.SequenceIndex != right.SequenceIndex || left.PartialCount != right.PartialCount {
			return fmt.Errorf("quest advancement changed accepted requirement metadata")
		}
		if left.RequirementID == requirementID {
			targetIndex = index
			continue
		}
		if left.CurrentCount != right.CurrentCount {
			return fmt.Errorf("quest advancement changed non-target requirement %q", left.RequirementID)
		}
	}
	if targetIndex < 0 || before.Status != character.QuestStatusActive {
		return fmt.Errorf("quest advancement has no eligible target")
	}
	beforeTarget, afterTarget := before.Requirements[targetIndex], after.Requirements[targetIndex]
	if beforeTarget.CurrentCount == beforeTarget.RequiredCount {
		if afterTarget.CurrentCount != beforeTarget.CurrentCount || after.Status != before.Status {
			return fmt.Errorf("quest advancement replay changed progress")
		}
		return nil
	}
	if afterTarget.CurrentCount != beforeTarget.CurrentCount+1 {
		return fmt.Errorf("quest advancement did not increment the target requirement exactly once")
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

func ApplyActionFacts(
	registry *content.Registry,
	journal []character.QuestProgress,
	facts []ActionFact,
) ([]character.QuestProgress, []EventApplication, error) {
	if registry == nil || registry.Quests() == nil || registry.NPCs() == nil {
		return nil, nil, fmt.Errorf("content registry is unavailable")
	}
	if err := validateJournal(registry, journal); err != nil {
		return nil, nil, err
	}
	if err := validateActionFacts(registry, facts); err != nil {
		return nil, nil, err
	}

	candidate := copyJournal(journal)
	applications := make([]EventApplication, 0)
	for questIndex := range candidate {
		progress := &candidate[questIndex]
		if progress.Status != character.QuestStatusActive {
			continue
		}
		definition, _ := registry.Quests().Get(progress.QuestID)
		changed := applyFactsToQuest(definition, progress, facts)
		if len(changed) == 0 {
			continue
		}
		if allRequirementsComplete(progress.Requirements) {
			progress.Status = character.QuestStatusReadyToTurnIn
		}
		if err := ValidateProgressSnapshot(definition, *progress); err != nil {
			return nil, nil, fmt.Errorf("apply facts to quest %q: %w", progress.QuestID, err)
		}
		applications = append(applications, EventApplication{
			Quest:                 copyQuestProgress(*progress),
			ChangedRequirementIDs: append([]string(nil), changed...),
		})
	}
	return candidate, applications, nil
}

func validateJournal(registry *content.Registry, journal []character.QuestProgress) error {
	seen := make(map[string]struct{}, len(journal))
	for _, progress := range journal {
		if _, exists := seen[progress.QuestID]; exists {
			return fmt.Errorf("duplicate quest progress %q", progress.QuestID)
		}
		seen[progress.QuestID] = struct{}{}
		definition, ok := registry.Quests().Get(progress.QuestID)
		if !ok {
			return fmt.Errorf("unknown accepted quest %q", progress.QuestID)
		}
		if err := ValidateProgressSnapshot(definition, progress); err != nil {
			return err
		}
	}
	return nil
}

func validateActionFacts(registry *content.Registry, facts []ActionFact) error {
	if len(facts) == 0 {
		return fmt.Errorf("action fact bundle is empty")
	}
	byType := make(map[ActionFactType]ActionFact, len(facts))
	for _, fact := range facts {
		switch fact.Type {
		case ActionFactWeaponHit,
			ActionFactMonsterKill,
			ActionFactDistanceTraveled,
			ActionFactIncomingHit,
			ActionFactSuccessfulBlock,
			ActionFactSuccessfulDodge,
			ActionFactNPCInteraction:
		default:
			return fmt.Errorf("unknown action fact type %q", fact.Type)
		}
		if _, exists := byType[fact.Type]; exists {
			return fmt.Errorf("duplicate action fact type %q", fact.Type)
		}
		byType[fact.Type] = fact
	}

	if len(facts) == 1 {
		fact := facts[0]
		switch fact.Type {
		case ActionFactDistanceTraveled:
			if fact.WeaponSkillID != "" || fact.NPCID != "" || math.IsNaN(fact.Distance) || math.IsInf(fact.Distance, 0) || fact.Distance <= 0 {
				return fmt.Errorf("invalid movement action fact")
			}
			return nil
		case ActionFactIncomingHit, ActionFactSuccessfulBlock, ActionFactSuccessfulDodge:
			if fact.WeaponSkillID != "" || fact.NPCID != "" || fact.Distance != 0 {
				return fmt.Errorf("invalid monster-attack action fact")
			}
			return nil
		case ActionFactNPCInteraction:
			if fact.WeaponSkillID != "" || fact.Distance != 0 || fact.NPCID == "" || fact.NPCID != strings.TrimSpace(fact.NPCID) {
				return fmt.Errorf("invalid NPC interaction action fact")
			}
			if _, ok := registry.NPCs().Get(fact.NPCID); !ok {
				return fmt.Errorf("unknown NPC %q", fact.NPCID)
			}
			return nil
		case ActionFactWeaponHit:
			if err := validateWeaponFact(fact); err != nil {
				return err
			}
			return nil
		default:
			return fmt.Errorf("invalid one-fact action bundle")
		}
	}

	if len(facts) != 2 {
		return fmt.Errorf("invalid action fact bundle size %d", len(facts))
	}
	hit, hasHit := byType[ActionFactWeaponHit]
	kill, hasKill := byType[ActionFactMonsterKill]
	if !hasHit || !hasKill {
		return fmt.Errorf("invalid mixed action fact bundle")
	}
	if err := validateWeaponFact(hit); err != nil {
		return err
	}
	if err := validateWeaponFact(kill); err != nil {
		return err
	}
	if hit.WeaponSkillID != kill.WeaponSkillID {
		return fmt.Errorf("weapon hit and kill use different skills")
	}
	return nil
}

func validateWeaponFact(fact ActionFact) error {
	if fact.NPCID != "" || fact.Distance != 0 || !fact.WeaponSkillID.Valid() {
		return fmt.Errorf("invalid player-attack action fact")
	}
	for _, weaponSkill := range []content.WeaponSkillType{
		content.WeaponSkillUnarmedCombat,
		content.WeaponSkillAxeFighting,
		content.WeaponSkillSwordFighting,
		content.WeaponSkillClubFighting,
		content.WeaponSkillDistanceFighting,
		content.WeaponSkillMagic,
	} {
		skillID, _ := content.SkillIDForWeaponSkill(weaponSkill)
		if fact.WeaponSkillID == skillID {
			return nil
		}
	}
	return fmt.Errorf("skill %q is not produced by a weapon action", fact.WeaponSkillID)
}

func applyFactsToQuest(definition content.QuestDefinition, progress *character.QuestProgress, facts []ActionFact) []string {
	changed := make([]string, 0)
	for index, requirement := range definition.Requirements {
		if requirement.Type == content.QuestRequirementTypeReturnToQuestGiver {
			continue
		}
		actual := &progress.Requirements[index]
		if actual.CurrentCount == actual.RequiredCount {
			continue
		}
		if applyFactToRequirement(requirement, actual, facts) {
			changed = append(changed, requirement.RequirementID)
		}
	}

	npcID := npcInteractionID(facts)
	if npcID == "" {
		return changed
	}
	for index, requirement := range definition.Requirements {
		if requirement.Type != content.QuestRequirementTypeReturnToQuestGiver {
			continue
		}
		actual := &progress.Requirements[index]
		if actual.CurrentCount == actual.RequiredCount || requirement.TargetID != npcID || definition.QuestGiverID != npcID || !requirementsBeforeComplete(progress.Requirements, index) {
			continue
		}
		actual.CurrentCount++
		changed = append(changed, requirement.RequirementID)
	}
	return changed
}

func applyFactToRequirement(definition content.QuestRequirementDefinition, progress *character.QuestRequirementProgress, facts []ActionFact) bool {
	for _, fact := range facts {
		matches := false
		switch definition.Type {
		case content.QuestRequirementTypeTalkToNPC:
			matches = fact.Type == ActionFactNPCInteraction && fact.NPCID == definition.TargetID
		case content.QuestRequirementTypeWeaponHits:
			matches = fact.Type == ActionFactWeaponHit && fact.WeaponSkillID == definition.RequiredSkillID
		case content.QuestRequirementTypeMonsterKills:
			matches = fact.Type == ActionFactMonsterKill && fact.WeaponSkillID == definition.RequiredSkillID
		case content.QuestRequirementTypeDistanceTraveled:
			if fact.Type == ActionFactDistanceTraveled {
				return applyDistance(progress, fact.Distance)
			}
		case content.QuestRequirementTypeIncomingHits:
			matches = fact.Type == ActionFactIncomingHit
		case content.QuestRequirementTypeSuccessfulBlocks:
			matches = fact.Type == ActionFactSuccessfulBlock
		case content.QuestRequirementTypeSuccessfulDodges:
			matches = fact.Type == ActionFactSuccessfulDodge
		}
		if matches {
			progress.CurrentCount++
			if progress.CurrentCount > progress.RequiredCount {
				progress.CurrentCount = progress.RequiredCount
			}
			return true
		}
	}
	return false
}

func applyDistance(progress *character.QuestRequirementProgress, distance float64) bool {
	remaining := progress.RequiredCount - progress.CurrentCount
	total := progress.PartialCount + distance
	if total >= float64(remaining) {
		progress.CurrentCount = progress.RequiredCount
		progress.PartialCount = 0
		return true
	}
	whole := int(math.Floor(total))
	progress.CurrentCount += whole
	progress.PartialCount = total - float64(whole)
	return whole > 0 || distance > 0
}

func npcInteractionID(facts []ActionFact) string {
	if len(facts) == 1 && facts[0].Type == ActionFactNPCInteraction {
		return facts[0].NPCID
	}
	return ""
}

func requirementsBeforeComplete(requirements []character.QuestRequirementProgress, index int) bool {
	for earlier := 0; earlier < index; earlier++ {
		if requirements[earlier].CurrentCount != requirements[earlier].RequiredCount {
			return false
		}
	}
	return true
}

func allRequirementsComplete(requirements []character.QuestRequirementProgress) bool {
	for _, requirement := range requirements {
		if requirement.CurrentCount != requirement.RequiredCount {
			return false
		}
	}
	return true
}

func copyJournal(journal []character.QuestProgress) []character.QuestProgress {
	copied := make([]character.QuestProgress, len(journal))
	for index, progress := range journal {
		copied[index] = copyQuestProgress(progress)
	}
	return copied
}

func copyQuestProgress(progress character.QuestProgress) character.QuestProgress {
	progress.Requirements = append([]character.QuestRequirementProgress(nil), progress.Requirements...)
	return progress
}
