package persistence

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/world"
)

type SupabaseCharacterStore struct {
	baseURL       string
	anonKey       string
	httpClient    *http.Client
	loadRetryWait func(context.Context, int) error
}

type SupabaseRuntimeCharacterSaver struct {
	baseURL        string
	serviceRoleKey string
	items          *content.ItemRegistry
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
	Coins                     int     `json:"coins"`
	MagicSpecializationPoints int     `json:"magic_specialization_points"`
	RunningDistanceRemainder  float64 `json:"running_distance_remainder"`
	IsFirstLogin              bool    `json:"is_first_login"`
	PersistenceRevision       int64   `json:"persistence_revision"`
}

type LoadedRuntimePlayer struct {
	Player              *world.RuntimePlayer
	PersistenceRevision int64
}

type SaveRuntimeSnapshotRequest struct {
	Snapshot                  world.PlayerPersistenceSnapshot
	ExpectedPersistedRevision int64
	LineageID                 string
}

type SaveRuntimePlayerResult struct {
	PersistedRevision int64  `json:"persisted_revision"`
	Applied           bool   `json:"applied"`
	Covered           bool   `json:"covered"`
	ConflictReason    string `json:"conflict_reason"`
}

type RuntimeSnapshotStore interface {
	ValidateRuntimeSnapshot(world.PlayerPersistenceSnapshot) error
	SaveRuntimeSnapshot(context.Context, SaveRuntimeSnapshotRequest) (SaveRuntimePlayerResult, error)
}

type SupabaseHTTPError struct {
	Operation  string
	StatusCode int
	Status     string
}

type CharacterChangedDuringLoadError struct{}

const (
	runtimePlayerLoadMaxAttempts = 3
	runtimePlayerLoadRetryBase   = 10 * time.Millisecond
)

func (CharacterChangedDuringLoadError) Error() string {
	return "character changed during load"
}

func (CharacterChangedDuringLoadError) Timeout() bool   { return false }
func (CharacterChangedDuringLoadError) Temporary() bool { return true }

func (err *SupabaseHTTPError) Error() string {
	return fmt.Sprintf("supabase %s failed: %s", err.Operation, err.Status)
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
	PersistenceRevision       int64                              `json:"p_persistence_revision"`
	ExpectedPersistedRevision int64                              `json:"p_expected_persisted_revision"`
	PersistenceLineageID      string                             `json:"p_persistence_lineage_id"`
	PersistenceSnapshotDigest string                             `json:"p_persistence_snapshot_digest"`
	ZoneID                    string                             `json:"p_zone_id"`
	PositionX                 float64                            `json:"p_position_x"`
	PositionY                 float64                            `json:"p_position_y"`
	Level                     int                                `json:"p_level"`
	CurrentExperience         int                                `json:"p_current_experience"`
	CurrentHP                 int                                `json:"p_current_hp"`
	CurrentMana               int                                `json:"p_current_mana"`
	Coins                     int                                `json:"p_coins"`
	MagicSpecializationPoints int                                `json:"p_magic_specialization_points"`
	RunningDistanceRemainder  float64                            `json:"p_running_distance_remainder"`
	Skills                    []characterSkillSaveRow            `json:"p_skills"`
	Equipment                 []characterEquipmentSaveRow        `json:"p_equipment"`
	Inventory                 []characterInventorySaveRow        `json:"p_inventory"`
	ElementalMarks            []characterElementalMarkSaveRow    `json:"p_elemental_marks"`
	MagicPaths                []characterMagicPathSaveRow        `json:"p_magic_paths"`
	LearnedMagicMarks         []characterLearnedMagicMarkSaveRow `json:"p_learned_magic_marks"`
	Quests                    []characterQuestSaveRow            `json:"p_quests"`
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

type characterQuestSaveRow struct {
	QuestID          string                             `json:"quest_id"`
	Status           character.QuestStatus              `json:"status"`
	AcceptedAt       string                             `json:"accepted_at"`
	CompletedAt      *string                            `json:"completed_at"`
	RequirementCount int                                `json:"requirement_count"`
	Requirements     []characterQuestRequirementSaveRow `json:"requirements"`
}

type characterQuestRequirementSaveRow struct {
	RequirementID string  `json:"requirement_id"`
	CurrentCount  int     `json:"current_count"`
	RequiredCount int     `json:"required_count"`
	SequenceIndex int     `json:"sequence_index"`
	PartialCount  float64 `json:"partial_count"`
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
		loadRetryWait: waitForRuntimePlayerLoadRetry,
	}
}

