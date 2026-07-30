package persistence

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

func TestLoadRuntimePlayerDoesNotApplyDevDefaults(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, nil, nil, 0)
	defer closeServer()

	player, err := store.LoadRuntimePlayer(context.Background(), "character-1", "test-token")
	if err != nil {
		t.Fatalf("LoadRuntimePlayer returned error: %v", err)
	}

	if player.Equipment.Head != "" ||
		player.Equipment.Chest != "" ||
		player.Equipment.Legs != "" ||
		player.Equipment.Feet != "" ||
		player.Equipment.MainHand != "" ||
		player.Equipment.OffHand != "" {
		t.Fatalf("expected empty database equipment, got %+v", player.Equipment)
	}

	if player.Stats.Skills.AxeFighting != nil {
		t.Fatalf("expected unloaded axe skill to be nil, got %+v", player.Stats.Skills.AxeFighting)
	}

	if player.MagicSpecializationPoints != 2 {
		t.Fatalf("expected 2 magic specialization points, got %d", player.MagicSpecializationPoints)
	}
	if player.Coins != 17 {
		t.Fatalf("expected 17 coins, got %d", player.Coins)
	}

	if !player.IsFirstLogin {
		t.Fatal("expected first-login flag to load")
	}

	if len(player.Magic.OwnedElements) != 0 || len(player.Magic.Paths) != 0 {
		t.Fatalf("expected empty magic knowledge from empty database rows, got %+v", player.Magic)
	}

	assertSkillsJSON(t, player.Stats.Skills, "{}")
}

func TestCharacterRowCoinsDefaultToZeroWhenAbsent(t *testing.T) {
	var row characterRow
	if err := json.Unmarshal([]byte(`{"id":"character-1"}`), &row); err != nil {
		t.Fatal(err)
	}
	if row.Coins != 0 {
		t.Fatalf("absent coins decoded as %d", row.Coins)
	}
}

func TestLoadRuntimePlayerInitializesOnlyLoadedSkillRows(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, []characterSkillRow{{
		SkillID:           "axe_fighting",
		Level:             3,
		CurrentExperience: 25,
	}}, nil, 0)
	defer closeServer()

	player, err := store.LoadRuntimePlayer(context.Background(), "character-1", "test-token")
	if err != nil {
		t.Fatalf("LoadRuntimePlayer returned error: %v", err)
	}

	if player.Stats.Skills.AxeFighting == nil {
		t.Fatal("expected axe skill to be loaded")
	}
	if player.Stats.Skills.AxeFighting.Level != 3 {
		t.Fatalf("expected axe skill level 3, got %d", player.Stats.Skills.AxeFighting.Level)
	}
	if player.Stats.Skills.SwordFighting != nil {
		t.Fatalf("expected sword skill to remain nil, got %+v", player.Stats.Skills.SwordFighting)
	}

	assertSkillsJSON(
		t,
		player.Stats.Skills,
		`{"axeFighting":{"level":3,"currentExperience":25,"experienceToNext":450}}`,
	)
}

func TestLoadRuntimePlayerRetainsRunningDistanceRemainder(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, []characterSkillRow{{
		SkillID:           string(content.SkillIDRunning),
		Level:             1,
		CurrentExperience: 0,
	}}, nil, 25)
	defer closeServer()

	player, err := store.LoadRuntimePlayer(context.Background(), "character-1", "test-token")
	if err != nil {
		t.Fatalf("LoadRuntimePlayer returned error: %v", err)
	}
	if player.RunningDistanceRemainder != 25 {
		t.Fatalf("expected Running remainder 25, got %v", player.RunningDistanceRemainder)
	}
	if player.Stats.Skills.Running == nil {
		t.Fatal("expected learned Running progress")
	}
}

func TestLoadRuntimePlayerLoadsRegisteredInventoryItems(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, nil, []characterInventoryRow{{
		ID:       "inventory-item-1",
		ItemID:   "battle_axe",
		Quantity: 1,
	}}, 0)
	defer closeServer()

	player, err := store.LoadRuntimePlayer(context.Background(), "character-1", "test-token")
	if err != nil {
		t.Fatalf("LoadRuntimePlayer returned error: %v", err)
	}

	if len(player.Inventory) != 1 {
		t.Fatalf("expected 1 inventory item, got %d", len(player.Inventory))
	}

	item := player.Inventory[0]
	if item.InstanceID != "inventory-item-1" {
		t.Fatalf("expected inventory instance id inventory-item-1, got %q", item.InstanceID)
	}
	if item.ItemID != "battle_axe" {
		t.Fatalf("expected battle_axe inventory item, got %q", item.ItemID)
	}
	if item.Quantity != 1 {
		t.Fatalf("expected quantity 1, got %d", item.Quantity)
	}
}

