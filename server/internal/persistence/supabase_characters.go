package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

type SupabaseCharacterStore struct {
	baseURL    string
	anonKey    string
	httpClient *http.Client
}

type characterRow struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	ZoneID            string  `json:"zone_id"`
	PositionX         float64 `json:"position_x"`
	PositionY         float64 `json:"position_y"`
	Level             int     `json:"level"`
	CurrentExperience int     `json:"current_experience"`
	CurrentHP         int     `json:"current_hp"`
	CurrentMana       int     `json:"current_mana"`
}

type characterSkillRow struct {
	SkillID           string `json:"skill_id"`
	Level             int    `json:"level"`
	CurrentExperience int    `json:"current_experience"`
}

type characterEquipmentRow struct {
	Slot   string `json:"slot"`
	ItemID string `json:"item_id"`
}

type characterInventoryRow struct {
	ID       string `json:"id"`
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

type characterMarkRow struct {
	MarkID string `json:"mark_id"`
}

func NewSupabaseCharacterStoreFromEnv() (*SupabaseCharacterStore, bool) {
	baseURL := firstNonEmptyEnv("SUPABASE_URL", "VITE_SUPABASE_URL")
	anonKey := firstNonEmptyEnv("SUPABASE_ANON_KEY", "VITE_SUPABASE_ANON_KEY")
	if baseURL == "" || anonKey == "" {
		return nil, false
	}

	return NewSupabaseCharacterStore(baseURL, anonKey), true
}

func NewSupabaseCharacterStore(baseURL string, anonKey string) *SupabaseCharacterStore {
	return &SupabaseCharacterStore{
		baseURL: strings.TrimRight(baseURL, "/"),
		anonKey: anonKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (store *SupabaseCharacterStore) LoadRuntimePlayer(
	ctx context.Context,
	characterID string,
	accessToken string,
) (*world.RuntimePlayer, error) {
	characterID = strings.TrimSpace(characterID)
	accessToken = strings.TrimSpace(accessToken)
	if characterID == "" {
		return nil, errors.New("missing character id")
	}
	if accessToken == "" {
		return nil, errors.New("missing access token")
	}

	characterRecord, err := store.loadCharacter(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}

	skills, err := store.loadSkills(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}

	equipmentRows, err := store.loadEquipment(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}

	inventoryRows, err := store.loadInventory(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}

	markRows, err := store.loadMarks(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}

	stats := character.NewDefaultPlayerStats()
	applySkillRows(&stats.Skills, skills)

	characterLevel := character.Progress{
		Level:             characterRecord.Level,
		CurrentExperience: characterRecord.CurrentExperience,
		ExperienceToNext:  character.ExperienceToNextCharacterLevel(characterRecord.Level),
	}

	equipment := content.NewStarterEquipment()
	for _, equipmentRow := range equipmentRows {
		equipment.SetItemIDForSlot(content.EquipmentSlot(equipmentRow.Slot), equipmentRow.ItemID)
	}

	inventory := make([]character.InventoryItem, 0, len(inventoryRows))
	for _, inventoryRow := range inventoryRows {
		item := character.InventoryItem{
			InstanceID: inventoryRow.ID,
			ItemID:     inventoryRow.ItemID,
			Quantity:   inventoryRow.Quantity,
		}
		if definition, ok := content.GetItemDefinition(inventoryRow.ItemID); ok {
			item.Name = definition.Name
			item.ItemType = definition.ItemType
		}
		inventory = append(inventory, item)
	}

	ownedMarks := make([]magic.MarkID, 0, len(markRows))
	for _, markRow := range markRows {
		ownedMarks = append(ownedMarks, magic.MarkID(markRow.MarkID))
	}
	fmt.Printf("Loaded character %s with %d skills, %d equipment items, %d inventory items, and %d marks\n",
		characterRecord.Name, len(skills), len(equipmentRows), len(inventoryRows), len(markRows))
	return &world.RuntimePlayer{
		PlayerID:       characterRecord.ID,
		Name:           characterRecord.Name,
		CharacterLevel: characterLevel,
		ZoneID:         characterRecord.ZoneID,
		Position: world.Position{
			X: characterRecord.PositionX,
			Y: characterRecord.PositionY,
		},
		CurrentHP:   characterRecord.CurrentHP,
		CurrentMana: characterRecord.CurrentMana,
		Stats:       stats,
		Equipment:   equipment,
		Inventory:   inventory,
		OwnedMarks:  ownedMarks,
	}, nil
}

func (store *SupabaseCharacterStore) loadCharacter(
	ctx context.Context,
	characterID string,
	accessToken string,
) (characterRow, error) {
	var rows []characterRow
	if err := store.get(
		ctx,
		"characters",
		url.Values{
			"id":     []string{"eq." + characterID},
			"select": []string{"id,name,zone_id,position_x,position_y,level,current_experience,current_hp,current_mana"},
			"limit":  []string{"1"},
		},
		accessToken,
		&rows,
	); err != nil {
		return characterRow{}, err
	}

	if len(rows) == 0 {
		return characterRow{}, errors.New("character not found")
	}

	return rows[0], nil
}

func (store *SupabaseCharacterStore) loadSkills(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterSkillRow, error) {
	var rows []characterSkillRow
	err := store.get(
		ctx,
		"character_skills",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"skill_id,level,current_experience"},
		},
		accessToken,
		&rows,
	)
	return rows, err
}

func (store *SupabaseCharacterStore) loadEquipment(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterEquipmentRow, error) {
	var rows []characterEquipmentRow
	err := store.get(
		ctx,
		"character_equipment",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"slot,item_id"},
		},
		accessToken,
		&rows,
	)
	return rows, err
}

