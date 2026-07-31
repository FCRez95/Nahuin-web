package world

import (
	"reflect"
	"sync"
	"testing"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/questflow"
)

func TestQuestOneMutatesOnlyRuntimeStateAndCompletesIdempotently(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Quests().Get(content.QuestIDRookGuardFirstStepsBeyondStone)
	state := NewState()
	state.AddOrUpdatePlayer(&RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	})
	acceptedAt := time.UnixMilli(1_700_000_000_000)
	accepted, err := state.AcceptPlayerQuest("player", registry, definition, acceptedAt)
	if err != nil || !accepted.NewlyAccepted || accepted.Progress.AcceptedAtUnix != acceptedAt.UnixMilli() || accepted.GrantedItems == nil || len(accepted.GrantedItems) != 0 {
		t.Fatalf("unexpected acceptance: %+v err=%v", accepted, err)
	}
	replay, err := state.AcceptPlayerQuest("player", registry, definition, acceptedAt.Add(time.Hour))
	if err != nil || replay.NewlyAccepted || replay.GrantedItems == nil || !reflect.DeepEqual(replay.Progress, accepted.Progress) {
		t.Fatalf("unexpected acceptance replay: %+v err=%v", replay, err)
	}

	applications, err := state.ApplyPlayerQuestActionFacts("player", registry, []questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: content.NPCIDRookGuardGatewayCrystal}})
	if err != nil || len(applications) != 0 {
		t.Fatalf("early return changed progress: %+v err=%v", applications, err)
	}
	applications, err = state.ApplyPlayerQuestActionFacts("player", registry, []questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: content.NPCIDRookGuardCrys}})
	if err != nil || len(applications) != 1 || applications[0].Quest.Requirements[0].CurrentCount != 1 {
		t.Fatalf("Crys interaction failed: %+v err=%v", applications, err)
	}
	applications[0].Quest.Requirements[0].CurrentCount = 0
	applications[0].ChangedRequirementIDs[0] = "mutated"
	live, _ := state.PlayerQuestProgress("player", definition.QuestID)
	if live.Requirements[0].CurrentCount != 1 {
		t.Fatal("action result aliased live state")
	}
	_, err = state.ApplyPlayerQuestActionFacts("player", registry, []questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: content.NPCIDRookGuardGatewayCrystal}})
	if err != nil {
		t.Fatal(err)
	}
	ready, _ := state.PlayerQuestProgress("player", definition.QuestID)
	if ready.Status != character.QuestStatusReadyToTurnIn {
		t.Fatalf("quest did not become ready: %+v", ready)
	}

	completedAt := acceptedAt.Add(time.Hour)
	completed, err := state.CompletePlayerQuest(
		"player",
		registry,
		definition.QuestID,
		completedAt,
	)
	if err != nil || !completed.NewlyCompleted || completed.RewardExperience != 25 || completed.NewlyLearned || completed.LearnedSkill != nil {
		t.Fatalf("unexpected completion: %+v err=%v", completed, err)
	}
	if completed.Player.CharacterLevel.CurrentExperience != 25 || completed.Progress.CompletedAtUnix != completedAt.UnixMilli() {
		t.Fatalf("completion did not apply canonical reward: %+v", completed)
	}
	if !completed.HasRealtimeFacts || completed.MutationTimeUnix != completedAt.UnixMilli() ||
		completed.PublishSelf || completed.PublishPublic {
		t.Fatalf("completion publication facts = %+v", completed)
	}
	replayedCompletion, err := state.CompletePlayerQuest("player", registry, definition.QuestID, completedAt.Add(time.Hour))
	if err != nil || replayedCompletion.NewlyCompleted || replayedCompletion.RewardExperience != 0 || replayedCompletion.Progress.CompletedAtUnix != completedAt.UnixMilli() {
		t.Fatalf("completion replay changed state: %+v err=%v", replayedCompletion, err)
	}
}