func TestSaveRuntimePlayerPostsDurableRuntimeState(t *testing.T) {
	var payload saveRuntimeCharacterStatePayload
	var rawPayload map[string]json.RawMessage

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/rest/v1/rpc/save_runtime_character_state" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer service-secret" {
			t.Fatalf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("apikey") != "service-secret" {
			t.Fatalf("unexpected apikey header: %q", r.Header.Get("apikey"))
		}
		if r.Header.Get("Prefer") != "" {
			t.Fatalf("unexpected Prefer header: %q", r.Header.Get("Prefer"))
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read save payload: %v", err)
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("decode save payload: %v", err)
		}
		if err := json.Unmarshal(body, &rawPayload); err != nil {
			t.Fatalf("decode raw save payload: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]SaveRuntimePlayerResult{{
			PersistedRevision: 1,
			Applied:           true,
			Covered:           true,
		}})
	}))
	defer server.Close()

	stats := character.NewBasePlayerStats()
	stats.Skills.AxeFighting = character.NewProgressPointer(3, character.ExperienceToNextSkillLevel(3))
	stats.Skills.AxeFighting.CurrentExperience = 25
	stats.Skills.Magic = character.NewProgressPointer(2, character.ExperienceToNextSkillLevel(2))
	stats.Skills.Magic.CurrentExperience = 15
	stats.Skills.Running = character.NewProgressPointer(1, character.ExperienceToNextSkillLevel(1))

	store := NewSupabaseRuntimeCharacterSaver(server.URL, "service-secret", persistenceTestItems(t))
	player := world.RuntimePlayer{
		PlayerID:       "character-1",
		Name:           "Noahk",
		ZoneID:         "zone_1",
		Position:       world.Position{X: 31.5, Y: 42.25},
		CurrentHP:      82,
		CurrentMana:    44,
		Coins:          1234,
		Stats:          stats,
		CharacterLevel: character.Progress{Level: 4, CurrentExperience: 75, ExperienceToNext: character.ExperienceToNextCharacterLevel(4)},
		Equipment: content.PlayerEquipment{
			MainHand: "battle_axe",
			OffHand:  "wooden_shield",
		},
		Inventory: []character.InventoryItem{{
			InstanceID: "inventory-item-1",
			ItemID:     "cloth_boots",
			Quantity:   2,
		}},
		Magic: magic.CharacterMagicState{
			OwnedElements: []magic.CharacterElementalMark{{
				ElementMarkID:  magic.MarkFire,
				AcquiredAtUnix: 1710000000000,
			}},
			Paths: []magic.CharacterMagicPath{{
				ElementMarkID:        magic.MarkFire,
				SpecializationMarkID: magic.MarkAttack,
				Depth:                2,
			}},
			LearnedMarks: []magic.CharacterLearnedMark{{
				MarkCategory:    magic.MarkCategoryAim,
				MarkID:          magic.MarkProjectile,
				Unlocked:        true,
				Level:           2,
				CurrentProgress: 7,
				ProgressToNext:  20,
			}},
		},
		MagicSpecializationPoints: 1,
		RunningDistanceRemainder:  25,
		Quests: []character.QuestProgress{{
			QuestID: content.QuestIDRookGuardFirstStepsBeyondStone, Status: character.QuestStatusActive, AcceptedAtUnix: 1_700_000_000_000,
			Requirements: []character.QuestRequirementProgress{
				{RequirementID: content.QuestRequirementIDSpeakWithCrys, CurrentCount: 0, RequiredCount: 1, SequenceIndex: 0},
				{RequirementID: content.QuestRequirementIDReturnToGatewayCrystal, CurrentCount: 0, RequiredCount: 1, SequenceIndex: 1},
			},
		}},
	}
	result, err := store.SaveRuntimeSnapshot(context.Background(), SaveRuntimeSnapshotRequest{
		Snapshot: world.PlayerPersistenceSnapshot{
			Player:            player,
			Revision:          1,
			PersistedRevision: 0,
		},
		ExpectedPersistedRevision: 0,
		LineageID:                 "11111111-2222-4333-8444-555555555555",
	})
	if err != nil {
		t.Fatalf("SaveRuntimeSnapshot returned error: %v", err)
	}
	if !result.Applied || !result.Covered || result.PersistedRevision != 1 {
		t.Fatalf("unexpected save result: %+v", result)
	}

	if payload.CharacterID != "character-1" {
		t.Fatalf("expected character-1, got %q", payload.CharacterID)
	}
	if payload.PersistenceRevision != 1 || payload.ExpectedPersistedRevision != 0 ||
		payload.PersistenceLineageID != "11111111-2222-4333-8444-555555555555" ||
		len(payload.PersistenceSnapshotDigest) != 64 {
		t.Fatalf("unexpected persistence identity: %+v", payload)
	}
	if rawExpected, ok := rawPayload["p_expected_persisted_revision"]; !ok ||
		string(rawExpected) != "0" {
		t.Fatalf("expected persisted revision zero was omitted: %s", rawExpected)
	}
	if payload.PositionX != 31.5 || payload.PositionY != 42.25 {
		t.Fatalf("expected saved position 31.5/42.25, got %.2f/%.2f", payload.PositionX, payload.PositionY)
	}
	if payload.Level != 4 || payload.CurrentExperience != 75 {
		t.Fatalf("expected saved level 4 xp 75, got level %d xp %d", payload.Level, payload.CurrentExperience)
	}
	if payload.CurrentHP != 82 || payload.CurrentMana != 44 {
		t.Fatalf("expected saved hp/mana 82/44, got %d/%d", payload.CurrentHP, payload.CurrentMana)
	}
	if payload.Coins != 1234 {
		t.Fatalf("expected saved coins 1234, got %d", payload.Coins)
	}
	if payload.MagicSpecializationPoints != 1 {
		t.Fatalf("expected 1 magic specialization point, got %d", payload.MagicSpecializationPoints)
	}
	if payload.RunningDistanceRemainder != 25 {
		t.Fatalf("expected Running remainder 25, got %v", payload.RunningDistanceRemainder)
	}
	if len(payload.Skills) != 3 {
		t.Fatalf("expected 3 saved skills, got %d", len(payload.Skills))
	}
	if !hasSkillSaveRow(payload.Skills, "axe_fighting", 3, 25) {
		t.Fatalf("expected saved axe skill row, got %+v", payload.Skills)
	}
	if len(payload.Equipment) != 2 {
		t.Fatalf("expected 2 equipment rows, got %d", len(payload.Equipment))
	}
	if !hasEquipmentSaveRow(payload.Equipment, "main_hand", "battle_axe") {
		t.Fatalf("expected saved battle axe equipment row, got %+v", payload.Equipment)
	}
	if len(payload.Inventory) != 1 ||
		payload.Inventory[0].ItemID != "cloth_boots" ||
		payload.Inventory[0].Quantity != 2 {
		t.Fatalf("expected saved cloth boots inventory row, got %+v", payload.Inventory)
	}
	if len(payload.ElementalMarks) != 1 || payload.ElementalMarks[0].ElementMarkID != "fire" {
		t.Fatalf("expected saved fire element mark, got %+v", payload.ElementalMarks)
	}
	if len(payload.MagicPaths) != 1 ||
		payload.MagicPaths[0].ElementMarkID != "fire" ||
		payload.MagicPaths[0].SpecializationMarkID != "attack" ||
		payload.MagicPaths[0].Depth != 2 {
		t.Fatalf("expected saved fire attack path, got %+v", payload.MagicPaths)
	}
	if len(payload.LearnedMagicMarks) != 1 ||
		payload.LearnedMagicMarks[0].MarkCategory != "aim" ||
		payload.LearnedMagicMarks[0].MarkID != "projectile" ||
		!payload.LearnedMagicMarks[0].Unlocked {
		t.Fatalf("expected saved learned projectile mark, got %+v", payload.LearnedMagicMarks)
	}
	if len(payload.Quests) != 1 ||
		payload.Quests[0].QuestID != content.QuestIDRookGuardFirstStepsBeyondStone ||
		payload.Quests[0].Requirements[0].PartialCount != 0 ||
		payload.Quests[0].CompletedAt != nil {
		t.Fatalf("expected complete active quest snapshot, got %+v", payload.Quests)
	}
}