func (store *SupabaseCharacterStore) loadInventory(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterInventoryRow, error) {
	var rows []characterInventoryRow
	err := store.get(
		ctx,
		"character_inventory",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"id,item_id,quantity"},
		},
		accessToken,
		&rows,
	)
	return rows, err
}

func (store *SupabaseCharacterStore) loadMarks(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterMarkRow, error) {
	var rows []characterMarkRow
	err := store.get(
		ctx,
		"character_marks",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"mark_id"},
		},
		accessToken,
		&rows,
	)
	return rows, err
}

func (store *SupabaseCharacterStore) get(
	ctx context.Context,
	table string,
	query url.Values,
	accessToken string,
	destination any,
) error {
	requestURL := fmt.Sprintf("%s/rest/v1/%s?%s", store.baseURL, table, query.Encode())
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return err
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("apikey", store.anonKey)
	request.Header.Set("Authorization", "Bearer "+accessToken)

	response, err := store.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("supabase %s query failed: %s", table, response.Status)
	}

	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		return fmt.Errorf("decode supabase %s response: %w", table, err)
	}

	return nil
}

func applySkillRows(skills *character.Skills, rows []characterSkillRow) {
	for _, row := range rows {
		progress := character.Progress{
			Level:             row.Level,
			CurrentExperience: row.CurrentExperience,
			ExperienceToNext:  character.ExperienceToNextSkillLevel(row.Level),
		}

		switch row.SkillID {
		case "running":
			skills.Running = progress
		case "dodging":
			skills.Dodging = progress
		case "blocking":
			skills.Blocking = progress
		case "unarmed_combat":
			skills.UnarmedCombat = progress
		case "axe_fighting":
			skills.AxeFighting = progress
		case "sword_fighting":
			skills.SwordFighting = progress
		case "club_fighting":
			skills.ClubFighting = progress
		case "distance_fighting":
			skills.DistanceFighting = progress
		case "shield":
			skills.Shield = progress
		case "magic":
			skills.Magic = progress
		}
	}
}

func firstNonEmptyEnv(names ...string) string {
	for _, name := range names {
		value := strings.TrimSpace(os.Getenv(name))
		if value != "" {
			return value
		}
	}

	return ""
}
