package protocol

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

func TestMonsterStateDoesNotExposeLairOwnership(t *testing.T) {
	monster := world.CreateMonsterInZone(
		world.ZoneRookGuard2,
		"lair/location/slime/1",
		testMonster(t, "slime"),
		world.Position{X: 3, Y: 17},
	)
	if monster == nil {
		t.Fatal("expected monster")
	}
	monster.LairID = "lair"
	monster.RespawnLocationID = "location"
	monster.RespawnSlotID = monster.MonsterID

	encoded, err := json.Marshal(BuildMonsterStateMessage([]world.RuntimeMonster{*monster}))
	if err != nil {
		t.Fatal(err)
	}
	for _, privateField := range []string{"lairId", "respawnLocationId", "respawnSlotId", "respawnAtUnixMilli"} {
		if strings.Contains(string(encoded), privateField) {
			t.Fatalf("monster_state exposed server-only field %q: %s", privateField, encoded)
		}
	}
}

func TestQuestJournalUsesStaticOrderAndStaysPrivate(t *testing.T) {
	registry := testContentRegistry(t)
	progress := character.QuestProgress{QuestID: "rookguard_first_steps_beyond_stone", Status: character.QuestStatusActive, AcceptedAtUnix: 123, Requirements: []character.QuestRequirementProgress{{RequirementID: "return_to_gateway_crystal", CurrentCount: 1}}}
	journal := BuildQuestJournalSummary(registry, []character.QuestProgress{progress})
	if len(journal.ActiveQuests) != 1 || len(journal.QuestHistory) != 0 {
		t.Fatalf("unexpected partition: %+v", journal)
	}
	quest := journal.ActiveQuests[0]
	if quest.Requirements[0].RequirementID != "speak_with_crys" || quest.Requirements[0].CurrentCount != 0 || quest.Requirements[1].CurrentCount != 1 {
		t.Fatalf("unexpected requirement join: %+v", quest.Requirements)
	}
	player := world.RuntimePlayer{
		PlayerID:           "player-1",
		ZoneID:             world.ZoneRookGuard2,
		Stats:              character.NewBasePlayerStats(),
		Quests:             []character.QuestProgress{progress},
		ReplicationVersion: testEntityVersion(1),
	}
	facts := world.PlayerRealtimeFactsAt(player, registry.Items(), 1)
	snapshot, err := BuildWorldSnapshot(registry, world.ZoneRookGuard2, nil, nil, nil, &facts, []world.RuntimePlayer{{
		PlayerID:           "other",
		ZoneID:             world.ZoneRookGuard2,
		Quests:             []character.QuestProgress{progress},
		ReplicationVersion: testEntityVersion(2),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Payload.Quests.ActiveQuests) != 1 {
		t.Fatal("self journal missing")
	}
	encoded, _ := json.Marshal(SelfPlayerToSnapshot(facts))
	if string(encoded) == "" || json.Valid(encoded) == false {
		t.Fatal("invalid player snapshot")
	}
	var fields map[string]any
	_ = json.Unmarshal(encoded, &fields)
	if _, exists := fields["quests"]; exists {
		t.Fatal("self snapshot leaked quest journal")
	}
	empty, _ := json.Marshal(BuildQuestJournalSummary(registry, nil))
	if string(empty) != "{\"activeQuests\":[],\"questHistory\":[]}" {
		t.Fatalf("empty journal must use arrays: %s", empty)
	}
}

func TestQuestJournalPartitionsReadyAndCompleted(t *testing.T) {
	registry := testContentRegistry(t)
	ready := character.QuestProgress{QuestID: "rookguard_first_steps_beyond_stone", Status: character.QuestStatusReadyToTurnIn, AcceptedAtUnix: 1}
	completed := character.QuestProgress{QuestID: "rookguard_first_steps_beyond_stone", Status: character.QuestStatusCompleted, AcceptedAtUnix: 1, CompletedAtUnix: 2}
	journal := BuildQuestJournalSummary(registry, []character.QuestProgress{ready, completed})
	if len(journal.ActiveQuests) != 1 || journal.ActiveQuests[0].Status != character.QuestStatusReadyToTurnIn {
		t.Fatalf("ready quest partitioned incorrectly: %+v", journal)
	}
	if len(journal.QuestHistory) != 1 || journal.QuestHistory[0].CompletedAtUnix != 2 {
		t.Fatalf("completed quest partitioned incorrectly: %+v", journal)
	}
}

func TestWorldSnapshotJoinsZoneNPCsAndFailsOnMissingDefinition(t *testing.T) {
	registry := testContentRegistry(t)
	crystal := world.RuntimeNPC{PlacementID: "rookguard_gateway_crystal_1", NPCID: content.NPCIDRookGuardGatewayCrystal, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 6, Y: 6}, BodyRadius: 0.35}
	crys := world.RuntimeNPC{PlacementID: "rookguard_crys_1", NPCID: content.NPCIDRookGuardCrys, ZoneID: world.ZoneRookGuard2, Position: world.Position{X: 30, Y: 31}, BodyRadius: 0.35}
	owner := testSnapshotOwner(registry, world.ZoneRookGuard2)
	snapshot, err := BuildWorldSnapshot(registry, world.ZoneRookGuard2, nil, []world.RuntimeNPC{crys, crystal}, nil, owner, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Payload.NPCs) != 2 {
		t.Fatalf("expected two Stage 2 NPC snapshots, got %+v", snapshot.Payload.NPCs)
	}
	npc := snapshot.Payload.NPCs[1]
	if npc.PlacementID != "rookguard_gateway_crystal_1" ||
		npc.NPCID != content.NPCIDRookGuardGatewayCrystal || npc.Name != "RookGuard Gateway Crystal" || npc.ZoneID != world.ZoneRookGuard2 || npc.Position != (world.Position{X: 6, Y: 6}) || npc.BodyRadius != 0.35 || npc.InteractionDistance != 6 || npc.VisualID != content.NPCIDRookGuardGatewayCrystal {
		t.Fatalf("unexpected NPC snapshot: %+v", npc)
	}
	crysSnapshot := snapshot.Payload.NPCs[0]
	if crysSnapshot.PlacementID != "rookguard_crys_1" ||
		crysSnapshot.NPCID != content.NPCIDRookGuardCrys || crysSnapshot.Name != "Crys" || crysSnapshot.Position != (world.Position{X: 30, Y: 31}) || crysSnapshot.InteractionDistance != 1 || crysSnapshot.VisualID != content.NPCIDRookGuardCrys {
		t.Fatalf("unexpected Crys snapshot: %+v", crysSnapshot)
	}
	secondCrystal := crystal
	secondCrystal.PlacementID = "rookguard_gateway_crystal_2"
	secondCrystal.Position = world.Position{X: 7, Y: 6}
	sharedDefinition, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		[]world.RuntimeNPC{crystal, secondCrystal},
		nil,
		owner,
		nil,
	)
	if err != nil || len(sharedDefinition.Payload.NPCs) != 2 ||
		sharedDefinition.Payload.NPCs[0].NPCID !=
			sharedDefinition.Payload.NPCs[1].NPCID {
		t.Fatalf("snapshot rejected repeated NPC definition: %+v err=%v", sharedDefinition, err)
	}
	duplicatePlacement := secondCrystal
	duplicatePlacement.PlacementID = crystal.PlacementID
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		[]world.RuntimeNPC{crystal, duplicatePlacement},
		nil,
		owner,
		nil,
	); err == nil {
		t.Fatal("snapshot accepted duplicate NPC placement identity")
	}
	stageOne, err := BuildWorldSnapshot(registry, world.ZoneRookGuard1, nil, nil, nil, testSnapshotOwner(registry, world.ZoneRookGuard1), nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(stageOne)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) == "" || len(stageOne.Payload.NPCs) != 0 {
		t.Fatalf("Stage 1 should have an empty NPC list: %s", encoded)
	}
	var envelope map[string]any
	if err := json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatal(err)
	}
	payload := envelope["payload"].(map[string]any)
	if npcs, ok := payload["npcs"].([]any); !ok || len(npcs) != 0 {
		t.Fatalf("empty NPCs must serialize as []: %s", encoded)
	}
	if loot, ok := payload["lootContainers"].([]any); !ok || len(loot) != 0 {
		t.Fatalf("empty loot containers must serialize as []: %s", encoded)
	}

	if _, err := BuildWorldSnapshot(registry, world.ZoneRookGuard2, nil, []world.RuntimeNPC{{PlacementID: "missing_1", NPCID: "missing", ZoneID: world.ZoneRookGuard2, BodyRadius: 0.35}}, nil, owner, nil); err == nil {
		t.Fatal("a collision-active NPC without content must fail snapshot projection")
	}
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard1,
		nil,
		[]world.RuntimeNPC{crystal},
		nil,
		testSnapshotOwner(registry, world.ZoneRookGuard1),
		nil,
	); err == nil {
		t.Fatal("snapshot builder accepted an NPC from another zone")
	}
}