func TestInstructorQuestAcceptanceAndCompletionAreAtomicAndDetached(t *testing.T) {
	registry := worldQuestTestRegistry(t)
	axe, _ := registry.Quests().Get("axe_lesson")
	sword, _ := registry.Quests().Get("sword_lesson")
	running, _ := registry.Quests().Get("running_lesson")
	state := NewState()
	state.AddOrUpdatePlayer(&RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.Progress{Level: 1, CurrentExperience: 75, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	})
	now := time.UnixMilli(1_700_000_000_000)
	accepted, err := state.AcceptPlayerQuest("player", registry, axe, now)
	if err != nil || len(accepted.GrantedItems) != 1 || accepted.GrantedItems[0].ItemID != "training_axe" {
		t.Fatalf("axe acceptance failed: %+v err=%v", accepted, err)
	}
	if _, err := state.AcceptPlayerQuest("player", registry, sword, now); err == nil {
		t.Fatal("same giver must allow only one current lesson")
	}
	if _, err := state.AcceptPlayerQuest("player", registry, running, now); err != nil {
		t.Fatalf("different giver lesson failed: %v", err)
	}
	replay, err := state.AcceptPlayerQuest("player", registry, axe, now.Add(time.Hour))
	if err != nil || replay.NewlyAccepted || len(replay.GrantedItems) != 0 {
		t.Fatalf("acceptance replay duplicated grant: %+v err=%v", replay, err)
	}
	player, _ := state.PlayerCopy("player")
	if len(player.Inventory) != 1 || player.Inventory[0].ItemID != "training_axe" {
		t.Fatalf("grant duplicated or missing: %+v", player.Inventory)
	}

	state.mu.Lock()
	for questIndex := range state.Players["player"].Quests {
		if state.Players["player"].Quests[questIndex].QuestID != axe.QuestID {
			continue
		}
		for requirementIndex := range state.Players["player"].Quests[questIndex].Requirements {
			state.Players["player"].Quests[questIndex].Requirements[requirementIndex].CurrentCount =
				state.Players["player"].Quests[questIndex].Requirements[requirementIndex].RequiredCount
		}
		state.Players["player"].Quests[questIndex].Status = character.QuestStatusReadyToTurnIn
	}
	state.mu.Unlock()

	const attempts = 12
	var wait sync.WaitGroup
	wait.Add(attempts)
	results := make(chan QuestCompletionResult, attempts)
	for range attempts {
		go func() {
			defer wait.Done()
			result, err := state.CompletePlayerQuest("player", registry, axe.QuestID, now.Add(time.Hour))
			if err != nil {
				t.Errorf("completion failed: %v", err)
				return
			}
			results <- result
		}()
	}
	wait.Wait()
	close(results)
	totalReward := 0
	newlyCompleted := 0
	newlyLearned := 0
	var detached QuestCompletionResult
	for result := range results {
		totalReward += result.RewardExperience
		if result.NewlyCompleted {
			newlyCompleted++
		}
		if result.NewlyLearned {
			newlyLearned++
		}
		detached = result
	}
	if totalReward != 25 || newlyCompleted != 1 || newlyLearned != 1 {
		t.Fatalf("completion was not idempotent: xp=%d completed=%d learned=%d", totalReward, newlyCompleted, newlyLearned)
	}
	livePlayer, _ := state.PlayerCopy("player")
	if livePlayer.CharacterLevel.Level != 2 || livePlayer.CharacterLevel.CurrentExperience != 0 {
		t.Fatalf("unexpected character reward: %+v", livePlayer.CharacterLevel)
	}
	if progress := livePlayer.Stats.Skills.AxeFighting; progress == nil || progress.Level != 1 || progress.CurrentExperience != 0 {
		t.Fatalf("skill was not learned: %+v", progress)
	}

	detached.Progress.Requirements[0].CurrentCount = 0
	detached.Player.Inventory[0].Quantity = 99
	detached.Player.Stats.Skills.AxeFighting.Level = 9
	detached.LearnedSkill.Level = 8
	again, _ := state.PlayerCopy("player")
	if again.Quests[0].Requirements[0].CurrentCount == 0 ||
		again.Inventory[0].Quantity == 99 ||
		again.Stats.Skills.AxeFighting.Level == 9 {
		t.Fatal("completion result aliased live state")
	}
}

