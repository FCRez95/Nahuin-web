package world

import (
	"errors"
	"testing"
	"time"
)

func TestEntityRevisionAllocatorSharesOneVersionAndIncreasesAcrossKinds(t *testing.T) {
	state := NewState()
	at := time.Date(2026, 7, 29, 8, 0, 0, 0, time.UTC)
	player := &RuntimePlayer{PlayerID: "player", ZoneID: "zone"}
	monster := &RuntimeMonster{MonsterID: "monster", ZoneID: "zone"}
	loot := &LootContainer{ContainerID: "loot", ZoneID: "zone"}

	state.Lock()
	state.EnsureEntityRevisionAvailableLocked()
	first := state.CommitEntityPublicationGroupLocked(at, EntityPublicationMutation{
		Entities: EntityMutationSet{
			Players:        []*RuntimePlayer{player, player, nil},
			Monsters:       []*RuntimeMonster{monster, monster},
			LootContainers: []*LootContainer{loot, loot},
		},
		Removals: []EntityRemovalIntent{
			{Kind: SpatialEntityMonster, EntityID: "gone", ZoneID: "zone"},
			{Kind: SpatialEntityMonster, EntityID: "gone", ZoneID: "zone"},
		},
	})
	state.EnsureEntityRevisionAvailableLocked()
	second := state.CommitEntityMutationLocked(at.Add(time.Millisecond), EntityMutationSet{
		Monsters: []*RuntimeMonster{monster},
	})
	state.Unlock()

	if first.Version.Revision != 1 || second.Revision != 2 {
		t.Fatalf("revisions = %d then %d, want 1 then 2", first.Version.Revision, second.Revision)
	}
	if player.ReplicationVersion != first.Version ||
		loot.ReplicationVersion != first.Version {
		t.Fatalf("shared version was not assigned: player=%+v loot=%+v commit=%+v",
			player.ReplicationVersion,
			loot.ReplicationVersion,
			first.Version,
		)
	}
	if monster.ReplicationVersion != second {
		t.Fatalf("monster version = %+v, want %+v", monster.ReplicationVersion, second)
	}
	if len(first.Tombstones) != 1 ||
		first.Tombstones[0].Revision != first.Version.Revision ||
		!first.Tombstones[0].Valid() {
		t.Fatalf("tombstones = %+v", first.Tombstones)
	}
	if !first.Version.Valid() || !second.Valid() {
		t.Fatalf("invalid committed versions: first=%+v second=%+v", first.Version, second)
	}
}

func TestEntityRevisionExhaustionFailsBeforeCanonicalMutation(t *testing.T) {
	state := NewState()
	state.lastEntityRevision = MaxEntityRevision
	player := &RuntimePlayer{PlayerID: "player", ZoneID: "before"}

	defer func() {
		recovered := recover()
		if !errors.Is(asError(recovered), ErrEntityRevisionExhausted) {
			t.Fatalf("panic = %v, want %v", recovered, ErrEntityRevisionExhausted)
		}
		if player.ZoneID != "before" {
			t.Fatalf("canonical player changed before exhaustion failure: %+v", player)
		}
	}()

	state.Lock()
	defer state.Unlock()
	state.EnsureEntityRevisionAvailableLocked()
	player.ZoneID = "after"
}

func TestEntityRevisionNoOpsDoNotAllocateAndCopiesRetainVersions(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player", Position{X: 1, Y: 1})
	state.AddOrUpdatePlayer(player)
	monster := CreateMonsterInZone("zone", "monster", testMonster(t, "slime"), Position{X: 2, Y: 2})
	loot := &LootContainer{ContainerID: "loot", ZoneID: "zone"}

	state.Lock()
	state.EnsureEntityRevisionAvailableLocked()
	state.CommitEntityMutationLocked(time.Now(), EntityMutationSet{
		Monsters:       []*RuntimeMonster{monster},
		LootContainers: []*LootContainer{loot},
	})
	before := state.lastEntityRevision
	state.Unlock()

	state.AddOrUpdatePlayer(nil)
	if _, _, removed := state.RemovePlayer("missing"); removed {
		t.Fatal("missing player was removed")
	}
	if _, removed := state.RemoveLootContainer("missing"); removed {
		t.Fatal("missing loot was removed")
	}
	if state.lastEntityRevision != before {
		t.Fatalf("no-op revision = %d, want %d", state.lastEntityRevision, before)
	}

	playerCopy := copyRuntimePlayer(player)
	monsterCopy := DetachRuntimeMonster(monster)
	lootCopy := DetachLootContainer(loot)
	if playerCopy.ReplicationVersion != player.ReplicationVersion ||
		monsterCopy.ReplicationVersion != monster.ReplicationVersion ||
		lootCopy.ReplicationVersion != loot.ReplicationVersion {
		t.Fatalf(
			"copies lost versions: player=%+v monster=%+v loot=%+v",
			playerCopy.ReplicationVersion,
			monsterCopy.ReplicationVersion,
			lootCopy.ReplicationVersion,
		)
	}
}

func TestMovePlayerToZoneSharesArrivalAndDepartureRevision(t *testing.T) {
	state := NewState()
	state.SetGameplayMaps(map[string]*GameplayMap{
		ZoneRookGuard2: testGameplayMap(
			ZoneRookGuard2,
			[]Cell{{X: 6, Y: 4}},
		),
	})
	player := testRuntimePlayer("player", Position{X: 1, Y: 1})
	player.ZoneID = ZoneRookGuard1
	state.AddOrUpdatePlayer(player)
	before := player.ReplicationVersion.Revision

	result := state.MovePlayerToZone(
		player.PlayerID,
		ZoneRookGuard1,
		ZoneRookGuard2,
		RookGuardStageTwoStartPosition,
	)
	if !result.Accepted {
		t.Fatalf("transition failed: %+v", result)
	}
	if result.Player.ReplicationVersion.Revision <= before ||
		result.Departure.Revision != result.Player.ReplicationVersion.Revision ||
		result.Departure.EntityID != player.PlayerID ||
		result.Departure.ZoneID != ZoneRookGuard1 {
		t.Fatalf("arrival/departure versions do not match: %+v", result)
	}
}

func TestUpdatePlayerStatusEffectsCommitsStableExpirationProjection(t *testing.T) {
	state := NewState()
	player := testRuntimePlayer("player", Position{})
	state.AddOrUpdatePlayer(player)
	player.ActiveEffects = []PlayerStatusEffect{{
		EffectType:           PlayerStatusEffectBuff,
		ExpiresAtUnix:        2_000,
		MovementSpeedPercent: 25,
	}}
	before := player.ReplicationVersion.Revision

	groups := state.UpdatePlayerStatusEffects(time.UnixMilli(2_000), nil)
	if len(groups) != 1 {
		t.Fatalf("expiration groups = %+v", groups)
	}
	group := groups[0]
	if group.Version.Revision <= before ||
		group.Facts.Player.ReplicationVersion != group.Version ||
		group.Facts.ProjectedAtUnix != group.Version.ChangedAtUnix ||
		len(group.Facts.Player.ActiveEffects) != 0 {
		t.Fatalf("expiration group = %+v", group)
	}
	if repeated := PlayerRealtimeFactsAt(
		group.Facts.Player,
		nil,
		group.Version.ChangedAtUnix,
	); repeated.ProjectedAtUnix != group.Facts.ProjectedAtUnix ||
		len(repeated.Player.ActiveEffects) != 0 {
		t.Fatalf("repeated projection changed: %+v", repeated)
	}
}

func asError(value any) error {
	err, _ := value.(error)
	return err
}