func TestWorldSnapshotRequiresOwnerAndRejectsCrossZoneProjections(t *testing.T) {
	registry := testContentRegistry(t)
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		nil,
		nil,
		nil,
		nil,
	); err == nil {
		t.Fatal("snapshot accepted a missing owner")
	}

	owner := testSnapshotOwner(registry, world.ZoneRookGuard2)
	otherZonePlayer := world.RuntimePlayer{
		PlayerID:           "other",
		ZoneID:             world.ZoneRookGuard1,
		ReplicationVersion: testEntityVersion(2),
	}
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		nil,
		nil,
		owner,
		[]world.RuntimePlayer{otherZonePlayer},
	); err == nil {
		t.Fatal("snapshot accepted a public player from another zone")
	}

	otherZoneMonster := world.RuntimeMonster{
		MonsterID:          "monster",
		ZoneID:             world.ZoneRookGuard1,
		ReplicationVersion: testEntityVersion(2),
	}
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		[]world.RuntimeMonster{otherZoneMonster},
		nil,
		nil,
		owner,
		nil,
	); err == nil {
		t.Fatal("snapshot accepted a monster from another zone")
	}
}

func TestWorldSnapshotRejectsUnversionedAuthority(t *testing.T) {
	registry := testContentRegistry(t)
	owner := testSnapshotOwner(registry, world.ZoneRookGuard2)

	unversionedOwner := *owner
	unversionedOwner.Player.ReplicationVersion = world.EntityVersion{}
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		nil,
		nil,
		&unversionedOwner,
		nil,
	); err == nil {
		t.Fatal("snapshot accepted an unversioned owner")
	}

	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		[]world.RuntimeMonster{{
			MonsterID: "monster",
			ZoneID:    world.ZoneRookGuard2,
		}},
		nil,
		nil,
		owner,
		nil,
	); err == nil {
		t.Fatal("snapshot accepted an unversioned monster")
	}
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		nil,
		[]world.LootContainer{{
			ContainerID: "loot",
			ZoneID:      world.ZoneRookGuard2,
		}},
		owner,
		nil,
	); err == nil {
		t.Fatal("snapshot accepted unversioned loot")
	}
}

