package world

import (
	"nahuin/server/internal/character"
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