func TestQuestAcceptanceInventoryFailureDoesNotGrantOrAppendProgress(t *testing.T) {
	registry := worldQuestTestRegistry(t)
	definition, _ := registry.Quests().Get("axe_lesson")
	state := NewState()
	player := &RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
		Inventory: []character.InventoryItem{
			{InstanceID: "first", ItemID: "cloth_boots", Quantity: 1},
			{InstanceID: "second", ItemID: "cloth_boots", Quantity: 1},
		},
	}
	state.AddOrUpdatePlayer(player)
	before, _ := state.PlayerCopy(player.PlayerID)

	if _, err := state.AcceptPlayerQuest(
		player.PlayerID,
		registry,
		definition,
		time.UnixMilli(1_700_000_000_000),
	); err == nil {
		t.Fatal("acceptance with malformed inventory succeeded")
	}
	after, _ := state.PlayerCopy(player.PlayerID)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("failed acceptance mutated player:\nbefore=%+v\nafter=%+v", before, after)
	}
}

func TestDualWieldingAcceptanceRequiresAndAtomicallyConsumesCoinByItemID(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Quests().Get(content.QuestIDRookGuardDualWieldingInitiation)
	state := NewState()
	player := &RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	}
	state.AddOrUpdatePlayer(player)
	before, _ := state.PlayerCopy(player.PlayerID)
	now := time.UnixMilli(1_700_000_000_000)

	if _, err := state.AcceptPlayerQuest(player.PlayerID, registry, definition, now); err == nil {
		t.Fatal("hidden lesson accepted without a Dual Coin")
	}
	afterFailure, _ := state.PlayerCopy(player.PlayerID)
	if !reflect.DeepEqual(afterFailure, before) {
		t.Fatalf("failed hidden acceptance mutated player:\nbefore=%+v\nafter=%+v", before, afterFailure)
	}

	player.Inventory = []character.InventoryItem{{
		InstanceID: "persisted-database-row",
		ItemID:     content.ItemIDDualCoin,
		Quantity:   2,
	}}
	state.AddOrUpdatePlayer(player)
	accepted, err := state.AcceptPlayerQuest(player.PlayerID, registry, definition, now)
	if err != nil || !accepted.NewlyAccepted || accepted.Progress.QuestID != definition.QuestID ||
		accepted.GrantedItems == nil || len(accepted.GrantedItems) != 0 {
		t.Fatalf("eligible hidden acceptance failed: %+v err=%v", accepted, err)
	}
	afterAcceptance, _ := state.PlayerCopy(player.PlayerID)
	if len(afterAcceptance.Inventory) != 1 ||
		afterAcceptance.Inventory[0].InstanceID != "persisted-database-row" ||
		afterAcceptance.Inventory[0].ItemID != content.ItemIDDualCoin ||
		afterAcceptance.Inventory[0].Quantity != 1 ||
		len(afterAcceptance.Quests) != 1 {
		t.Fatalf("hidden acceptance did not consume exactly one real stack item: %+v", afterAcceptance)
	}

	replay, err := state.AcceptPlayerQuest(player.PlayerID, registry, definition, now.Add(time.Hour))
	if err != nil || replay.NewlyAccepted || replay.GrantedItems == nil ||
		!reflect.DeepEqual(replay.Progress, accepted.Progress) {
		t.Fatalf("hidden acceptance replay failed: %+v err=%v", replay, err)
	}
	afterReplay, _ := state.PlayerCopy(player.PlayerID)
	if !reflect.DeepEqual(afterReplay.Inventory, afterAcceptance.Inventory) ||
		len(afterReplay.Quests) != 1 {
		t.Fatalf("hidden acceptance replay duplicated effects: %+v", afterReplay)
	}
}