func TestBuildSaveRuntimeCharacterStatePayloadRejectsMalformedRowsWithoutFiltering(t *testing.T) {
	items := persistenceTestItems(t)
	valid := &world.RuntimePlayer{
		PlayerID:       "character-1",
		ZoneID:         "zone_1",
		Position:       world.Position{X: 1, Y: 2},
		CurrentHP:      100,
		CurrentMana:    100,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
	}
	payload, err := buildSaveRuntimeCharacterStatePayload(items, valid)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		`"p_coins":0`,
		`"p_skills":[]`,
		`"p_equipment":[]`,
		`"p_inventory":[]`,
		`"p_elemental_marks":[]`,
		`"p_magic_paths":[]`,
		`"p_learned_magic_marks":[]`,
		`"p_quests":[]`,
	} {
		if !strings.Contains(string(encoded), required) {
			t.Fatalf("empty collection was not encoded as []: %s", encoded)
		}
	}

	tests := map[string]func(*world.RuntimePlayer){
		"NaN coordinate": func(player *world.RuntimePlayer) { player.Position.X = math.NaN() },
		"negative coins": func(player *world.RuntimePlayer) { player.Coins = -1 },
		"coins above maximum": func(player *world.RuntimePlayer) {
			player.Coins = world.MaxCharacterCoins + 1
		},
		"invalid skill": func(player *world.RuntimePlayer) {
			player.Stats.Skills.Running = &character.Progress{Level: 1, ExperienceToNext: 50, CurrentExperience: 50}
		},
		"unlearned remainder": func(player *world.RuntimePlayer) { player.RunningDistanceRemainder = 1 },
		"remainder bound":     func(player *world.RuntimePlayer) { player.RunningDistanceRemainder = 100 },
		"blank inventory": func(player *world.RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{ItemID: "", Quantity: 1}}
		},
		"nonpositive inventory": func(player *world.RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{ItemID: "cloth_boots", Quantity: 0}}
		},
		"inventory above technical maximum": func(player *world.RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{
				ItemID: "cloth_boots", Quantity: character.MaxInventoryItemQuantity + 1,
			}}
		},
		"duplicate inventory": func(player *world.RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{ItemID: "cloth_boots", Quantity: 1}, {ItemID: "cloth_boots", Quantity: 1}}
		},
		"unknown inventory": func(player *world.RuntimePlayer) {
			player.Inventory = []character.InventoryItem{{ItemID: "missing", Quantity: 1}}
		},
		"incompatible equipment": func(player *world.RuntimePlayer) {
			player.Equipment.Head = "training_axe"
		},
		"unlearned off-hand weapon": func(player *world.RuntimePlayer) {
			player.Equipment.OffHand = "training_sword"
		},
		"invalid quest fraction": func(player *world.RuntimePlayer) {
			player.Quests = []character.QuestProgress{{
				QuestID: "quest", Status: character.QuestStatusActive, AcceptedAtUnix: 1,
				Requirements: []character.QuestRequirementProgress{{RequirementID: "one", RequiredCount: 1, PartialCount: 1}},
			}}
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			copy := copyPersistenceTestPlayer(valid)
			mutate(&copy)
			if _, err := buildSaveRuntimeCharacterStatePayload(items, &copy); err == nil {
				t.Fatal("expected malformed state to fail")
			}
		})
	}
	if _, err := buildSaveRuntimeCharacterStatePayload(nil, valid); err == nil {
		t.Fatal("nil item registry must fail save projection")
	}

	dual := copyPersistenceTestPlayer(valid)
	dual.Stats.Skills.DualWielding = character.NewProgressPointer(
		1,
		character.ExperienceToNextSkillLevel(1),
	)
	dual.Equipment = content.PlayerEquipment{
		MainHand: "training_axe",
		OffHand:  "training_sword",
	}
	payload, err = buildSaveRuntimeCharacterStatePayload(items, &dual)
	if err != nil {
		t.Fatalf("learned mixed dual equipment failed save validation: %v", err)
	}
	if len(payload.Equipment) != 2 {
		t.Fatalf("dual equipment payload = %+v", payload.Equipment)
	}
}

