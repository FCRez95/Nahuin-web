package persistence

import (
	"bytes"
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

type SupabaseRuntimeCharacterSaver struct {
	baseURL        string
	serviceRoleKey string
	httpClient     *http.Client
}

type characterRow struct {
	ID                        string  `json:"id"`
	Name                      string  `json:"name"`
	ZoneID                    string  `json:"zone_id"`
	PositionX                 float64 `json:"position_x"`
	PositionY                 float64 `json:"position_y"`
	Level                     int     `json:"level"`
	CurrentExperience         int     `json:"current_experience"`
	CurrentHP                 int     `json:"current_hp"`
	CurrentMana               int     `json:"current_mana"`
	MagicSpecializationPoints int     `json:"magic_specialization_points"`
	IsFirstLogin              bool    `json:"is_first_login"`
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

type characterElementalMarkRow struct {
	ElementMarkID string `json:"element_mark_id"`
	AcquiredAt    string `json:"acquired_at"`
}

type characterMagicPathRow struct {
	ElementMarkID        string `json:"element_mark_id"`
	SpecializationMarkID string `json:"specialization_mark_id"`
	Depth                int    `json:"depth"`
}

type characterLearnedMagicMarkRow struct {
	MarkCategory    string `json:"mark_category"`
	MarkID          string `json:"mark_id"`
	Unlocked        bool   `json:"unlocked"`
	Level           int    `json:"level"`
	CurrentProgress int    `json:"current_progress"`
	ProgressToNext  int    `json:"progress_to_next"`
}

type saveRuntimeCharacterStatePayload struct {
	CharacterID               string                             `json:"p_character_id"`
	ZoneID                    string                             `json:"p_zone_id"`
	PositionX                 float64                            `json:"p_position_x"`
	PositionY                 float64                            `json:"p_position_y"`
	Level                     int                                `json:"p_level"`
	CurrentExperience         int                                `json:"p_current_experience"`
	CurrentHP                 int                                `json:"p_current_hp"`
	CurrentMana               int                                `json:"p_current_mana"`
	MagicSpecializationPoints int                                `json:"p_magic_specialization_points"`
	Skills                    []characterSkillSaveRow            `json:"p_skills"`
	Equipment                 []characterEquipmentSaveRow        `json:"p_equipment"`
	Inventory                 []characterInventorySaveRow        `json:"p_inventory"`
	ElementalMarks            []characterElementalMarkSaveRow    `json:"p_elemental_marks"`
	MagicPaths                []characterMagicPathSaveRow        `json:"p_magic_paths"`
	LearnedMagicMarks         []characterLearnedMagicMarkSaveRow `json:"p_learned_magic_marks"`
}

type characterSkillSaveRow struct {
	SkillID           string `json:"skill_id"`
	Level             int    `json:"level"`
	CurrentExperience int    `json:"current_experience"`
}

type characterEquipmentSaveRow struct {
	Slot   string `json:"slot"`
	ItemID string `json:"item_id"`
}

type characterInventorySaveRow struct {
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

type characterElementalMarkSaveRow struct {
	ElementMarkID string `json:"element_mark_id"`
	AcquiredAt    string `json:"acquired_at,omitempty"`
}

type characterMagicPathSaveRow struct {
	ElementMarkID        string `json:"element_mark_id"`
	SpecializationMarkID string `json:"specialization_mark_id"`
	Depth                int    `json:"depth"`
}

type characterLearnedMagicMarkSaveRow struct {
	MarkCategory    string `json:"mark_category"`
	MarkID          string `json:"mark_id"`
	Unlocked        bool   `json:"unlocked"`
	Level           int    `json:"level"`
	CurrentProgress int    `json:"current_progress"`
	ProgressToNext  int    `json:"progress_to_next"`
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

func NewSupabaseRuntimeCharacterSaverFromEnv() (*SupabaseRuntimeCharacterSaver, bool) {
	baseURL := firstNonEmptyEnv("SUPABASE_URL", "VITE_SUPABASE_URL")
	serviceRoleKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if baseURL == "" || serviceRoleKey == "" {
		return nil, false
	}
	return NewSupabaseRuntimeCharacterSaver(baseURL, serviceRoleKey), true
}

func NewSupabaseRuntimeCharacterSaver(baseURL, serviceRoleKey string) *SupabaseRuntimeCharacterSaver {
	return &SupabaseRuntimeCharacterSaver{
		baseURL:        strings.TrimRight(baseURL, "/"),
		serviceRoleKey: strings.TrimSpace(serviceRoleKey),
		httpClient:     &http.Client{Timeout: 5 * time.Second},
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

	characterMagic, err := store.loadMagic(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}
	quests, err := store.loadQuestProgress(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}

	stats := character.NewBasePlayerStats()
	applySkillRows(&stats.Skills, skills)

	characterLevel := character.Progress{
		Level:             characterRecord.Level,
		CurrentExperience: characterRecord.CurrentExperience,
		ExperienceToNext:  character.ExperienceToNextCharacterLevel(characterRecord.Level),
	}

	equipment := content.PlayerEquipment{}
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

	fmt.Printf("Loaded character %s with %d skills, %d equipment items, %d inventory items, %d magic paths, and %d quests\n",
		characterRecord.Name, len(skills), len(equipmentRows), len(inventoryRows), len(characterMagic.Paths), len(quests))
	return &world.RuntimePlayer{
		PlayerID:       characterRecord.ID,
		Name:           characterRecord.Name,
		CharacterLevel: characterLevel,
		ZoneID:         characterRecord.ZoneID,
		Position: world.Position{
			X: characterRecord.PositionX,
			Y: characterRecord.PositionY,
		},
		CurrentHP:                 characterRecord.CurrentHP,
		CurrentMana:               characterRecord.CurrentMana,
		Stats:                     stats,
		Equipment:                 equipment,
		Inventory:                 inventory,
		Magic:                     characterMagic,
		MagicSpecializationPoints: characterRecord.MagicSpecializationPoints,
		IsFirstLogin:              characterRecord.IsFirstLogin,
		Quests:                    quests,
	}, nil
}

func (store *SupabaseCharacterStore) AuthorizeCharacter(ctx context.Context, characterID, accessToken string) error {
	characterID = strings.TrimSpace(characterID)
	accessToken = strings.TrimSpace(accessToken)
	if characterID == "" || accessToken == "" {
		return errors.New("unauthorized")
	}
	record, err := store.loadCharacter(ctx, characterID, accessToken)
	if err != nil || record.ID != characterID {
		return errors.New("unauthorized")
	}
	return nil
}

func (store *SupabaseRuntimeCharacterSaver) SaveRuntimePlayer(
	ctx context.Context,
	player *world.RuntimePlayer,
) error {
	if player == nil {
		return errors.New("missing player")
	}
	if strings.TrimSpace(player.PlayerID) == "" {
		return errors.New("missing character id")
	}
	if store == nil || strings.TrimSpace(store.serviceRoleKey) == "" {
		return errors.New("missing service role key")
	}

	payload := saveRuntimeCharacterStatePayload{
		CharacterID:               player.PlayerID,
		ZoneID:                    player.ZoneID,
		PositionX:                 player.Position.X,
		PositionY:                 player.Position.Y,
		Level:                     player.CharacterLevel.Level,
		CurrentExperience:         player.CharacterLevel.CurrentExperience,
		CurrentHP:                 player.CurrentHP,
		CurrentMana:               player.CurrentMana,
		MagicSpecializationPoints: player.MagicSpecializationPoints,
		Skills:                    buildSkillSaveRows(player.Stats.Skills),
		Equipment:                 buildEquipmentSaveRows(player.Equipment),
		Inventory:                 buildInventorySaveRows(player.Inventory),
		ElementalMarks:            buildElementalMarkSaveRows(player.Magic.OwnedElements),
		MagicPaths:                buildMagicPathSaveRows(player.Magic.Paths),
		LearnedMagicMarks:         buildLearnedMagicMarkSaveRows(player.Magic.LearnedMarks),
	}

	if err := store.rpc(ctx, "save_runtime_character_state", payload); err != nil {
		return err
	}

	fmt.Printf("Saved character %s with %d skills, %d equipment items, %d inventory items, and %d magic paths\n",
		player.Name, len(payload.Skills), len(payload.Equipment), len(payload.Inventory), len(payload.MagicPaths))
	return nil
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
			"select": []string{"id,name,zone_id,position_x,position_y,level,current_experience,current_hp,current_mana,magic_specialization_points,is_first_login"},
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

func (store *SupabaseCharacterStore) loadMagic(
	ctx context.Context,
	characterID string,
	accessToken string,
) (magic.CharacterMagicState, error) {
	elementRows, err := store.loadElementalMarks(ctx, characterID, accessToken)
	if err != nil {
		return magic.CharacterMagicState{}, err
	}

	pathRows, err := store.loadMagicPaths(ctx, characterID, accessToken)
	if err != nil {
		return magic.CharacterMagicState{}, err
	}

	learnedMarkRows, err := store.loadLearnedMagicMarks(ctx, characterID, accessToken)
	if err != nil {
		return magic.CharacterMagicState{}, err
	}

	characterMagic := magic.CharacterMagicState{
		OwnedElements: make([]magic.CharacterElementalMark, 0, len(elementRows)),
		Paths:         make([]magic.CharacterMagicPath, 0, len(pathRows)),
		LearnedMarks:  make([]magic.CharacterLearnedMark, 0, len(learnedMarkRows)),
	}

	for _, row := range elementRows {
		characterMagic.OwnedElements = append(characterMagic.OwnedElements, magic.CharacterElementalMark{
			ElementMarkID:  magic.MarkID(row.ElementMarkID),
			AcquiredAtUnix: parseTimestampMillis(row.AcquiredAt),
		})
	}

	for _, row := range pathRows {
		characterMagic.Paths = append(characterMagic.Paths, magic.CharacterMagicPath{
			ElementMarkID:        magic.MarkID(row.ElementMarkID),
			SpecializationMarkID: magic.MarkID(row.SpecializationMarkID),
			Depth:                row.Depth,
		})
	}

	for _, row := range learnedMarkRows {
		characterMagic.LearnedMarks = append(characterMagic.LearnedMarks, magic.CharacterLearnedMark{
			MarkCategory:    magic.MarkCategory(row.MarkCategory),
			MarkID:          magic.MarkID(row.MarkID),
			Unlocked:        row.Unlocked,
			Level:           row.Level,
			CurrentProgress: row.CurrentProgress,
			ProgressToNext:  row.ProgressToNext,
		})
	}

	return characterMagic, nil
}

func (store *SupabaseCharacterStore) loadElementalMarks(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterElementalMarkRow, error) {
	var rows []characterElementalMarkRow
	err := store.get(
		ctx,
		"character_elemental_marks",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"element_mark_id,acquired_at"},
		},
		accessToken,
		&rows,
	)
	return rows, err
}

func (store *SupabaseCharacterStore) loadMagicPaths(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterMagicPathRow, error) {
	var rows []characterMagicPathRow
	err := store.get(
		ctx,
		"character_magic_paths",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"element_mark_id,specialization_mark_id,depth"},
		},
		accessToken,
		&rows,
	)
	return rows, err
}

func (store *SupabaseCharacterStore) loadLearnedMagicMarks(
	ctx context.Context,
	characterID string,
	accessToken string,
) ([]characterLearnedMagicMarkRow, error) {
	var rows []characterLearnedMagicMarkRow
	err := store.get(
		ctx,
		"character_learned_magic_marks",
		url.Values{
			"character_id": []string{"eq." + characterID},
			"select":       []string{"mark_category,mark_id,unlocked,level,current_progress,progress_to_next"},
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

func (store *SupabaseRuntimeCharacterSaver) rpc(
	ctx context.Context,
	functionName string,
	payload any,
) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal supabase %s payload: %w", functionName, err)
	}

	requestURL := fmt.Sprintf("%s/rest/v1/rpc/%s", store.baseURL, functionName)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(body))
	if err != nil {
		return err
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Prefer", "return=minimal")
	request.Header.Set("apikey", store.serviceRoleKey)
	request.Header.Set("Authorization", "Bearer "+store.serviceRoleKey)

	response, err := store.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("supabase %s rpc failed: %s", functionName, response.Status)
	}

	return nil
}

func applySkillRows(skills *character.Skills, rows []characterSkillRow) {
	for _, row := range rows {
		progress := character.NewProgressPointer(row.Level, character.ExperienceToNextSkillLevel(row.Level))
		progress.CurrentExperience = row.CurrentExperience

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

func buildSkillSaveRows(skills character.Skills) []characterSkillSaveRow {
	rows := []characterSkillSaveRow{}
	rows = appendSkillSaveRow(rows, "running", skills.Running)
	rows = appendSkillSaveRow(rows, "dodging", skills.Dodging)
	rows = appendSkillSaveRow(rows, "blocking", skills.Blocking)
	rows = appendSkillSaveRow(rows, "unarmed_combat", skills.UnarmedCombat)
	rows = appendSkillSaveRow(rows, "axe_fighting", skills.AxeFighting)
	rows = appendSkillSaveRow(rows, "sword_fighting", skills.SwordFighting)
	rows = appendSkillSaveRow(rows, "club_fighting", skills.ClubFighting)
	rows = appendSkillSaveRow(rows, "distance_fighting", skills.DistanceFighting)
	rows = appendSkillSaveRow(rows, "shield", skills.Shield)
	rows = appendSkillSaveRow(rows, "magic", skills.Magic)
	return rows
}

func appendSkillSaveRow(
	rows []characterSkillSaveRow,
	skillID string,
	progress *character.Progress,
) []characterSkillSaveRow {
	if progress == nil {
		return rows
	}

	return append(rows, characterSkillSaveRow{
		SkillID:           skillID,
		Level:             progress.Level,
		CurrentExperience: progress.CurrentExperience,
	})
}

func buildEquipmentSaveRows(equipment content.PlayerEquipment) []characterEquipmentSaveRow {
	itemIDsBySlot := map[content.EquipmentSlot]string{
		content.EquipmentSlotHead:     equipment.Head,
		content.EquipmentSlotChest:    equipment.Chest,
		content.EquipmentSlotLegs:     equipment.Legs,
		content.EquipmentSlotFeet:     equipment.Feet,
		content.EquipmentSlotMainHand: equipment.MainHand,
		content.EquipmentSlotOffHand:  equipment.OffHand,
	}

	rows := make([]characterEquipmentSaveRow, 0, len(itemIDsBySlot))
	for _, slot := range []content.EquipmentSlot{
		content.EquipmentSlotHead,
		content.EquipmentSlotChest,
		content.EquipmentSlotLegs,
		content.EquipmentSlotFeet,
		content.EquipmentSlotMainHand,
		content.EquipmentSlotOffHand,
	} {
		itemID := strings.TrimSpace(itemIDsBySlot[slot])
		if itemID == "" {
			continue
		}

		rows = append(rows, characterEquipmentSaveRow{
			Slot:   string(slot),
			ItemID: itemID,
		})
	}
	return rows
}

func buildInventorySaveRows(inventory []character.InventoryItem) []characterInventorySaveRow {
	rows := make([]characterInventorySaveRow, 0, len(inventory))
	for _, item := range inventory {
		itemID := strings.TrimSpace(item.ItemID)
		if itemID == "" || item.Quantity <= 0 {
			continue
		}

		rows = append(rows, characterInventorySaveRow{
			ItemID:   itemID,
			Quantity: item.Quantity,
		})
	}
	return rows
}

func buildElementalMarkSaveRows(
	marks []magic.CharacterElementalMark,
) []characterElementalMarkSaveRow {
	rows := make([]characterElementalMarkSaveRow, 0, len(marks))
	for _, mark := range marks {
		markID := strings.TrimSpace(string(mark.ElementMarkID))
		if markID == "" {
			continue
		}

		row := characterElementalMarkSaveRow{
			ElementMarkID: markID,
		}
		if mark.AcquiredAtUnix > 0 {
			row.AcquiredAt = time.UnixMilli(mark.AcquiredAtUnix).UTC().Format(time.RFC3339Nano)
		}
		rows = append(rows, row)
	}
	return rows
}

func buildMagicPathSaveRows(paths []magic.CharacterMagicPath) []characterMagicPathSaveRow {
	rows := make([]characterMagicPathSaveRow, 0, len(paths))
	for _, path := range paths {
		elementMarkID := strings.TrimSpace(string(path.ElementMarkID))
		specializationMarkID := strings.TrimSpace(string(path.SpecializationMarkID))
		if elementMarkID == "" || specializationMarkID == "" || path.Depth <= 0 {
			continue
		}

		rows = append(rows, characterMagicPathSaveRow{
			ElementMarkID:        elementMarkID,
			SpecializationMarkID: specializationMarkID,
			Depth:                path.Depth,
		})
	}
	return rows
}

func buildLearnedMagicMarkSaveRows(
	marks []magic.CharacterLearnedMark,
) []characterLearnedMagicMarkSaveRow {
	rows := make([]characterLearnedMagicMarkSaveRow, 0, len(marks))
	for _, mark := range marks {
		markCategory := strings.TrimSpace(string(mark.MarkCategory))
		markID := strings.TrimSpace(string(mark.MarkID))
		if markCategory == "" || markID == "" {
			continue
		}

		rows = append(rows, characterLearnedMagicMarkSaveRow{
			MarkCategory:    markCategory,
			MarkID:          markID,
			Unlocked:        mark.Unlocked,
			Level:           mark.Level,
			CurrentProgress: mark.CurrentProgress,
			ProgressToNext:  mark.ProgressToNext,
		})
	}
	return rows
}

func parseTimestampMillis(value string) int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}

	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return 0
	}
	return parsed.UnixMilli()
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
