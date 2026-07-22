package world

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"sync"
	"testing"
)

func TestPlayerQuestProgressDeepCopiesAndUpsertsOnce(t *testing.T) {
	state := NewState()
	state.AddOrUpdatePlayer(&RuntimePlayer{PlayerID: "player-1"})
	first := character.QuestProgress{QuestID: "quest-1", Status: character.QuestStatusActive, Requirements: []character.QuestRequirementProgress{{RequirementID: "one", CurrentCount: 0}}}
	if !state.UpsertPlayerQuestProgress("player-1", first) {
		t.Fatal("first upsert failed")
	}
	loaded, ok := state.PlayerQuestProgress("player-1", "quest-1")
	if !ok {
		t.Fatal("quest missing")
	}
	loaded.Requirements[0].CurrentCount = 99
	again, _ := state.PlayerQuestProgress("player-1", "quest-1")
	if again.Requirements[0].CurrentCount != 0 {
		t.Fatal("getter leaked nested state")
	}
	first.Requirements[0].CurrentCount = 7
	again, _ = state.PlayerQuestProgress("player-1", "quest-1")
	if again.Requirements[0].CurrentCount != 0 {
		t.Fatal("upsert retained caller slice")
	}
	replacement := again
	replacement.Requirements[0].CurrentCount = 1
	state.UpsertPlayerQuestProgress("player-1", replacement)
	player, _ := state.PlayerCopy("player-1")
	if len(player.Quests) != 1 || player.Quests[0].Requirements[0].CurrentCount != 1 {
		t.Fatalf("replacement duplicated or failed: %+v", player.Quests)
	}
	if state.UpsertPlayerQuestProgress("missing", first) {
		t.Fatal("missing player upsert should fail")
	}
}

func TestApplyPlayerQuestCompletionAwardsOnceAndDetachesSnapshot(t *testing.T) {
	state := NewState()
	stats := character.NewBasePlayerStats()
	stats.Skills.AxeFighting = character.NewProgressPointer(2, character.ExperienceToNextSkillLevel(2))
	ready := character.QuestProgress{
		QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusReadyToTurnIn, AcceptedAtUnix: 123,
		Requirements: []character.QuestRequirementProgress{
			{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 0},
			{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, CurrentCount: 1, RequiredCount: 1, SequenceIndex: 1},
		},
	}
	state.AddOrUpdatePlayer(&RuntimePlayer{
		PlayerID: "player", CharacterLevel: character.Progress{Level: 1, CurrentExperience: 75, ExperienceToNext: 100},
		Stats: stats, Quests: []character.QuestProgress{ready}, Inventory: []character.InventoryItem{{ItemID: "cloth_boots", Quantity: 1}},
	})
	completed := copyQuestProgress(ready)
	completed.Status = character.QuestStatusCompleted
	completed.CompletedAtUnix = 456

	const attempts = 12
	var wait sync.WaitGroup
	wait.Add(attempts)
	rewards := make(chan int, attempts)
	snapshots := make(chan RuntimePlayer, attempts)
	for range attempts {
		go func() {
			defer wait.Done()
			snapshot, reward, err := state.ApplyPlayerQuestCompletion("player", completed, 25)
			if err != nil {
				t.Errorf("completion failed: %v", err)
				return
			}
			rewards <- reward
			snapshots <- snapshot
		}()
	}
	wait.Wait()
	close(rewards)
	close(snapshots)
	totalReward := 0
	for reward := range rewards {
		totalReward += reward
	}
	if totalReward != 25 {
		t.Fatalf("concurrent completions applied %d XP", totalReward)
	}
	player, _ := state.GetPlayer("player")
	if player.CharacterLevel.Level != 2 || player.CharacterLevel.CurrentExperience != 0 {
		t.Fatalf("unexpected level-boundary reward: %+v", player.CharacterLevel)
	}
	var snapshot RuntimePlayer
	for candidate := range snapshots {
		snapshot = candidate
	}
	player.Stats.Skills.AxeFighting.CurrentExperience = 99
	player.Inventory[0].Quantity = 9
	player.Quests[0].Requirements[0].CurrentCount = 0
	if snapshot.Stats.Skills.AxeFighting.CurrentExperience == 99 || snapshot.Inventory[0].Quantity == 9 || snapshot.Quests[0].Requirements[0].CurrentCount == 0 {
		t.Fatal("completion persistence snapshot was not deeply detached")
	}
}