func TestBuildSaveRuntimeCharacterStatePayloadUsesSuppliedItemRegistry(t *testing.T) {
	defaultItems := persistenceTestItems(t)
	customItem, _ := defaultItems.Get("cloth_boots")
	customItem.ItemID = "custom_boots"
	customItems, err := content.NewItemRegistry([]content.ItemDefinition{customItem})
	if err != nil {
		t.Fatal(err)
	}
	player := &world.RuntimePlayer{
		PlayerID: "character-1", ZoneID: "zone_1",
		Position: world.Position{X: 1, Y: 2}, CurrentHP: 100, CurrentMana: 100,
		CharacterLevel: character.Progress{Level: 1, ExperienceToNext: 100},
		Stats:          character.NewBasePlayerStats(),
		Inventory: []character.InventoryItem{{
			InstanceID: "custom-stack", ItemID: "custom_boots", Quantity: 2,
		}},
	}

	payload, err := buildSaveRuntimeCharacterStatePayload(customItems, player)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.Inventory) != 1 || payload.Inventory[0].ItemID != "custom_boots" ||
		payload.Inventory[0].Quantity != 2 {
		t.Fatalf("custom inventory payload = %+v", payload.Inventory)
	}
	if _, err := buildSaveRuntimeCharacterStatePayload(defaultItems, player); err == nil {
		t.Fatal("default registry accepted a custom-only item")
	}
}