func NewSupabaseRuntimeCharacterSaverFromEnv(items *content.ItemRegistry) (*SupabaseRuntimeCharacterSaver, bool) {
	baseURL := firstNonEmptyEnv("SUPABASE_URL", "VITE_SUPABASE_URL")
	serviceRoleKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if baseURL == "" || serviceRoleKey == "" {
		return nil, false
	}
	return NewSupabaseRuntimeCharacterSaver(baseURL, serviceRoleKey, items), true
}

func NewSupabaseRuntimeCharacterSaver(
	baseURL string,
	serviceRoleKey string,
	items *content.ItemRegistry,
) *SupabaseRuntimeCharacterSaver {
	return &SupabaseRuntimeCharacterSaver{
		baseURL:        strings.TrimRight(baseURL, "/"),
		serviceRoleKey: strings.TrimSpace(serviceRoleKey),
		items:          items,
		httpClient:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (store *SupabaseCharacterStore) LoadRuntimePlayer(
	ctx context.Context,
	characterID string,
	accessToken string,
) (*world.RuntimePlayer, error) {
	result, err := store.LoadRuntimePlayerWithRevision(ctx, characterID, accessToken)
	if err != nil {
		return nil, err
	}
	return result.Player, nil
}

func (store *SupabaseCharacterStore) LoadRuntimePlayerWithRevision(
	ctx context.Context,
	characterID string,
	accessToken string,
) (LoadedRuntimePlayer, error) {
	characterID = strings.TrimSpace(characterID)
	accessToken = strings.TrimSpace(accessToken)
	if characterID == "" {
		return LoadedRuntimePlayer{}, errors.New("missing character id")
	}
	if accessToken == "" {
		return LoadedRuntimePlayer{}, errors.New("missing access token")
	}

	for attempt := 1; attempt <= runtimePlayerLoadMaxAttempts; attempt++ {
		result, consistent, err := store.loadRuntimePlayerOnce(ctx, characterID, accessToken)
		if err != nil {
			return LoadedRuntimePlayer{}, err
		}
		if consistent {
			return result, nil
		}
		if attempt < runtimePlayerLoadMaxAttempts {
			wait := store.loadRetryWait
			if wait == nil {
				wait = waitForRuntimePlayerLoadRetry
			}
			if err := wait(ctx, attempt); err != nil {
				return LoadedRuntimePlayer{}, err
			}
		}
	}
	return LoadedRuntimePlayer{}, CharacterChangedDuringLoadError{}
}

func waitForRuntimePlayerLoadRetry(ctx context.Context, attempt int) error {
	var randomByte [1]byte
	if _, err := rand.Read(randomByte[:]); err != nil {
		return err
	}
	delay := runtimePlayerLoadRetryBase +
		time.Duration(randomByte[0])*runtimePlayerLoadRetryBase/255 +
		time.Duration(max(0, attempt-1))*runtimePlayerLoadRetryBase
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (store *SupabaseCharacterStore) loadRuntimePlayerOnce(
	ctx context.Context,
	characterID string,
	accessToken string,
) (LoadedRuntimePlayer, bool, error) {
	characterRecord, err := store.loadCharacter(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}

	skills, err := store.loadSkills(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}

	equipmentRows, err := store.loadEquipment(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}

	inventoryRows, err := store.loadInventory(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}

	characterMagic, err := store.loadMagic(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}
	quests, err := store.loadQuestProgress(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}
	endingRevision, err := store.loadCharacterRevision(ctx, characterID, accessToken)
	if err != nil {
		return LoadedRuntimePlayer{}, false, err
	}
	if endingRevision != characterRecord.PersistenceRevision {
		return LoadedRuntimePlayer{}, false, nil
	}

	stats := character.NewBasePlayerStats()
	if err := applySkillRows(&stats.Skills, skills); err != nil {
		return LoadedRuntimePlayer{}, false, err
	}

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
		inventory = append(inventory, character.InventoryItem{
			InstanceID: inventoryRow.ID,
			ItemID:     inventoryRow.ItemID,
			Quantity:   inventoryRow.Quantity,
		})
	}

	fmt.Printf("Loaded character %s with %d skills, %d equipment items, %d inventory items, %d magic paths, and %d quests\n",
		characterRecord.Name, len(skills), len(equipmentRows), len(inventoryRows), len(characterMagic.Paths), len(quests))
	return LoadedRuntimePlayer{
		Player: &world.RuntimePlayer{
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
			Coins:                     characterRecord.Coins,
			Stats:                     stats,
			Equipment:                 equipment,
			Inventory:                 inventory,
			Magic:                     characterMagic,
			MagicSpecializationPoints: characterRecord.MagicSpecializationPoints,
			RunningDistanceRemainder:  characterRecord.RunningDistanceRemainder,
			IsFirstLogin:              characterRecord.IsFirstLogin,
			Quests:                    quests,
		},
		PersistenceRevision: characterRecord.PersistenceRevision,
	}, true, nil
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

func (store *SupabaseRuntimeCharacterSaver) ValidateRuntimeSnapshot(
	snapshot world.PlayerPersistenceSnapshot,
) error {
	if snapshot.Revision < 0 || snapshot.PersistedRevision < 0 ||
		snapshot.PersistedRevision > snapshot.Revision {
		return errors.New("invalid persistence revision")
	}
	_, err := buildSaveRuntimeCharacterStatePayload(store.items, &snapshot.Player)
	return err
}

func (store *SupabaseRuntimeCharacterSaver) SaveRuntimeSnapshot(
	ctx context.Context,
	request SaveRuntimeSnapshotRequest,
) (SaveRuntimePlayerResult, error) {
	if store == nil || strings.TrimSpace(store.serviceRoleKey) == "" {
		return SaveRuntimePlayerResult{}, errors.New("missing service role key")
	}
	if err := store.ValidateRuntimeSnapshot(request.Snapshot); err != nil {
		return SaveRuntimePlayerResult{}, err
	}
	if request.ExpectedPersistedRevision < 0 ||
		request.ExpectedPersistedRevision > request.Snapshot.Revision {
		return SaveRuntimePlayerResult{}, errors.New("invalid expected persistence revision")
	}
	if !validPersistenceLineageID(request.LineageID) {
		return SaveRuntimePlayerResult{}, errors.New("invalid persistence lineage id")
	}

	payload, err := buildSaveRuntimeCharacterStatePayload(store.items, &request.Snapshot.Player)
	if err != nil {
		return SaveRuntimePlayerResult{}, err
	}
	digest, err := persistenceSnapshotDigest(payload)
	if err != nil {
		return SaveRuntimePlayerResult{}, err
	}
	payload.PersistenceRevision = request.Snapshot.Revision
	payload.ExpectedPersistedRevision = request.ExpectedPersistedRevision
	payload.PersistenceLineageID = request.LineageID
	payload.PersistenceSnapshotDigest = digest

	var resultRows []json.RawMessage
	if err := store.rpc(ctx, "save_runtime_character_state", payload, &resultRows); err != nil {
		return SaveRuntimePlayerResult{}, err
	}
	if len(resultRows) != 1 {
		return SaveRuntimePlayerResult{}, fmt.Errorf(
			"decode supabase save_runtime_character_state response: expected one row, got %d",
			len(resultRows),
		)
	}
	result, err := decodeSaveRuntimePlayerResult(resultRows[0])
	if err != nil {
		return SaveRuntimePlayerResult{}, err
	}
	if result.PersistedRevision < 0 ||
		(result.Applied && !result.Covered) ||
		(result.Applied && result.PersistedRevision != request.Snapshot.Revision) ||
		(result.Covered && result.PersistedRevision < request.Snapshot.Revision) ||
		(result.Covered && result.ConflictReason != "") ||
		(!result.Covered && !knownPersistenceConflictReason(result.ConflictReason)) {
		return SaveRuntimePlayerResult{}, errors.New("invalid persistence RPC result")
	}

	fmt.Printf(
		"Saved character %s revision %d with %d skills, %d equipment items, %d inventory items, and %d magic paths\n",
		request.Snapshot.Player.Name,
		request.Snapshot.Revision,
		len(payload.Skills),
		len(payload.Equipment),
		len(payload.Inventory),
		len(payload.MagicPaths),
	)
	return result, nil
}

func decodeSaveRuntimePlayerResult(row json.RawMessage) (SaveRuntimePlayerResult, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(row, &fields); err != nil {
		return SaveRuntimePlayerResult{}, fmt.Errorf("decode persistence RPC result row: %w", err)
	}
	required := []string{"persisted_revision", "applied", "covered", "conflict_reason"}
	if len(fields) != len(required) {
		return SaveRuntimePlayerResult{}, errors.New("invalid persistence RPC result shape")
	}
	for _, field := range required {
		if _, ok := fields[field]; !ok {
			return SaveRuntimePlayerResult{}, fmt.Errorf(
				"invalid persistence RPC result shape: missing %s",
				field,
			)
		}
	}
	for _, field := range required[:3] {
		if bytes.Equal(bytes.TrimSpace(fields[field]), []byte("null")) {
			return SaveRuntimePlayerResult{}, fmt.Errorf(
				"invalid persistence RPC result shape: null %s",
				field,
			)
		}
	}

	var result SaveRuntimePlayerResult
	if err := json.Unmarshal(fields["persisted_revision"], &result.PersistedRevision); err != nil {
		return SaveRuntimePlayerResult{}, errors.New("invalid persistence RPC persisted revision")
	}
	if err := json.Unmarshal(fields["applied"], &result.Applied); err != nil {
		return SaveRuntimePlayerResult{}, errors.New("invalid persistence RPC applied value")
	}
	if err := json.Unmarshal(fields["covered"], &result.Covered); err != nil {
		return SaveRuntimePlayerResult{}, errors.New("invalid persistence RPC covered value")
	}
	if !bytes.Equal(bytes.TrimSpace(fields["conflict_reason"]), []byte("null")) {
		if err := json.Unmarshal(fields["conflict_reason"], &result.ConflictReason); err != nil {
			return SaveRuntimePlayerResult{}, errors.New("invalid persistence RPC conflict reason")
		}
	}
	return result, nil
}

func knownPersistenceConflictReason(reason string) bool {
	switch reason {
	case "equal_revision_digest_mismatch",
		"different_lineage_stale_revision",
		"different_lineage_base_mismatch":
		return true
	default:
		return false
	}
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
			"select": []string{"id,name,zone_id,position_x,position_y,level,current_experience,current_hp,current_mana,coins,magic_specialization_points,running_distance_remainder,is_first_login,persistence_revision"},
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

func (store *SupabaseCharacterStore) loadCharacterRevision(
	ctx context.Context,
	characterID string,
	accessToken string,
) (int64, error) {
	var rows []struct {
		PersistenceRevision int64 `json:"persistence_revision"`
	}
	if err := store.get(
		ctx,
		"characters",
		url.Values{
			"id":     []string{"eq." + characterID},
			"select": []string{"persistence_revision"},
			"limit":  []string{"1"},
		},
		accessToken,
		&rows,
	); err != nil {
		return 0, err
	}
	if len(rows) != 1 || rows[0].PersistenceRevision < 0 {
		return 0, errors.New("character persistence revision is unavailable")
	}
	return rows[0].PersistenceRevision, nil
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
	request.Header.Set("Cache-Control", "no-cache")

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
	destination any,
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
	request.Header.Set("apikey", store.serviceRoleKey)
	request.Header.Set("Authorization", "Bearer "+store.serviceRoleKey)

	response, err := store.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return &SupabaseHTTPError{
			Operation:  functionName + " rpc",
			StatusCode: response.StatusCode,
			Status:     response.Status,
		}
	}
	limited := io.LimitReader(response.Body, 8*1024+1)
	body, err = io.ReadAll(limited)
	if err != nil {
		return fmt.Errorf("read supabase %s response: %w", functionName, err)
	}
	if len(body) > 8*1024 {
		return fmt.Errorf("supabase %s response exceeds 8192 bytes", functionName)
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return fmt.Errorf("decode supabase %s response: %w", functionName, err)
	}
	return nil
}

func persistenceSnapshotDigest(payload saveRuntimeCharacterStatePayload) (string, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal canonical persistence payload: %w", err)
	}
	var canonicalFields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &canonicalFields); err != nil {
		return "", fmt.Errorf("decode canonical persistence payload: %w", err)
	}
	delete(canonicalFields, "p_persistence_revision")
	delete(canonicalFields, "p_expected_persisted_revision")
	delete(canonicalFields, "p_persistence_lineage_id")
	delete(canonicalFields, "p_persistence_snapshot_digest")
	canonical, err := json.Marshal(canonicalFields)
	if err != nil {
		return "", fmt.Errorf("marshal canonical persistence fields: %w", err)
	}
	digest := sha256.Sum256(canonical)
	return fmt.Sprintf("%x", digest[:]), nil
}

func newPersistenceLineageID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf(
		"%08x-%04x-%04x-%04x-%012x",
		value[0:4],
		value[4:6],
		value[6:8],
		value[8:10],
		value[10:16],
	), nil
}

