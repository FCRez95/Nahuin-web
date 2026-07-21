package protocol

import (
	"encoding/json"
	"nahuin/server/internal/character"
	"nahuin/server/internal/world"
	"testing"
)

func TestQuestJournalUsesStaticOrderAndStaysPrivate(t *testing.T) {
	progress := character.QuestProgress{QuestID: "rookguard_first_steps_beyond_stone", Status: character.QuestStatusActive, AcceptedAtUnix: 123, Requirements: []character.QuestRequirementProgress{{RequirementID: "return_to_gateway_crystal", CurrentCount: 1}}}
	journal := BuildQuestJournalSummary([]character.QuestProgress{progress})
	if len(journal.ActiveQuests) != 1 || len(journal.QuestHistory) != 0 {
		t.Fatalf("unexpected partition: %+v", journal)
	}
	quest := journal.ActiveQuests[0]
	if quest.Requirements[0].RequirementID != "speak_with_crys" || quest.Requirements[0].CurrentCount != 0 || quest.Requirements[1].CurrentCount != 1 {
		t.Fatalf("unexpected requirement join: %+v", quest.Requirements)
	}
	player := &world.RuntimePlayer{PlayerID: "player-1", Quests: []character.QuestProgress{progress}}
	snapshot := BuildWorldSnapshot("rookguard_zone2", nil, player, nil)
	if len(snapshot.Payload.Quests.ActiveQuests) != 1 {
		t.Fatal("self journal missing")
	}
	encoded, _ := json.Marshal(PlayerToSnapshot(*player))
	if string(encoded) == "" || json.Valid(encoded) == false {
		t.Fatal("invalid player snapshot")
	}
	var fields map[string]any
	_ = json.Unmarshal(encoded, &fields)
	if _, exists := fields["quests"]; exists {
		t.Fatal("PlayerSnapshot leaked quest journal")
	}
	empty, _ := json.Marshal(BuildQuestJournalSummary(nil))
	if string(empty) != "{\"activeQuests\":[],\"questHistory\":[]}" {
		t.Fatalf("empty journal must use arrays: %s", empty)
	}
}

func TestQuestJournalPartitionsReadyAndCompleted(t *testing.T) {
	ready := character.QuestProgress{QuestID: "rookguard_first_steps_beyond_stone", Status: character.QuestStatusReadyToTurnIn, AcceptedAtUnix: 1}
	completed := character.QuestProgress{QuestID: "rookguard_first_steps_beyond_stone", Status: character.QuestStatusCompleted, AcceptedAtUnix: 1, CompletedAtUnix: 2}
	journal := BuildQuestJournalSummary([]character.QuestProgress{ready, completed})
	if len(journal.ActiveQuests) != 1 || journal.ActiveQuests[0].Status != character.QuestStatusReadyToTurnIn {
		t.Fatalf("ready quest partitioned incorrectly: %+v", journal)
	}
	if len(journal.QuestHistory) != 1 || journal.QuestHistory[0].CompletedAtUnix != 2 {
		t.Fatalf("completed quest partitioned incorrectly: %+v", journal)
	}
}

func TestBuildInventorySummaryIncludesBattleAxe(t *testing.T) {
	summary := BuildInventorySummary([]character.InventoryItem{{
		InstanceID: "inventory-item-1",
		ItemID:     "battle_axe",
		Quantity:   1,
	}})

	if len(summary) != 1 {
		t.Fatalf("expected 1 inventory summary item, got %d", len(summary))
	}

	item := summary[0]
	if item.InstanceID != "inventory-item-1" {
		t.Fatalf("expected inventory-item-1 instance id, got %q", item.InstanceID)
	}
	if item.Definition.ItemID != "battle_axe" {
		t.Fatalf("expected battle_axe definition, got %q", item.Definition.ItemID)
	}
	if item.Definition.Name != "Battle Axe" {
		t.Fatalf("expected Battle Axe definition name, got %q", item.Definition.Name)
	}
}

func TestPlayerToSnapshotUsesLevelAdjustedMaxVitals(t *testing.T) {
	stats := character.NewBasePlayerStats()
	snapshot := PlayerToSnapshot(world.RuntimePlayer{
		PlayerID:       "player-1",
		Name:           "Noahk",
		CharacterLevel: character.Progress{Level: 3},
		CurrentHP:      100,
		CurrentMana:    100,
		Stats:          stats,
	})

	if snapshot.Stats.MaxHP != 116 {
		t.Fatalf("expected level-adjusted max HP 116, got %d", snapshot.Stats.MaxHP)
	}
	if snapshot.Stats.MaxMana != 110 {
		t.Fatalf("expected level-adjusted max mana 110, got %d", snapshot.Stats.MaxMana)
	}
}