func TestWorldSnapshotIncludesDetachedZoneLoot(t *testing.T) {
	registry := testContentRegistry(t)
	item, ok := registry.Items().Get("battle_axe")
	if !ok || item.Equipment == nil {
		t.Fatal("battle axe definition is unavailable")
	}
	loot := []world.LootContainer{{
		ContainerID:        "loot-1",
		ZoneID:             world.ZoneRookGuard2,
		ReplicationVersion: testEntityVersion(2),
		Items: []world.LootItemInstance{{
			InstanceID: "loot-item-1",
			ItemID:     item.ItemID,
			Quantity:   1,
			Definition: item,
		}},
	}}

	snapshot, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		nil,
		loot,
		testSnapshotOwner(registry, world.ZoneRookGuard2),
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Payload.LootContainers) != 1 ||
		snapshot.Payload.LootContainers[0].Items[0].Definition.Name != "Battle Axe" {
		t.Fatalf("snapshot loot = %+v", snapshot.Payload.LootContainers)
	}

	loot[0].Items[0].InstanceID = "mutated"
	loot[0].Items[0].Definition.Equipment.AllowedSlots[0] = content.EquipmentSlotHead
	if snapshot.Payload.LootContainers[0].Items[0].InstanceID != "loot-item-1" ||
		snapshot.Payload.LootContainers[0].Items[0].Definition.Equipment.AllowedSlots[0] ==
			content.EquipmentSlotHead {
		t.Fatalf("snapshot reused mutable loot storage: %+v", snapshot.Payload.LootContainers)
	}

	otherZone := loot
	otherZone[0].ZoneID = world.ZoneRookGuard1
	if _, err := BuildWorldSnapshot(
		registry,
		world.ZoneRookGuard2,
		nil,
		nil,
		otherZone,
		testSnapshotOwner(registry, world.ZoneRookGuard2),
		nil,
	); err == nil {
		t.Fatal("snapshot accepted loot from another zone")
	}
}