func persistenceTestItems(t *testing.T) *content.ItemRegistry {
	t.Helper()
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return registry.Items()
}

func copyPersistenceTestPlayer(player *world.RuntimePlayer) world.RuntimePlayer {
	copy := *player
	copy.Inventory = append([]character.InventoryItem(nil), player.Inventory...)
	copy.Quests = make([]character.QuestProgress, len(player.Quests))
	for index, quest := range player.Quests {
		copy.Quests[index] = quest
		copy.Quests[index].Requirements = append([]character.QuestRequirementProgress(nil), quest.Requirements...)
	}
	return copy
}

func newTestCharacterStore(
	t *testing.T,
	skillRows []characterSkillRow,
	inventoryRows []characterInventoryRow,
	runningDistanceRemainder float64,
) (*SupabaseCharacterStore, func()) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("unexpected authorization header: %q", r.Header.Get("Authorization"))
		}

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/v1/characters":
			_ = json.NewEncoder(w).Encode([]characterRow{{
				ID:                        "character-1",
				Name:                      "Noahk",
				ZoneID:                    "zone_1",
				PositionX:                 23,
				PositionY:                 23,
				Level:                     1,
				CurrentExperience:         0,
				CurrentHP:                 100,
				CurrentMana:               100,
				Coins:                     17,
				MagicSpecializationPoints: 2,
				RunningDistanceRemainder:  runningDistanceRemainder,
				IsFirstLogin:              true,
			}})
		case "/rest/v1/character_skills":
			_ = json.NewEncoder(w).Encode(skillRows)
		case "/rest/v1/character_equipment":
			_ = json.NewEncoder(w).Encode([]characterEquipmentRow{})
		case "/rest/v1/character_inventory":
			_ = json.NewEncoder(w).Encode(inventoryRows)
		case "/rest/v1/character_elemental_marks":
			_ = json.NewEncoder(w).Encode([]characterElementalMarkRow{})
		case "/rest/v1/character_magic_paths":
			_ = json.NewEncoder(w).Encode([]characterMagicPathRow{})
		case "/rest/v1/character_learned_magic_marks":
			_ = json.NewEncoder(w).Encode([]characterLearnedMagicMarkRow{})
		case "/rest/v1/character_quests":
			_ = json.NewEncoder(w).Encode([]characterQuestRow{})
		case "/rest/v1/character_quest_requirements":
			_ = json.NewEncoder(w).Encode([]characterQuestRequirementRow{})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))

	return NewSupabaseCharacterStore(server.URL, "anon-key"), server.Close
}

func assertSkillsJSON(t *testing.T, skills any, expected string) {
	t.Helper()

	skillsJSON, err := json.Marshal(skills)
	if err != nil {
		t.Fatalf("marshal skills: %v", err)
	}

	if strings.TrimSpace(string(skillsJSON)) != expected {
		t.Fatalf("expected skills JSON %s, got %s", expected, skillsJSON)
	}
}

func hasSkillSaveRow(
	rows []characterSkillSaveRow,
	skillID string,
	level int,
	currentExperience int,
) bool {
	for _, row := range rows {
		if row.SkillID == skillID &&
			row.Level == level &&
			row.CurrentExperience == currentExperience {
			return true
		}
	}
	return false
}

func hasEquipmentSaveRow(rows []characterEquipmentSaveRow, slot string, itemID string) bool {
	for _, row := range rows {
		if row.Slot == slot && row.ItemID == itemID {
			return true
		}
	}
	return false
}