func validPersistenceLineageID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for index, char := range value {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if char != '-' {
				return false
			}
			continue
		}
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')) {
			return false
		}
	}
	return true
}

func applySkillRows(skills *character.Skills, rows []characterSkillRow) error {
	if skills == nil {
		return errors.New("skills are unavailable")
	}
	seen := make(map[content.SkillID]struct{}, len(rows))
	for _, row := range rows {
		skillID := content.SkillID(strings.TrimSpace(row.SkillID))
		if row.SkillID != string(skillID) || !skillID.Valid() {
			return fmt.Errorf("invalid stored skill ID %q", row.SkillID)
		}
		if _, duplicate := seen[skillID]; duplicate {
			return fmt.Errorf("duplicate stored skill ID %q", skillID)
		}
		seen[skillID] = struct{}{}
		if row.Level < 1 || row.CurrentExperience < 0 || row.CurrentExperience >= character.ExperienceToNextSkillLevel(row.Level) {
			return fmt.Errorf("invalid stored skill progress %q", skillID)
		}
		progress := character.NewProgressPointer(row.Level, character.ExperienceToNextSkillLevel(row.Level))
		progress.CurrentExperience = row.CurrentExperience

		learned, err := character.LearnSkill(skills, skillID)
		if err != nil || !learned {
			return fmt.Errorf("load skill %q: %w", skillID, err)
		}
		*character.SkillProgress(skills, skillID) = *progress
	}
	return nil
}