func TestQuestCompletionItemRewardsMergeAsDeltasAndFailAtomically(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Quests().Get(content.QuestIDRookGuardBrothersErrand)
	acceptedAt := time.UnixMilli(1_700_000_000_000)
	ready := readyQuestProgress(definition, acceptedAt)
	state := NewState()
	state.AddOrUpdatePlayer(&RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
		Inventory: []character.InventoryItem{{
			InstanceID: "persisted-coin-row",
			ItemID:     content.ItemIDDualCoin,
			Quantity:   3,
		}},
		Quests: []character.QuestProgress{ready},
	})

	result, err := state.CompletePlayerQuest(
		"player",
		registry,
		definition.QuestID,
		acceptedAt.Add(time.Hour),
	)
	if err != nil || !result.NewlyCompleted || result.RewardExperience != 25 ||
		!reflect.DeepEqual(result.GrantedItems, []QuestGrantedItemDelta{{
			ItemID: content.ItemIDDualCoin, Quantity: 1,
		}}) {
		t.Fatalf("item-reward completion failed: %+v err=%v", result, err)
	}
	if len(result.Player.Inventory) != 1 ||
		result.Player.Inventory[0].InstanceID != "persisted-coin-row" ||
		result.Player.Inventory[0].Quantity != 4 {
		t.Fatalf("item reward did not preserve stack identity: %+v", result.Player.Inventory)
	}
	replay, err := state.CompletePlayerQuest(
		"player",
		registry,
		definition.QuestID,
		acceptedAt.Add(2*time.Hour),
	)
	if err != nil || replay.NewlyCompleted || replay.RewardExperience != 0 ||
		replay.GrantedItems == nil || len(replay.GrantedItems) != 0 {
		t.Fatalf("completion replay duplicated item reward: %+v err=%v", replay, err)
	}

	incompleteRegistry, err := content.NewRegistry(
		content.RegistryDefinitions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name     string
		registry *content.Registry
		quantity int
	}{
		{name: "nil registry", registry: nil, quantity: 1},
		{name: "incomplete registry", registry: incompleteRegistry, quantity: 1},
		{name: "quantity ceiling", registry: registry, quantity: character.MaxInventoryItemQuantity},
	} {
		t.Run(test.name, func(t *testing.T) {
			failureState := NewState()
			failureState.AddOrUpdatePlayer(&RuntimePlayer{
				PlayerID:       "failure",
				CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
				Stats:          character.NewBasePlayerStats(),
				Inventory: []character.InventoryItem{{
					InstanceID: "persisted-coin-row",
					ItemID:     content.ItemIDDualCoin,
					Quantity:   test.quantity,
				}},
				Quests: []character.QuestProgress{ready},
			})
			before, _ := failureState.PlayerCopy("failure")
			if _, err := failureState.CompletePlayerQuest(
				"failure",
				test.registry,
				definition.QuestID,
				acceptedAt.Add(time.Hour),
			); err == nil {
				t.Fatal("unsafe completion succeeded")
			}
			after, _ := failureState.PlayerCopy("failure")
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("failed item reward mutated player:\nbefore=%+v\nafter=%+v", before, after)
			}
		})
	}
}

