package world

import (
	"fmt"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/questflow"
)

type QuestAcceptanceResult struct {
	Progress      character.QuestProgress
	GrantedItems  []character.InventoryItem
	NewlyAccepted bool
}

type QuestCompletionResult struct {
	MutationTimeUnix   int64
	Progress           character.QuestProgress
	Player             RuntimePlayer
	RealtimeFacts      PlayerRealtimeFacts
	HasRealtimeFacts   bool
	PublishSelf        bool
	PublishPublic      bool
	CharacterLeveledUp bool
	LearnedSkill       *character.Progress
	RewardExperience   int
	NewlyCompleted     bool
	NewlyLearned       bool
}

func copyQuestProgress(progress character.QuestProgress) character.QuestProgress {
	progress.Requirements = append([]character.QuestRequirementProgress(nil), progress.Requirements...)
	return progress
}

func (s *State) PlayerQuestProgress(playerID, questID string) (character.QuestProgress, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.Players[playerID]
	if player == nil {
		return character.QuestProgress{}, false
	}
	for _, progress := range player.Quests {
		if progress.QuestID == questID {
			return copyQuestProgress(progress), true
		}
	}
	return character.QuestProgress{}, false
}

func (s *State) AcceptPlayerQuest(
	playerID string,
	registry *content.Registry,
	definition content.QuestDefinition,
	now time.Time,
) (QuestAcceptanceResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil {
		return QuestAcceptanceResult{}, fmt.Errorf("player not found")
	}
	if registry == nil || registry.Items() == nil || registry.Quests() == nil {
		return QuestAcceptanceResult{}, fmt.Errorf("content registry is unavailable")
	}
	canonical, ok := registry.Quests().Get(definition.QuestID)
	if !ok || canonical.QuestGiverID != definition.QuestGiverID {
		return QuestAcceptanceResult{}, fmt.Errorf("quest definition is unavailable")
	}
	for _, progress := range player.Quests {
		if progress.QuestID == canonical.QuestID {
			if err := questflow.ValidateProgressSnapshot(canonical, progress); err != nil {
				return QuestAcceptanceResult{}, err
			}
			return QuestAcceptanceResult{
				Progress:     copyQuestProgress(progress),
				GrantedItems: []character.InventoryItem{},
			}, nil
		}
	}
	for _, progress := range player.Quests {
		if progress.Status != character.QuestStatusActive && progress.Status != character.QuestStatusReadyToTurnIn {
			continue
		}
		existingDefinition, ok := registry.Quests().Get(progress.QuestID)
		if !ok {
			return QuestAcceptanceResult{}, fmt.Errorf("accepted quest %q is unavailable", progress.QuestID)
		}
		if existingDefinition.QuestGiverID == canonical.QuestGiverID {
			return QuestAcceptanceResult{}, fmt.Errorf("quest giver already has a current lesson")
		}
	}
	acceptedAt := now.UTC().UnixMilli()
	if acceptedAt <= 0 {
		return QuestAcceptanceResult{}, fmt.Errorf("acceptance time is invalid")
	}
	progress := character.QuestProgress{
		QuestID:        canonical.QuestID,
		Status:         character.QuestStatusActive,
		AcceptedAtUnix: acceptedAt,
		Requirements:   make([]character.QuestRequirementProgress, len(canonical.Requirements)),
	}
	for index, requirement := range canonical.Requirements {
		progress.Requirements[index] = character.QuestRequirementProgress{
			RequirementID: requirement.RequirementID,
			RequiredCount: requirement.RequiredCount,
			SequenceIndex: index,
		}
	}
	if err := questflow.ValidateProgressSnapshot(canonical, progress); err != nil {
		return QuestAcceptanceResult{}, err
	}

	granted := make([]character.InventoryItem, 0, len(canonical.AcceptanceItemIDs))
	additions := make([]character.InventoryItem, 0, len(canonical.AcceptanceItemIDs))
	for _, itemID := range canonical.AcceptanceItemIDs {
		if playerHasItem(player, itemID) {
			continue
		}
		itemDefinition, ok := registry.Items().Get(itemID)
		if !ok {
			return QuestAcceptanceResult{}, fmt.Errorf("acceptance item %q is unavailable", itemID)
		}
		addition := character.InventoryItem{
			InstanceID: itemDefinition.ItemID,
			ItemID:     itemDefinition.ItemID,
			Quantity:   1,
		}
		additions = append(additions, addition)
		granted = append(granted, addition)
	}
	candidateInventory := append([]character.InventoryItem(nil), player.Inventory...)
	if err := character.AddInventoryQuantities(&candidateInventory, additions); err != nil {
		return QuestAcceptanceResult{}, fmt.Errorf("add quest acceptance items: %w", err)
	}
	s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
	player.Inventory = candidateInventory
	player.Quests = append(player.Quests, copyQuestProgress(progress))
	s.AdvancePlayerPersistenceRevisionLocked(player)
	return QuestAcceptanceResult{
		Progress:      copyQuestProgress(progress),
		GrantedItems:  append([]character.InventoryItem{}, granted...),
		NewlyAccepted: true,
	}, nil
}