func buildSkillSaveRows(skills character.Skills) []characterSkillSaveRow {
	rows := []characterSkillSaveRow{}
	for _, skillID := range content.AllSkillIDs() {
		rows = appendSkillSaveRow(rows, string(skillID), character.SkillProgress(&skills, skillID))
	}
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
		rows = append(rows, characterInventorySaveRow{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ItemID < rows[j].ItemID })
	return rows
}

func buildElementalMarkSaveRows(
	marks []magic.CharacterElementalMark,
) []characterElementalMarkSaveRow {
	rows := make([]characterElementalMarkSaveRow, 0, len(marks))
	for _, mark := range marks {
		row := characterElementalMarkSaveRow{
			ElementMarkID: string(mark.ElementMarkID),
		}
		if mark.AcquiredAtUnix > 0 {
			row.AcquiredAt = time.UnixMilli(mark.AcquiredAtUnix).UTC().Format(time.RFC3339Nano)
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ElementMarkID < rows[j].ElementMarkID })
	return rows
}

func buildMagicPathSaveRows(paths []magic.CharacterMagicPath) []characterMagicPathSaveRow {
	rows := make([]characterMagicPathSaveRow, 0, len(paths))
	for _, path := range paths {
		rows = append(rows, characterMagicPathSaveRow{
			ElementMarkID:        string(path.ElementMarkID),
			SpecializationMarkID: string(path.SpecializationMarkID),
			Depth:                path.Depth,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ElementMarkID != rows[j].ElementMarkID {
			return rows[i].ElementMarkID < rows[j].ElementMarkID
		}
		return rows[i].SpecializationMarkID < rows[j].SpecializationMarkID
	})
	return rows
}

func buildLearnedMagicMarkSaveRows(
	marks []magic.CharacterLearnedMark,
) []characterLearnedMagicMarkSaveRow {
	rows := make([]characterLearnedMagicMarkSaveRow, 0, len(marks))
	for _, mark := range marks {
		rows = append(rows, characterLearnedMagicMarkSaveRow{
			MarkCategory:    string(mark.MarkCategory),
			MarkID:          string(mark.MarkID),
			Unlocked:        mark.Unlocked,
			Level:           mark.Level,
			CurrentProgress: mark.CurrentProgress,
			ProgressToNext:  mark.ProgressToNext,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].MarkCategory != rows[j].MarkCategory {
			return rows[i].MarkCategory < rows[j].MarkCategory
		}
		return rows[i].MarkID < rows[j].MarkID
	})
	return rows
}

func buildSaveRuntimeCharacterStatePayload(
	items *content.ItemRegistry,
	player *world.RuntimePlayer,
) (saveRuntimeCharacterStatePayload, error) {
	if player == nil {
		return saveRuntimeCharacterStatePayload{}, errors.New("missing player")
	}
	if strings.TrimSpace(player.PlayerID) == "" || player.PlayerID != strings.TrimSpace(player.PlayerID) {
		return saveRuntimeCharacterStatePayload{}, errors.New("invalid character id")
	}
	if strings.TrimSpace(player.ZoneID) == "" || player.ZoneID != strings.TrimSpace(player.ZoneID) {
		return saveRuntimeCharacterStatePayload{}, errors.New("invalid zone id")
	}
	if !finiteNumber(player.Position.X) || !finiteNumber(player.Position.Y) {
		return saveRuntimeCharacterStatePayload{}, errors.New("invalid character position")
	}
	if err := validateSaveProgress(player.CharacterLevel, character.ExperienceToNextCharacterLevel); err != nil {
		return saveRuntimeCharacterStatePayload{}, fmt.Errorf("invalid character progress: %w", err)
	}
	if player.CurrentHP < 0 || player.CurrentMana < 0 || player.MagicSpecializationPoints < 0 {
		return saveRuntimeCharacterStatePayload{}, errors.New("invalid negative durable scalar")
	}
	if player.Coins < 0 || player.Coins > world.MaxCharacterCoins {
		return saveRuntimeCharacterStatePayload{}, errors.New("invalid coin balance")
	}
	for _, skillID := range content.AllSkillIDs() {
		if progress := character.SkillProgress(&player.Stats.Skills, skillID); progress != nil {
			if err := validateSaveProgress(*progress, character.ExperienceToNextSkillLevel); err != nil {
				return saveRuntimeCharacterStatePayload{}, fmt.Errorf("invalid skill %q: %w", skillID, err)
			}
		}
	}
	if !finiteNumber(player.RunningDistanceRemainder) || player.RunningDistanceRemainder < 0 || player.RunningDistanceRemainder >= 100 {
		return saveRuntimeCharacterStatePayload{}, errors.New("invalid running distance remainder")
	}
	if player.Stats.Skills.Running == nil && player.RunningDistanceRemainder != 0 {
		return saveRuntimeCharacterStatePayload{}, errors.New("unlearned Running cannot retain distance")
	}
	if err := validateSaveItems(items, player); err != nil {
		return saveRuntimeCharacterStatePayload{}, err
	}
	if err := validateSaveMagic(player.Magic); err != nil {
		return saveRuntimeCharacterStatePayload{}, err
	}
	quests, err := buildQuestSaveRows(player.Quests)
	if err != nil {
		return saveRuntimeCharacterStatePayload{}, err
	}

	return saveRuntimeCharacterStatePayload{
		CharacterID:               player.PlayerID,
		ZoneID:                    player.ZoneID,
		PositionX:                 player.Position.X,
		PositionY:                 player.Position.Y,
		Level:                     player.CharacterLevel.Level,
		CurrentExperience:         player.CharacterLevel.CurrentExperience,
		CurrentHP:                 player.CurrentHP,
		CurrentMana:               player.CurrentMana,
		Coins:                     player.Coins,
		MagicSpecializationPoints: player.MagicSpecializationPoints,
		RunningDistanceRemainder:  player.RunningDistanceRemainder,
		Skills:                    buildSkillSaveRows(player.Stats.Skills),
		Equipment:                 buildEquipmentSaveRows(player.Equipment),
		Inventory:                 buildInventorySaveRows(player.Inventory),
		ElementalMarks:            buildElementalMarkSaveRows(player.Magic.OwnedElements),
		MagicPaths:                buildMagicPathSaveRows(player.Magic.Paths),
		LearnedMagicMarks:         buildLearnedMagicMarkSaveRows(player.Magic.LearnedMarks),
		Quests:                    quests,
	}, nil
}

func validateSaveProgress(progress character.Progress, threshold func(int) int) error {
	if progress.Level < 1 ||
		progress.ExperienceToNext != threshold(progress.Level) ||
		progress.CurrentExperience < 0 ||
		progress.CurrentExperience >= progress.ExperienceToNext {
		return errors.New("progress is outside its canonical bounds")
	}
	return nil
}

func finiteNumber(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func validateSaveItems(items *content.ItemRegistry, player *world.RuntimePlayer) error {
	if items == nil {
		return errors.New("item registry is unavailable")
	}
	seenItems := make(map[string]struct{}, len(player.Inventory))
	for _, item := range player.Inventory {
		if strings.TrimSpace(item.ItemID) == "" ||
			item.ItemID != strings.TrimSpace(item.ItemID) ||
			item.Quantity <= 0 ||
			item.Quantity > character.MaxInventoryItemQuantity {
			return errors.New("invalid inventory row")
		}
		if _, ok := items.Get(item.ItemID); !ok {
			return fmt.Errorf("unknown inventory item %q", item.ItemID)
		}
		if _, duplicate := seenItems[item.ItemID]; duplicate {
			return fmt.Errorf("duplicate inventory item %q", item.ItemID)
		}
		seenItems[item.ItemID] = struct{}{}
	}
	for _, slot := range []content.EquipmentSlot{
		content.EquipmentSlotHead,
		content.EquipmentSlotChest,
		content.EquipmentSlotLegs,
		content.EquipmentSlotFeet,
		content.EquipmentSlotMainHand,
		content.EquipmentSlotOffHand,
	} {
		itemID := player.Equipment.ItemIDForSlot(slot)
		if itemID == "" {
			continue
		}
		definition, ok := items.Get(itemID)
		if !ok || !character.CanEquipItemInSlot(definition, slot, &player.Stats.Skills) {
			return fmt.Errorf("invalid equipment row for slot %q", slot)
		}
	}
	return nil
}

func validateSaveMagic(state magic.CharacterMagicState) error {
	owned := make(map[magic.MarkID]struct{}, len(state.OwnedElements))
	for _, mark := range state.OwnedElements {
		if !magic.IsElementalCrystalMark(mark.ElementMarkID) || mark.AcquiredAtUnix < 0 {
			return errors.New("invalid elemental mark row")
		}
		if _, duplicate := owned[mark.ElementMarkID]; duplicate {
			return errors.New("duplicate elemental mark row")
		}
		owned[mark.ElementMarkID] = struct{}{}
	}
	paths := make(map[string]struct{}, len(state.Paths))
	for _, path := range state.Paths {
		key := string(path.ElementMarkID) + "\x00" + string(path.SpecializationMarkID)
		if !magic.IsElementalCrystalMark(path.ElementMarkID) ||
			!magic.IsSpecializationMark(path.SpecializationMarkID) ||
			path.Depth < magic.TierSpecialization ||
			path.Depth > magic.TierExtraEffect {
			return errors.New("invalid magic path row")
		}
		if _, ok := owned[path.ElementMarkID]; !ok {
			return errors.New("magic path references unowned element")
		}
		if _, duplicate := paths[key]; duplicate {
			return errors.New("duplicate magic path row")
		}
		paths[key] = struct{}{}
	}
	learned := make(map[string]struct{}, len(state.LearnedMarks))
	for _, mark := range state.LearnedMarks {
		definition, ok := magic.GetMarkDefinition(mark.MarkID)
		key := string(mark.MarkCategory) + "\x00" + string(mark.MarkID)
		if !ok || definition.Category != mark.MarkCategory ||
			mark.Level < 1 ||
			mark.CurrentProgress < 0 ||
			mark.ProgressToNext <= 0 ||
			mark.CurrentProgress >= mark.ProgressToNext {
			return errors.New("invalid learned magic mark row")
		}
		if _, duplicate := learned[key]; duplicate {
			return errors.New("duplicate learned magic mark row")
		}
		learned[key] = struct{}{}
	}
	return nil
}

func buildQuestSaveRows(journal []character.QuestProgress) ([]characterQuestSaveRow, error) {
	rows := make([]characterQuestSaveRow, 0, len(journal))
	seenQuests := make(map[string]struct{}, len(journal))
	for _, progress := range journal {
		if strings.TrimSpace(progress.QuestID) == "" || progress.QuestID != strings.TrimSpace(progress.QuestID) || !progress.Status.Valid() || progress.AcceptedAtUnix <= 0 || len(progress.Requirements) == 0 {
			return nil, errors.New("invalid quest save row")
		}
		if _, duplicate := seenQuests[progress.QuestID]; duplicate {
			return nil, fmt.Errorf("duplicate quest save row %q", progress.QuestID)
		}
		seenQuests[progress.QuestID] = struct{}{}
		if (progress.Status == character.QuestStatusCompleted) != (progress.CompletedAtUnix > 0) ||
			(progress.CompletedAtUnix > 0 && progress.CompletedAtUnix < progress.AcceptedAtUnix) {
			return nil, errors.New("invalid quest save timestamp")
		}
		requirements := make([]characterQuestRequirementSaveRow, len(progress.Requirements))
		seenRequirements := make(map[string]struct{}, len(progress.Requirements))
		allComplete := true
		for index, requirement := range progress.Requirements {
			if strings.TrimSpace(requirement.RequirementID) == "" ||
				requirement.RequirementID != strings.TrimSpace(requirement.RequirementID) ||
				requirement.SequenceIndex != index ||
				requirement.RequiredCount <= 0 ||
				requirement.CurrentCount < 0 ||
				requirement.CurrentCount > requirement.RequiredCount ||
				!finiteNumber(requirement.PartialCount) ||
				requirement.PartialCount < 0 ||
				requirement.PartialCount >= 1 ||
				(requirement.CurrentCount == requirement.RequiredCount && requirement.PartialCount != 0) {
				return nil, errors.New("invalid quest requirement save row")
			}
			if _, duplicate := seenRequirements[requirement.RequirementID]; duplicate {
				return nil, errors.New("duplicate quest requirement save row")
			}
			seenRequirements[requirement.RequirementID] = struct{}{}
			if requirement.CurrentCount != requirement.RequiredCount {
				allComplete = false
			}
			requirements[index] = characterQuestRequirementSaveRow{
				RequirementID: requirement.RequirementID,
				CurrentCount:  requirement.CurrentCount,
				RequiredCount: requirement.RequiredCount,
				SequenceIndex: requirement.SequenceIndex,
				PartialCount:  requirement.PartialCount,
			}
		}
		last := progress.Requirements[len(progress.Requirements)-1]
		if last.CurrentCount > 0 {
			for _, earlier := range progress.Requirements[:len(progress.Requirements)-1] {
				if earlier.CurrentCount != earlier.RequiredCount {
					return nil, errors.New("quest return progressed before earlier requirements")
				}
			}
		}
		if (progress.Status == character.QuestStatusActive && allComplete) ||
			(progress.Status != character.QuestStatusActive && !allComplete) {
			return nil, errors.New("quest status does not match requirement counts")
		}
		row := characterQuestSaveRow{
			QuestID:          progress.QuestID,
			Status:           progress.Status,
			AcceptedAt:       time.UnixMilli(progress.AcceptedAtUnix).UTC().Format(time.RFC3339Nano),
			RequirementCount: len(requirements),
			Requirements:     requirements,
		}
		if progress.CompletedAtUnix > 0 {
			completedAt := time.UnixMilli(progress.CompletedAtUnix).UTC().Format(time.RFC3339Nano)
			row.CompletedAt = &completedAt
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].QuestID < rows[j].QuestID })
	return rows, nil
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
