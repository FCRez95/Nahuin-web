package world

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"

	"nahuin/server/internal/character"
)

func TestPlayerPersistenceRevisionAndAcknowledgement(t *testing.T) {
	state := NewState()
	player := BuildDevPlayer()
	player.PlayerID = "revision-player"
	if err := state.InitializePlayerPersistence(player, 7); err != nil {
		t.Fatal(err)
	}
	state.AddOrUpdatePlayer(player)

	state.Lock()
	state.AdvancePlayerPersistenceRevisionLocked(player)
	firstDirtySince := player.persistenceDirtySince
	state.AdvancePlayerPersistenceRevisionLocked(player)
	state.Unlock()

	status, ok := state.PlayerPersistenceStatus(player.PlayerID)
	if !ok {
		t.Fatal("player status was not found")
	}
	if status.Revision != 9 || status.PersistedRevision != 7 || !status.Dirty ||
		status.DirtySince.IsZero() {
		t.Fatalf("unexpected dirty status: %+v", status)
	}
	if !status.DirtySince.Equal(firstDirtySince) {
		t.Fatalf("dirtySince moved while already dirty: got %v want %v", status.DirtySince, firstDirtySince)
	}

	if err := state.AcknowledgePlayerPersistence(player.PlayerID, 8); err != nil {
		t.Fatal(err)
	}
	status, _ = state.PlayerPersistenceStatus(player.PlayerID)
	if !status.Dirty || status.PersistedRevision != 8 || status.DirtySince.IsZero() {
		t.Fatalf("older acknowledgement cleared newer mutation: %+v", status)
	}

	if err := state.AcknowledgePlayerPersistence(player.PlayerID, 9); err != nil {
		t.Fatal(err)
	}
	status, _ = state.PlayerPersistenceStatus(player.PlayerID)
	if status.Dirty || status.PersistedRevision != 9 || !status.DirtySince.IsZero() {
		t.Fatalf("covering acknowledgement did not clean player: %+v", status)
	}
}

func TestRemoveAndRestorePlayerPersistenceSnapshotIsDeepAndAtomic(t *testing.T) {
	state := NewState()
	player := BuildDevPlayer()
	player.PlayerID = "snapshot-player"
	player.Inventory = append(player.Inventory, testInventoryItem())
	if err := state.InitializePlayerPersistence(player, 3); err != nil {
		t.Fatal(err)
	}
	state.AddOrUpdatePlayer(player)
	state.Lock()
	state.AdvancePlayerPersistenceRevisionLocked(player)
	state.Unlock()

	snapshot, ok := state.RemovePlayerForPersistence(player.PlayerID)
	if !ok {
		t.Fatal("expected snapshot")
	}
	if _, ok := state.PlayerCopy(player.PlayerID); ok {
		t.Fatal("player remained visible after atomic removal")
	}
	player.Inventory[0].Quantity = 99
	if snapshot.Player.Inventory[0].Quantity == 99 {
		t.Fatal("snapshot inventory aliases the removed runtime player")
	}
	if snapshot.Revision != 4 || snapshot.PersistedRevision != 3 || snapshot.DirtySince.IsZero() {
		t.Fatalf("unexpected snapshot metadata: %+v", snapshot)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encoded, []byte(`"Removal"`)) ||
		bytes.Contains(encoded, []byte(`"ReplicationVersion"`)) {
		t.Fatalf("in-process replication metadata entered persistence JSON: %s", encoded)
	}

	restoredResult, err := state.RestorePlayerFromPersistence(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if restoredResult.ReplicationVersion.Revision <= snapshot.Player.ReplicationVersion.Revision {
		t.Fatalf(
			"restored replication version = %+v, removed player version = %+v",
			restoredResult.ReplicationVersion,
			snapshot.Player.ReplicationVersion,
		)
	}
	restored, ok := state.PlayerPersistenceSnapshot(player.PlayerID)
	if !ok || restored.Revision != snapshot.Revision ||
		restored.PersistedRevision != snapshot.PersistedRevision ||
		!restored.DirtySince.Equal(snapshot.DirtySince) {
		t.Fatalf("restored metadata differs: %+v", restored)
	}
}

func TestPersistenceStatusSummaryAndRevisionValidation(t *testing.T) {
	state := NewState()
	if err := state.InitializePlayerPersistence(BuildDevPlayer(), -1); !errors.Is(err, ErrInvalidPersistenceRevision) {
		t.Fatalf("negative revision error = %v", err)
	}

	player := BuildDevPlayer()
	player.PlayerID = "dirty"
	state.AddOrUpdatePlayer(player)
	state.Lock()
	state.AdvancePlayerPersistenceRevisionLocked(player)
	player.persistenceDirtySince = time.Now().Add(-2 * time.Second)
	state.Unlock()

	summary := state.PersistenceStatusSummary(time.Now())
	if summary.Players != 1 || summary.DirtyPlayers != 1 || summary.OldestDirtyAge < time.Second {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if err := state.AcknowledgePlayerPersistence(player.PlayerID, 2); !errors.Is(err, ErrInvalidPersistenceRevision) {
		t.Fatalf("future acknowledgement error = %v", err)
	}
}

func TestPersistenceRevisionOverflowFailsClosed(t *testing.T) {
	state := NewState()
	player := BuildDevPlayer()
	player.PlayerID = "overflow-player"
	player.CurrentMana = 10
	player.persistenceRevision = math.MaxInt64
	player.persistedRevision = math.MaxInt64
	state.AddOrUpdatePlayer(player)

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		state.BeginPlayerSpellCreation(player.PlayerID, 5)
	}()
	recoveredErr, ok := recovered.(error)
	if !ok || !errors.Is(recoveredErr, ErrPersistenceRevisionExhausted) {
		t.Fatalf("panic = %v", recovered)
	}
	snapshot, ok := state.PlayerPersistenceSnapshot(player.PlayerID)
	if !ok {
		t.Fatal("overflow player disappeared")
	}
	if snapshot.Revision != math.MaxInt64 ||
		snapshot.Player.CurrentMana != 10 ||
		snapshot.Player.PreparedSpell != nil {
		t.Fatalf("overflow exposed a partial durable mutation: %+v", snapshot)
	}
}

func testInventoryItem() character.InventoryItem {
	return character.InventoryItem{InstanceID: "one", ItemID: "health_potion", Quantity: 1}
}