func TestEnterWorldFailureCodeIsStableAndOptional(t *testing.T) {
	generic, err := json.Marshal(BuildEnterWorldFailedMessage("unavailable"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(generic), `"code"`) {
		t.Fatalf("generic failure unexpectedly encoded a code: %s", generic)
	}

	pending, err := json.Marshal(BuildTypedEnterWorldFailedMessage(
		EnterWorldFailurePersistencePending,
		"still saving",
	))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(
		string(pending),
		`"code":"persistence_pending"`,
	) {
		t.Fatalf("typed pending failure = %s", pending)
	}
}

func TestBuildInventorySummaryIncludesBattleAxe(t *testing.T) {
	registry := testContentRegistry(t)
	summary, err := BuildInventorySummary(registry.Items(), []character.InventoryItem{{
		InstanceID: "inventory-item-1",
		ItemID:     "battle_axe",
		Quantity:   1,
	}})
	if err != nil {
		t.Fatal(err)
	}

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

func TestCoinsRemainPrivateFromSharedPlayerMessages(t *testing.T) {
	registry := testContentRegistry(t)
	player := world.RuntimePlayer{
		PlayerID:           "player-1",
		ZoneID:             world.ZoneRookGuard2,
		CharacterLevel:     character.Progress{Level: 1},
		Stats:              character.NewBasePlayerStats(),
		Coins:              1_000,
		ReplicationVersion: testEntityVersion(1),
	}
	other := player
	other.PlayerID = "other"
	other.ReplicationVersion = testEntityVersion(2)
	facts := world.PlayerRealtimeFactsAt(player, registry.Items(), 1)
	worldSnapshot, err := BuildWorldSnapshot(registry, world.ZoneRookGuard2, nil, nil, nil, &facts, []world.RuntimePlayer{other})
	if err != nil {
		t.Fatal(err)
	}
	messages := []any{
		SelfPlayerToSnapshot(facts),
		worldSnapshot,
		BuildPlayerJoinedMessage(&player),
		BuildPlayerStateMessage(player),
	}
	for _, message := range messages {
		encoded, err := json.Marshal(message)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), `"coins"`) {
			t.Fatalf("shared message leaked coins: %s", encoded)
		}
	}
	summary, err := BuildCharacterSummaryResponse(registry, &player)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Coins != 1_000 {
		t.Fatalf("owner summary coins = %d", summary.Coins)
	}
}

func TestInventoryProjectionFailsWithoutPartialResults(t *testing.T) {
	registry := testContentRegistry(t)
	inventory := []character.InventoryItem{
		{InstanceID: "known", ItemID: "cloth_boots", Quantity: 1},
		{InstanceID: "unknown", ItemID: "missing", Quantity: 1},
	}

	if summary, err := BuildInventorySummary(registry.Items(), inventory); err == nil || summary != nil {
		t.Fatalf("unknown item projection = %+v, err=%v", summary, err)
	}
	if summary, err := BuildInventorySummary(nil, inventory[:1]); err == nil || summary != nil {
		t.Fatalf("nil registry projection = %+v, err=%v", summary, err)
	}

	player := world.RuntimePlayer{
		PlayerID: "player", CharacterLevel: character.Progress{Level: 1},
		Stats: character.NewBasePlayerStats(), Inventory: inventory,
	}
	if summary, err := BuildCharacterSummaryResponse(registry, &player); err == nil ||
		!reflect.DeepEqual(summary, CharacterSummaryResponse{}) {
		t.Fatalf("character summary hid projection failure: %+v err=%v", summary, err)
	}
}

func TestInventoryProjectionUsesSuppliedItemRegistry(t *testing.T) {
	defaultRegistry := testContentRegistry(t)
	customBoots, _ := defaultRegistry.Items().Get("cloth_boots")
	customBoots.Name = "Custom Boots"
	customItems, err := content.NewItemRegistry([]content.ItemDefinition{customBoots})
	if err != nil {
		t.Fatal(err)
	}
	inventory := []character.InventoryItem{{
		InstanceID: "stack", ItemID: "cloth_boots", Quantity: 1,
	}}
	defaultSummary, err := BuildInventorySummary(defaultRegistry.Items(), inventory)
	if err != nil {
		t.Fatal(err)
	}
	customSummary, err := BuildInventorySummary(customItems, inventory)
	if err != nil {
		t.Fatal(err)
	}
	if defaultSummary[0].Definition.Name != "Cloth Boots" ||
		customSummary[0].Definition.Name != "Custom Boots" {
		t.Fatalf("projection ignored supplied registry: default=%+v custom=%+v", defaultSummary, customSummary)
	}
}

func testContentRegistry(t *testing.T) *content.Registry {
	t.Helper()
	registry, err := testRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry
}

func testSnapshotOwner(
	registry *content.Registry,
	zoneID string,
) *world.PlayerRealtimeFacts {
	player := world.RuntimePlayer{
		PlayerID:           "snapshot-owner",
		Name:               "Owner",
		ZoneID:             zoneID,
		CharacterLevel:     character.Progress{Level: 1},
		Stats:              character.NewBasePlayerStats(),
		CurrentHP:          100,
		CurrentMana:        100,
		ReplicationVersion: testEntityVersion(1),
	}
	facts := world.PlayerRealtimeFactsAt(player, registry.Items(), 1)
	return &facts
}

func testEntityVersion(revision world.EntityRevision) world.EntityVersion {
	return world.EntityVersion{
		Revision:      revision,
		ChangedAtUnix: 1,
	}
}