func TestDualWieldingAcquisitionFlowCompletesEndToEndWithoutReplayEffects(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	brotherQuest, _ := registry.Quests().Get(content.QuestIDRookGuardBrothersErrand)
	dualWieldingQuest, _ := registry.Quests().Get(content.QuestIDRookGuardDualWieldingInitiation)
	now := time.UnixMilli(1_700_000_000_000)
	state := NewState()
	state.AddOrUpdatePlayer(&RuntimePlayer{
		PlayerID:       "player",
		ZoneID:         ZoneRookGuard2,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	})

	if result, err := state.AcceptPlayerQuest("player", registry, brotherQuest, now); err != nil ||
		!result.NewlyAccepted {
		t.Fatalf("accept Brother's Errand: result=%+v err=%v", result, err)
	}
	for _, npcID := range []string{
		content.NPCIDRookGuardCrys,
		content.NPCIDRookGuardDualWieldingInstructorBrother,
	} {
		applications, err := state.ApplyPlayerQuestActionFacts(
			"player",
			registry,
			[]questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: npcID}},
		)
		if err != nil || len(applications) != 1 {
			t.Fatalf("apply Brother's Errand interaction %q: %+v err=%v", npcID, applications, err)
		}
	}
	brotherCompletion, err := state.CompletePlayerQuest(
		"player",
		registry,
		brotherQuest.QuestID,
		now.Add(time.Hour),
	)
	if err != nil || !brotherCompletion.NewlyCompleted ||
		len(brotherCompletion.GrantedItems) != 1 ||
		brotherCompletion.GrantedItems[0].ItemID != content.ItemIDDualCoin {
		t.Fatalf("complete Brother's Errand: result=%+v err=%v", brotherCompletion, err)
	}

	acceptedLesson, err := state.AcceptPlayerQuest(
		"player",
		registry,
		dualWieldingQuest,
		now.Add(2*time.Hour),
	)
	if err != nil || !acceptedLesson.NewlyAccepted {
		t.Fatalf("accept hidden lesson: result=%+v err=%v", acceptedLesson, err)
	}
	for _, npcID := range []string{
		content.NPCIDRookGuardMeleeWeaponsInstructor,
		content.NPCIDRookGuardDualWieldingInstructor,
	} {
		applications, err := state.ApplyPlayerQuestActionFacts(
			"player",
			registry,
			[]questflow.ActionFact{{Type: questflow.ActionFactNPCInteraction, NPCID: npcID}},
		)
		if err != nil || len(applications) != 1 {
			t.Fatalf("apply Dual Wielding interaction %q: %+v err=%v", npcID, applications, err)
		}
	}
	lessonCompletion, err := state.CompletePlayerQuest(
		"player",
		registry,
		dualWieldingQuest.QuestID,
		now.Add(3*time.Hour),
	)
	if err != nil || !lessonCompletion.NewlyCompleted || !lessonCompletion.NewlyLearned ||
		lessonCompletion.LearnedSkill == nil || lessonCompletion.LearnedSkill.Level != 1 {
		t.Fatalf("complete hidden lesson: result=%+v err=%v", lessonCompletion, err)
	}

	player, _ := state.PlayerCopy("player")
	if len(player.Quests) != 2 ||
		player.Quests[0].Status != character.QuestStatusCompleted ||
		player.Quests[1].Status != character.QuestStatusCompleted ||
		player.CharacterLevel.CurrentExperience != 50 ||
		len(player.Inventory) != 0 ||
		!character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDDualWielding) ||
		player.Stats.Skills.DualWielding.Level != 1 ||
		player.Stats.Skills.DualWielding.CurrentExperience != 0 {
		t.Fatalf("unexpected final acquisition state: %+v", player)
	}

	for _, quest := range []content.QuestDefinition{brotherQuest, dualWieldingQuest} {
		acceptReplay, err := state.AcceptPlayerQuest(
			"player",
			registry,
			quest,
			now.Add(4*time.Hour),
		)
		if err != nil || acceptReplay.NewlyAccepted {
			t.Fatalf("acceptance replay for %q: %+v err=%v", quest.QuestID, acceptReplay, err)
		}
		completionReplay, err := state.CompletePlayerQuest(
			"player",
			registry,
			quest.QuestID,
			now.Add(5*time.Hour),
		)
		if err != nil || completionReplay.NewlyCompleted ||
			completionReplay.RewardExperience != 0 ||
			completionReplay.GrantedItems == nil ||
			len(completionReplay.GrantedItems) != 0 {
			t.Fatalf("completion replay for %q: %+v err=%v", quest.QuestID, completionReplay, err)
		}
	}
	afterReplay, _ := state.PlayerCopy("player")
	if afterReplay.CharacterLevel.CurrentExperience != 50 ||
		len(afterReplay.Inventory) != 0 ||
		len(afterReplay.Quests) != 2 ||
		afterReplay.Stats.Skills.DualWielding.Level != 1 {
		t.Fatalf("replay changed final acquisition state: %+v", afterReplay)
	}
}

func TestPrivateOnlyQuestCompletionDoesNotRequireEntityRevisionCapacity(t *testing.T) {
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	definition, _ := registry.Quests().Get(content.QuestIDRookGuardFirstStepsBeyondStone)
	acceptedAt := time.UnixMilli(1_700_000_000_000)
	player := &RuntimePlayer{
		PlayerID:       "player",
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
		Quests: []character.QuestProgress{{
			QuestID:        definition.QuestID,
			Status:         character.QuestStatusReadyToTurnIn,
			AcceptedAtUnix: acceptedAt.UnixMilli(),
			Requirements: []character.QuestRequirementProgress{
				{
					RequirementID: definition.Requirements[0].RequirementID,
					CurrentCount:  definition.Requirements[0].RequiredCount,
					RequiredCount: definition.Requirements[0].RequiredCount,
					SequenceIndex: 0,
				},
				{
					RequirementID: definition.Requirements[1].RequirementID,
					CurrentCount:  definition.Requirements[1].RequiredCount,
					RequiredCount: definition.Requirements[1].RequiredCount,
					SequenceIndex: 1,
				},
			},
		}},
	}
	state := NewState()
	state.AddOrUpdatePlayer(player)
	beforeVersion := player.ReplicationVersion
	state.lastEntityRevision = MaxEntityRevision

	result, err := state.CompletePlayerQuest(
		player.PlayerID,
		registry,
		definition.QuestID,
		acceptedAt.Add(time.Hour),
	)
	if err != nil {
		t.Fatal(err)
	}
	if !result.NewlyCompleted || result.PublishSelf || result.PublishPublic {
		t.Fatalf("private-only completion = %+v", result)
	}
	if result.Player.ReplicationVersion != beforeVersion {
		t.Fatalf(
			"private-only completion changed entity version: got %+v want %+v",
			result.Player.ReplicationVersion,
			beforeVersion,
		)
	}
}

