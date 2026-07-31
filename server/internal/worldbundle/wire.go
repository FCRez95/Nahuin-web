package worldbundle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// The DTOs in this file deliberately mirror the World Builder export instead
// of reusing runtime content or gameplay types. Their declaration order is the
// canonical JSON property order used by the schema-v2 checksum.

type bundleDTO struct {
	SchemaVersion int                     `json:"schemaVersion"`
	Revision      string                  `json:"revision"`
	Checksum      string                  `json:"checksum"`
	Maps          []gameplayMapDTO        `json:"maps"`
	Registry      contentRegistryDTO      `json:"registry"`
	NPCPlacements npcPlacementSnapshotDTO `json:"npcPlacements"`
	MonsterLairs  monsterLairSnapshotDTO  `json:"monsterLairs"`
}

type checksumPayloadDTO struct {
	SchemaVersion int                     `json:"schemaVersion"`
	Maps          []gameplayMapDTO        `json:"maps"`
	Registry      contentRegistryDTO      `json:"registry"`
	NPCPlacements npcPlacementSnapshotDTO `json:"npcPlacements"`
	MonsterLairs  monsterLairSnapshotDTO  `json:"monsterLairs"`
}

type gameplayMapDTO struct {
	ZoneID  string       `json:"zoneId"`
	Width   json.Number  `json:"width" wire:"integer"`
	Height  json.Number  `json:"height" wire:"integer"`
	OriginX json.Number  `json:"originX" wire:"integer"`
	OriginY json.Number  `json:"originY" wire:"integer"`
	Tiles   []mapTileDTO `json:"tiles"`
}

type mapTileDTO struct {
	X        json.Number `json:"x" wire:"integer"`
	Y        json.Number `json:"y" wire:"integer"`
	TileID   string      `json:"tileId"`
	Walkable bool        `json:"walkable"`
}

type contentRegistryDTO struct {
	SchemaVersion        int                      `json:"schemaVersion"`
	NPCs                 []npcDefinitionDTO       `json:"npcs"`
	Items                []itemDefinitionDTO      `json:"items"`
	Monsters             []monsterDefinitionDTO   `json:"monsters"`
	MonsterLootTables    []monsterLootTableDTO    `json:"monsterLootTables"`
	Quests               []questDefinitionDTO     `json:"quests"`
	Dialogues            []dialogueDefinitionDTO  `json:"dialogues"`
	DialogueSets         []dialogueSetDTO         `json:"dialogueSets"`
	QuestDialogueGroups  []questDialogueGroupDTO  `json:"questDialogueGroups"`
	InformationDialogues []informationDialogueDTO `json:"informationDialogues"`
	ActionDialogues      []actionDialogueDTO      `json:"actionDialogues"`
	Merchants            []merchantDTO            `json:"merchants"`
}

type npcDefinitionDTO struct {
	NPCID                string      `json:"npcId"`
	Name                 string      `json:"name"`
	BodyRadius           json.Number `json:"bodyRadius"`
	InteractionDistance  json.Number `json:"interactionDistance"`
	VisualID             string      `json:"visualId"`
	InteractionType      string      `json:"interactionType"`
	InteractionContentID string      `json:"interactionContentId"`
}

