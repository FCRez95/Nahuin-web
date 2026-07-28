package world

import (
	"testing"

	"nahuin/server/internal/character"
)

func TestSnapshotCopiesInZoneCapturesOneDetachedCompleteBaseline(t *testing.T) {
	state := NewState()
	self := &RuntimePlayer{
		PlayerID: "self",
		ZoneID:   ZoneRookGuard2,
		Quests: []character.QuestProgress{{
			QuestID: "quest",
			Requirements: []character.QuestRequirementProgress{{
				RequirementID: "requirement",
				CurrentCount:  1,
			}},
		}},
	}
	other := &RuntimePlayer{PlayerID: "other", ZoneID: ZoneRookGuard2}
	hidden := &RuntimePlayer{PlayerID: "hidden", ZoneID: ZoneRookGuard1}
	state.Players[self.PlayerID] = self
	state.Players[other.PlayerID] = other
	state.Players[hidden.PlayerID] = hidden
	state.Monsters["monster"] = &RuntimeMonster{
		MonsterID: "monster",
		ZoneID:    ZoneRookGuard2,
		ActiveEffects: []MonsterStatusEffect{{
			EffectType: MonsterStatusEffectBurn,
		}},
	}
	state.LootContainers["loot"] = &LootContainer{
		ContainerID: "loot",
		ZoneID:      ZoneRookGuard2,
		Items:       []LootItemInstance{{InstanceID: "item"}},
	}

	snapshot := state.SnapshotCopiesInZone(ZoneRookGuard2, "self", true)
	if snapshot.Player == nil || snapshot.Player.PlayerID != "self" ||
		len(snapshot.Players) != 1 || snapshot.Players[0].PlayerID != "other" ||
		len(snapshot.Monsters) != 1 ||
		len(snapshot.LootContainers) != 1 ||
		snapshot.NPCs == nil {
		t.Fatalf("incomplete snapshot copies: %+v", snapshot)
	}

	self.Quests[0].Requirements[0].CurrentCount = 9
	state.Monsters["monster"].ActiveEffects[0].EffectType = MonsterStatusEffectSlow
	state.LootContainers["loot"].Items[0].InstanceID = "mutated"
	if snapshot.Player.Quests[0].Requirements[0].CurrentCount != 1 ||
		snapshot.Monsters[0].ActiveEffects[0].EffectType != MonsterStatusEffectBurn ||
		snapshot.LootContainers[0].Items[0].InstanceID != "item" {
		t.Fatalf("snapshot copies retained mutable state: %+v", snapshot)
	}
}

func TestSnapshotCopiesInZoneCanHideOtherPlayers(t *testing.T) {
	state := NewState()
	state.Players["self"] = &RuntimePlayer{PlayerID: "self", ZoneID: ZoneRookGuard1}
	state.Players["other"] = &RuntimePlayer{PlayerID: "other", ZoneID: ZoneRookGuard1}

	snapshot := state.SnapshotCopiesInZone(ZoneRookGuard1, "self", false)
	if snapshot.Player == nil || snapshot.Players == nil || len(snapshot.Players) != 0 {
		t.Fatalf("private-zone snapshot = %+v", snapshot)
	}
}