func playerHasItem(player *RuntimePlayer, itemID string) bool {
	for _, item := range player.Inventory {
		if item.ItemID == itemID && item.Quantity > 0 {
			return true
		}
	}
	for _, slot := range []content.EquipmentSlot{
		content.EquipmentSlotHead,
		content.EquipmentSlotChest,
		content.EquipmentSlotLegs,
		content.EquipmentSlotFeet,
		content.EquipmentSlotMainHand,
		content.EquipmentSlotOffHand,
	} {
		if player.Equipment.ItemIDForSlot(slot) == itemID {
			return true
		}
	}
	return false
}

func (s *State) ApplyPlayerQuestActionFacts(
	playerID string,
	registry *content.Registry,
	facts []questflow.ActionFact,
) ([]questflow.EventApplication, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil {
		return nil, fmt.Errorf("player not found")
	}
	candidate, applications, err := questflow.ApplyActionFacts(registry, player.Quests, facts)
	if err != nil {
		return nil, err
	}
	if len(applications) > 0 {
		s.EnsurePlayerPersistenceRevisionAvailableLocked(player)
		player.Quests = candidate
		s.AdvancePlayerPersistenceRevisionLocked(player)
	}
	return copyEventApplications(applications), nil
}

func (s *State) CompletePlayerQuest(
	playerID string,
	definition content.QuestDefinition,
	now time.Time,
	itemRegistries ...*content.ItemRegistry,
) (QuestCompletionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.Players[playerID]
	if player == nil {
		return QuestCompletionResult{}, fmt.Errorf("player not found")
	}
	questIndex := -1
	for index := range player.Quests {
		if player.Quests[index].QuestID == definition.QuestID {
			questIndex = index
			break
		}
	}
	if questIndex < 0 {
		return QuestCompletionResult{}, fmt.Errorf("quest is not accepted")
	}
	progress := player.Quests[questIndex]
	if err := questflow.ValidateProgressSnapshot(definition, progress); err != nil {
		return QuestCompletionResult{}, err
	}
	if progress.Status == character.QuestStatusCompleted {
		return questCompletionResult(player, progress, definition, 0, false, false), nil
	}
	if progress.Status != character.QuestStatusReadyToTurnIn {
		return QuestCompletionResult{}, fmt.Errorf("quest is not ready to complete")
	}
	if definition.RewardLearnedSkill != "" && !definition.RewardLearnedSkill.Valid() {
		return QuestCompletionResult{}, fmt.Errorf("quest learned-skill reward is invalid")
	}
	completedAt := now.UTC().UnixMilli()
	if completedAt <= 0 || completedAt < progress.AcceptedAtUnix {
		return QuestCompletionResult{}, fmt.Errorf("completion time is invalid")
	}
	completed := copyQuestProgress(progress)
	completed.Status = character.QuestStatusCompleted
	completed.CompletedAtUnix = completedAt
	if err := questflow.ValidateCompletionTransition(definition, progress, completed); err != nil {
		return QuestCompletionResult{}, err
	}
	beforePlayer := copyRuntimePlayer(player)
	candidatePlayer := copyRuntimePlayer(player)
	characterLeveledUp := character.AwardCharacterXP(
		&candidatePlayer.CharacterLevel,
		definition.RewardExperience,
	)
	newlyLearned := false
	if definition.RewardLearnedSkill != "" {
		var err error
		newlyLearned, err = character.LearnSkill(
			&candidatePlayer.Stats.Skills,
			definition.RewardLearnedSkill,
		)
		if err != nil {
			return QuestCompletionResult{}, err
		}
	}
	candidatePlayer.Quests[questIndex] = completed
	var items *content.ItemRegistry
	if len(itemRegistries) > 0 {
		items = itemRegistries[0]
	}
	beforeFacts := PlayerRealtimeFactsAt(beforePlayer, items, completedAt)
	afterFacts := PlayerRealtimeFactsAt(candidatePlayer, items, completedAt)
	publishSelf := PlayerSelfProjectionChanged(beforeFacts, afterFacts)
	publishPublic := PlayerPublicProjectionChanged(beforePlayer, candidatePlayer)
	s.EnsurePlayerPersistenceRevisionAvailableLocked(&candidatePlayer)
	if publishSelf || publishPublic {
		s.EnsureEntityRevisionAvailableLocked()
		s.CommitEntityMutationLocked(now, EntityMutationSet{
			Players: []*RuntimePlayer{&candidatePlayer},
		})
	}
	s.AdvancePlayerPersistenceRevisionLocked(&candidatePlayer)
	*player = candidatePlayer
	result := questCompletionResult(
		player,
		completed,
		definition,
		definition.RewardExperience,
		true,
		newlyLearned,
	)
	result.MutationTimeUnix = completedAt
	result.CharacterLeveledUp = characterLeveledUp
	if items != nil {
		projectedAtUnix := completedAt
		if result.Player.ReplicationVersion.Valid() {
			projectedAtUnix = result.Player.ReplicationVersion.ChangedAtUnix
		}
		result.RealtimeFacts = PlayerRealtimeFactsAt(result.Player, items, projectedAtUnix)
		result.HasRealtimeFacts = true
		result.PublishSelf = publishSelf
		result.PublishPublic = publishPublic
	}
	return result, nil
}

func questCompletionResult(
	player *RuntimePlayer,
	progress character.QuestProgress,
	definition content.QuestDefinition,
	rewardExperience int,
	newlyCompleted bool,
	newlyLearned bool,
) QuestCompletionResult {
	var learnedSkill *character.Progress
	if definition.RewardLearnedSkill != "" {
		if current := character.SkillProgress(&player.Stats.Skills, definition.RewardLearnedSkill); current != nil {
			copy := *current
			learnedSkill = &copy
		}
	}
	return QuestCompletionResult{
		Progress:         copyQuestProgress(progress),
		Player:           copyRuntimePlayer(player),
		LearnedSkill:     learnedSkill,
		RewardExperience: rewardExperience,
		NewlyCompleted:   newlyCompleted,
		NewlyLearned:     newlyLearned,
	}
}

func copyEventApplications(applications []questflow.EventApplication) []questflow.EventApplication {
	copied := make([]questflow.EventApplication, len(applications))
	for index, application := range applications {
		copied[index] = questflow.EventApplication{
			Quest:                 copyQuestProgress(application.Quest),
			ChangedRequirementIDs: append([]string(nil), application.ChangedRequirementIDs...),
		}
	}
	return copied
}