type itemDefinitionDTO struct {
	ItemID      string                   `json:"itemId"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	ItemKind    string                   `json:"itemKind"`
	Equipment   *equipmentDefinitionDTO  `json:"equipment,omitempty" wire:"optional"`
	Consumable  *consumableDefinitionDTO `json:"consumable,omitempty" wire:"optional"`
}

type equipmentDefinitionDTO struct {
	EquipmentType    string          `json:"equipmentType"`
	RequiredLevel    json.Number     `json:"requiredLevel" wire:"integer"`
	AllowedSlots     []string        `json:"allowedSlots"`
	AttackPowerBonus json.Number     `json:"attackPowerBonus" wire:"integer"`
	DefenseBonus     json.Number     `json:"defenseBonus" wire:"integer"`
	AttackInterval   json.Number     `json:"attackInterval"`
	AttackRange      json.Number     `json:"attackRange"`
	WeaponSkillType  string          `json:"weaponSkillType"`
	SkillBonuses     skillBonusesDTO `json:"skillBonuses"`
}

type skillBonusesDTO struct {
	Running          json.Number `json:"running" wire:"integer"`
	Dodging          json.Number `json:"dodging" wire:"integer"`
	Blocking         json.Number `json:"blocking" wire:"integer"`
	UnarmedCombat    json.Number `json:"unarmedCombat" wire:"integer"`
	AxeFighting      json.Number `json:"axeFighting" wire:"integer"`
	SwordFighting    json.Number `json:"swordFighting" wire:"integer"`
	ClubFighting     json.Number `json:"clubFighting" wire:"integer"`
	DistanceFighting json.Number `json:"distanceFighting" wire:"integer"`
	Shield           json.Number `json:"shield" wire:"integer"`
	Magic            json.Number `json:"magic" wire:"integer"`
}

type consumableDefinitionDTO struct {
	HealthRestoreAmount json.Number `json:"healthRestoreAmount" wire:"integer"`
}

type monsterDefinitionDTO struct {
	MonsterID            string      `json:"monsterId"`
	MaxHP                json.Number `json:"maxHp" wire:"integer"`
	ExperienceReward     json.Number `json:"experienceReward" wire:"integer"`
	AttackPower          json.Number `json:"attackPower" wire:"integer"`
	AttackInterval       json.Number `json:"attackInterval"`
	AttackRange          json.Number `json:"attackRange"`
	MovementSpeed        json.Number `json:"movementSpeed"`
	AggroRange           json.Number `json:"aggroRange"`
	ChaseRange           json.Number `json:"chaseRange"`
	DodgeChance          json.Number `json:"dodgeChance"`
	BlockChance          json.Number `json:"blockChance"`
	Defense              json.Number `json:"defense" wire:"integer"`
	HPRegen              json.Number `json:"hpRegen"`
	ManaRegen            json.Number `json:"manaRegen"`
	ElementalResistances []string    `json:"elementalResistances"`
	ElementalWeaknesses  []string    `json:"elementalWeaknesses"`
}

type monsterLootTableDTO struct {
	MonsterID string                `json:"monsterId"`
	Entries   []monsterLootEntryDTO `json:"entries"`
}

type monsterLootEntryDTO struct {
	ItemID      string      `json:"itemId"`
	DropChance  json.Number `json:"dropChance"`
	MinQuantity json.Number `json:"minQuantity" wire:"integer"`
	MaxQuantity json.Number `json:"maxQuantity" wire:"integer"`
}

type questDefinitionDTO struct {
	QuestID                string                          `json:"questId"`
	Title                  string                          `json:"title"`
	Description            string                          `json:"description"`
	QuestGiverID           string                          `json:"questGiverId"`
	Requirements           []questRequirementDTO           `json:"requirements"`
	RevealItemRequirements []questRevealItemRequirementDTO `json:"revealItemRequirements"`
	AcceptanceItemIDs      []string                        `json:"acceptanceItemIds"`
	RewardExperience       json.Number                     `json:"rewardExperience" wire:"integer"`
	RewardItems            []questItemRewardDTO            `json:"rewardItems"`
	RewardLearnedSkill     string                          `json:"rewardLearnedSkill"`
}

type questRequirementDTO struct {
	RequirementID   string      `json:"requirementId"`
	Type            string      `json:"type"`
	TargetID        string      `json:"targetId"`
	RequiredSkillID string      `json:"requiredSkillId"`
	RequiredCount   json.Number `json:"requiredCount" wire:"integer"`
	Text            string      `json:"text"`
}

type questRevealItemRequirementDTO struct {
	ItemID              string      `json:"itemId"`
	RequiredQuantity    json.Number `json:"requiredQuantity" wire:"integer"`
	ConsumeOnAcceptance bool        `json:"consumeOnAcceptance"`
}

type questItemRewardDTO struct {
	ItemID   string      `json:"itemId"`
	Quantity json.Number `json:"quantity" wire:"integer"`
}

type dialogueDefinitionDTO struct {
	ID          string            `json:"id"`
	SpeakerName string            `json:"speakerName"`
	Pages       []dialoguePageDTO `json:"pages"`
}

type dialoguePageDTO struct {
	Text       string                 `json:"text"`
	AllowBack  *bool                  `json:"allowBack" wire:"nullable"`
	TaskStatus *dialogueTaskStatusDTO `json:"taskStatus" wire:"nullable"`
	Choices    []dialogueChoiceDTO    `json:"choices"`
}

type dialogueTaskStatusDTO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type dialogueChoiceDTO struct {
	ChoiceID   string                 `json:"choiceId"`
	Label      string                 `json:"label"`
	Action     *dialogueActionDTO     `json:"action" wire:"nullable"`
	Navigation *dialogueNavigationDTO `json:"navigation" wire:"nullable"`
}

type dialogueActionDTO struct {
	Type             string       `json:"type"`
	QuestID          string       `json:"questId"`
	SuccessPageIndex *json.Number `json:"successPageIndex" wire:"nullable,integer"`
}

type dialogueNavigationDTO struct {
	QuestID       string      `json:"questId"`
	NextPageIndex json.Number `json:"nextPageIndex" wire:"integer"`
}

type dialogueSetDTO struct {
	ID                  string `json:"id"`
	QuestID             string `json:"questId"`
	OfferDialogueID     string `json:"offerDialogueId"`
	ActiveDialogueID    string `json:"activeDialogueId"`
	ReadyDialogueID     string `json:"readyDialogueId"`
	CompletedDialogueID string `json:"completedDialogueId"`
}

type questDialogueGroupDTO struct {
	ID                     string   `json:"id"`
	QuestGiverID           string   `json:"questGiverId"`
	LessonSetIDs           []string `json:"lessonSetIds"`
	OfferDialogueID        string   `json:"offerDialogueId"`
	AllCompletedDialogueID string   `json:"allCompletedDialogueId"`
	UnavailableDialogueID  string   `json:"unavailableDialogueId"`
}

type informationDialogueDTO struct {
	ID           string                        `json:"id"`
	Title        string                        `json:"title"`
	Introduction string                        `json:"introduction"`
	Topics       []informationDialogueTopicDTO `json:"topics"`
}

type informationDialogueTopicDTO struct {
	TopicID       string `json:"topicId"`
	ParentTopicID string `json:"parentTopicId"`
	Label         string `json:"label"`
	Text          string `json:"text"`
}

type actionDialogueDTO struct {
	ID          string                  `json:"id"`
	SpeakerName string                  `json:"speakerName"`
	Pages       []actionDialoguePageDTO `json:"pages"`
}

type actionDialoguePageDTO struct {
	Text      string                    `json:"text"`
	AllowBack *bool                     `json:"allowBack" wire:"nullable"`
	Choices   []actionDialogueChoiceDTO `json:"choices"`
}

type actionDialogueChoiceDTO struct {
	ChoiceID           string                       `json:"choiceId"`
	Label              string                       `json:"label"`
	Action             *actionDialogueActionDTO     `json:"action" wire:"nullable"`
	Navigation         *actionDialogueNavigationDTO `json:"navigation" wire:"nullable"`
	ClosesConversation bool                         `json:"closesConversation"`
}

type actionDialogueActionDTO struct {
	ActionID         string       `json:"actionId"`
	SuccessPageIndex *json.Number `json:"successPageIndex" wire:"nullable,integer"`
}

type actionDialogueNavigationDTO struct {
	NextPageIndex json.Number `json:"nextPageIndex" wire:"integer"`
}

type merchantDTO struct {
	ID       string            `json:"id"`
	Greeting string            `json:"greeting"`
	Items    []merchantItemDTO `json:"items"`
}

type merchantItemDTO struct {
	ItemID          string       `json:"itemId"`
	PlayerBuyPrice  *json.Number `json:"playerBuyPrice" wire:"nullable,integer"`
	PlayerSellPrice *json.Number `json:"playerSellPrice" wire:"nullable,integer"`
}

type positionDTO struct {
	X json.Number `json:"x" wire:"integer"`
	Y json.Number `json:"y" wire:"integer"`
}

type npcPlacementSnapshotDTO struct {
	SchemaVersion int               `json:"schemaVersion"`
	Placements    []npcPlacementDTO `json:"placements"`
}

type npcPlacementDTO struct {
	PlacementID string      `json:"placementId"`
	NPCID       string      `json:"npcId"`
	ZoneID      string      `json:"zoneId"`
	Position    positionDTO `json:"position"`
}

type monsterLairSnapshotDTO struct {
	SchemaVersion int              `json:"schemaVersion"`
	Lairs         []monsterLairDTO `json:"lairs"`
}

type monsterLairDTO struct {
	LairID    string                      `json:"lairId"`
	ZoneID    string                      `json:"zoneId"`
	Position  positionDTO                 `json:"position"`
	Locations []monsterRespawnLocationDTO `json:"locations"`
}

type monsterRespawnLocationDTO struct {
	LocationID  string                 `json:"locationId"`
	Position    positionDTO            `json:"position"`
	Populations []monsterPopulationDTO `json:"populations"`
}

type monsterPopulationDTO struct {
	PopulationID   string                 `json:"populationId"`
	MonsterID      string                 `json:"monsterId"`
	RespawnDelayMS json.Number            `json:"respawnDelayMs" wire:"integer"`
	SpawnPoints    []monsterSpawnPointDTO `json:"spawnPoints"`
}

type monsterSpawnPointDTO struct {
	SpawnPointID string      `json:"spawnPointId"`
	Position     positionDTO `json:"position"`
}

var jsonNumberType = reflect.TypeOf(json.Number(""))

type wireOptions struct {
	optional bool
	nullable bool
	integer  bool
}

func validateWireShape(raw []byte, target any, label string) error {
	targetType := reflect.TypeOf(target)
	if targetType == nil {
		return fmt.Errorf("%s validator target is missing", label)
	}
	for targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	return validateWireValue(raw, targetType, label, wireOptions{})
}

func validateWireValue(
	raw []byte,
	valueType reflect.Type,
	label string,
	options wireOptions,
) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return fmt.Errorf("%s is missing", label)
	}
	if bytes.Equal(trimmed, []byte("null")) {
		if options.nullable {
			return nil
		}
		return fmt.Errorf("%s must not be null", label)
	}

	for valueType.Kind() == reflect.Pointer {
		valueType = valueType.Elem()
	}
	if valueType == jsonNumberType {
		return validateWireNumber(trimmed, label, options.integer)
	}

	switch valueType.Kind() {
	case reflect.Struct:
		if trimmed[0] != '{' {
			return fmt.Errorf("%s must be an object", label)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(trimmed, &fields); err != nil {
			return fmt.Errorf("%s must be an object: %w", label, err)
		}

		expected := make(map[string]reflect.StructField, valueType.NumField())
		for index := 0; index < valueType.NumField(); index++ {
			field := valueType.Field(index)
			jsonName := strings.Split(field.Tag.Get("json"), ",")[0]
			if jsonName == "" || jsonName == "-" {
				continue
			}
			expected[jsonName] = field
		}
		for name := range fields {
			if _, ok := expected[name]; !ok {
				return fmt.Errorf("%s contains unknown field %q", label, name)
			}
		}
		for name, field := range expected {
			fieldOptions := parseWireOptions(field.Tag.Get("wire"))
			fieldRaw, ok := fields[name]
			if !ok {
				if fieldOptions.optional {
					continue
				}
				return fmt.Errorf("%s is missing required field %q", label, name)
			}
			if err := validateWireValue(
				fieldRaw,
				field.Type,
				fmt.Sprintf("%s field %q", label, name),
				fieldOptions,
			); err != nil {
				return err
			}
		}
		return nil

	case reflect.Slice:
		if trimmed[0] != '[' {
			return fmt.Errorf("%s must be an array", label)
		}
		var entries []json.RawMessage
		if err := json.Unmarshal(trimmed, &entries); err != nil {
			return fmt.Errorf("%s must be an array: %w", label, err)
		}
		for index, entry := range entries {
			if err := validateWireValue(
				entry,
				valueType.Elem(),
				fmt.Sprintf("%s entry %d", label, index),
				wireOptions{},
			); err != nil {
				return err
			}
		}
		return nil

	case reflect.String:
		if trimmed[0] != '"' {
			return fmt.Errorf("%s must be a string", label)
		}
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return fmt.Errorf("%s must be a string: %w", label, err)
		}
		return nil

	case reflect.Bool:
		if !bytes.Equal(trimmed, []byte("true")) &&
			!bytes.Equal(trimmed, []byte("false")) {
			return fmt.Errorf("%s must be a boolean", label)
		}
		return nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return validateWireNumber(trimmed, label, true)
	}

	return fmt.Errorf("%s has unsupported wire type %s", label, valueType)
}

func validateWireNumber(raw []byte, label string, integer bool) error {
	if len(raw) == 0 ||
		(raw[0] != '-' && (raw[0] < '0' || raw[0] > '9')) {
		return fmt.Errorf("%s must be a number", label)
	}
	number := json.Number(string(raw))
	value, err := number.Float64()
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return fmt.Errorf("%s must be a finite number", label)
	}
	if integer {
		integerValue, err := strconv.ParseInt(string(raw), 10, 64)
		if err != nil || integerValue < -maxSafeJSONInteger ||
			integerValue > maxSafeJSONInteger {
			return fmt.Errorf("%s must be a safe integer", label)
		}
	}
	return nil
}

func parseWireOptions(tag string) wireOptions {
	var result wireOptions
	for _, option := range strings.Split(tag, ",") {
		switch option {
		case "optional":
			result.optional = true
		case "nullable":
			result.nullable = true
		case "integer":
			result.integer = true
		}
	}
	return result
}