func worldQuestTestRegistry(t *testing.T) *content.Registry {
	t.Helper()
	quests := []content.QuestDefinition{
		worldWeaponLesson("axe_lesson", content.SkillIDAxeFighting, "training_axe"),
		worldWeaponLesson("sword_lesson", content.SkillIDSwordFighting, "training_sword"),
		{
			QuestID: "running_lesson", Title: "Running", Description: "Travel.", QuestGiverID: "running_giver",
			Requirements: []content.QuestRequirementDefinition{
				{RequirementID: "distance", Type: content.QuestRequirementTypeDistanceTraveled, RequiredCount: 1, Text: "Travel."},
				{RequirementID: "return", Type: content.QuestRequirementTypeReturnToQuestGiver, TargetID: "running_giver", RequiredCount: 1, Text: "Return."},
			},
			RewardExperience: 25, RewardLearnedSkill: content.SkillIDRunning,
		},
	}
	npcs := []content.NPCDefinition{
		{NPCID: "weapon_giver", Name: "Weapon", BodyRadius: .35, InteractionDistance: 1, VisualID: "weapon", InteractionType: content.NPCInteractionTypeInformationDialogue, InteractionContentID: "test_info"},
		{NPCID: "running_giver", Name: "Running", BodyRadius: .35, InteractionDistance: 1, VisualID: "running", InteractionType: content.NPCInteractionTypeInformationDialogue, InteractionContentID: "test_info"},
	}
	information := content.InformationDialogueDefinition{
		ID: "test_info", Title: "Test", Introduction: "Test.",
		Topics: []content.InformationDialogueTopicDefinition{{TopicID: "test", Label: "Test", Text: "Test."}},
	}
	defaultRegistry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	registry, err := content.NewRegistry(content.RegistryDefinitions{
		Items:                defaultRegistry.Items().All(),
		Quests:               quests,
		NPCs:                 npcs,
		InformationDialogues: []content.InformationDialogueDefinition{information},
	})
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func readyQuestProgress(
	definition content.QuestDefinition,
	acceptedAt time.Time,
) character.QuestProgress {
	requirements := make([]character.QuestRequirementProgress, len(definition.Requirements))
	for index, requirement := range definition.Requirements {
		requirements[index] = character.QuestRequirementProgress{
			RequirementID: requirement.RequirementID,
			CurrentCount:  requirement.RequiredCount,
			RequiredCount: requirement.RequiredCount,
			SequenceIndex: index,
		}
	}
	return character.QuestProgress{
		QuestID:        definition.QuestID,
		Status:         character.QuestStatusReadyToTurnIn,
		Requirements:   requirements,
		AcceptedAtUnix: acceptedAt.UnixMilli(),
	}
}

func worldWeaponLesson(questID string, skillID content.SkillID, itemID string) content.QuestDefinition {
	return content.QuestDefinition{
		QuestID: questID, Title: questID, Description: "Train.", QuestGiverID: "weapon_giver",
		Requirements: []content.QuestRequirementDefinition{
			{RequirementID: "hits", Type: content.QuestRequirementTypeWeaponHits, RequiredSkillID: skillID, RequiredCount: 1, Text: "Hit."},
			{RequirementID: "return", Type: content.QuestRequirementTypeReturnToQuestGiver, TargetID: "weapon_giver", RequiredCount: 1, Text: "Return."},
		},
		AcceptanceItemIDs: []string{itemID}, RewardExperience: 25, RewardLearnedSkill: skillID,
	}
}
