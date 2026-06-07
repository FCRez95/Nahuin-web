package persistence

import (
	"context"
	"encoding/json"
	"nahuin/server/internal/content"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoadRuntimePlayerDoesNotApplyDevDefaults(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, nil, nil)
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

	assertSkillsJSON(t, player.Stats.Skills, "{}")
}

func TestLoadRuntimePlayerInitializesOnlyLoadedSkillRows(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, []characterSkillRow{{
		SkillID:           "axe_fighting",
		Level:             3,
		CurrentExperience: 25,
	}}, nil)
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

func TestLoadRuntimePlayerLoadsRegisteredInventoryItems(t *testing.T) {
	store, closeServer := newTestCharacterStore(t, nil, []characterInventoryRow{{
		ID:       "inventory-item-1",
		ItemID:   "battle_axe",
		Quantity: 1,
	}})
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
	if item.Name != "Battle Axe" {
		t.Fatalf("expected Battle Axe inventory item name, got %q", item.Name)
	}
	if item.ItemType != content.ItemTypeWeapon {
		t.Fatalf("expected weapon inventory item type, got %q", item.ItemType)
	}
}

func newTestCharacterStore(
	t *testing.T,
	skillRows []characterSkillRow,
	inventoryRows []characterInventoryRow,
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
				MagicSpecializationPoints: 2,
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
