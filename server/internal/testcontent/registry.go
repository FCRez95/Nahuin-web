package testcontent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"nahuin/server/internal/content"
)

var (
	registryOnce sync.Once
	registry     *content.Registry
	registryErr  error
)

// LoadRegistry returns the immutable production registry parsed from the
// installed World Bundle. Tests in higher-level packages share this cached
// instance so the multi-megabyte bundle is decoded only once per test binary.
func LoadRegistry() (*content.Registry, error) {
	registryOnce.Do(func() {
		_, currentFile, _, ok := runtime.Caller(0)
		if !ok {
			registryErr = fmt.Errorf("resolve test content helper path")
			return
		}
		bundlePath := filepath.Join(
			filepath.Dir(currentFile),
			"..",
			"..",
			"data",
			"world",
			"nahuin-world.json",
		)
		bundleBytes, err := os.ReadFile(bundlePath)
		if err != nil {
			registryErr = fmt.Errorf(
				"read installed World Bundle test registry: %w",
				err,
			)
			return
		}
		var bundle installedBundle
		if err := json.Unmarshal(bundleBytes, &bundle); err != nil {
			registryErr = fmt.Errorf(
				"decode installed World Bundle test registry: %w",
				err,
			)
			return
		}
		definitions := bundle.Registry.definitions()
		registry, registryErr = content.NewRegistry(definitions)
		if registryErr != nil {
			registryErr = fmt.Errorf(
				"construct installed World Bundle test registry: %w",
				registryErr,
			)
		}
	})
	return registry, registryErr
}

func Monster(monsterID string) (content.MonsterDefinition, error) {
	registry, err := LoadRegistry()
	if err != nil {
		return content.MonsterDefinition{}, err
	}
	definition, ok := registry.Monsters().Get(monsterID)
	if !ok {
		return content.MonsterDefinition{}, fmt.Errorf(
			"installed World Bundle has no monster %q",
			monsterID,
		)
	}
	return definition, nil
}

type installedBundle struct {
	Registry installedRegistry `json:"registry"`
}

type installedRegistry struct {
	Items                []content.ItemDefinition                `json:"items"`
	Monsters             []installedMonsterDefinition            `json:"monsters"`
	MonsterLootTables    []content.MonsterLootTableDefinition    `json:"monsterLootTables"`
	Quests               []content.QuestDefinition               `json:"quests"`
	NPCs                 []content.NPCDefinition                 `json:"npcs"`
	Dialogues            []content.DialogueDefinition            `json:"dialogues"`
	DialogueSets         []content.DialogueSetDefinition         `json:"dialogueSets"`
	DialogueGroups       []content.QuestDialogueGroupDefinition  `json:"questDialogueGroups"`
	InformationDialogues []content.InformationDialogueDefinition `json:"informationDialogues"`
	ActionDialogues      []content.ActionDialogueDefinition      `json:"actionDialogues"`
	Merchants            []content.MerchantDefinition            `json:"merchants"`
}

type installedMonsterDefinition struct {
	MonsterID            string   `json:"monsterId"`
	MaxHP                int      `json:"maxHp"`
	ExperienceReward     int      `json:"experienceReward"`
	AttackPower          int      `json:"attackPower"`
	AttackInterval       float64  `json:"attackInterval"`
	AttackRange          float64  `json:"attackRange"`
	MovementSpeed        float64  `json:"movementSpeed"`
	AggroRange           float64  `json:"aggroRange"`
	ChaseRange           float64  `json:"chaseRange"`
	DodgeChance          float64  `json:"dodgeChance"`
	BlockChance          float64  `json:"blockChance"`
	Defense              int      `json:"defense"`
	HPRegen              float64  `json:"hpRegen"`
	ManaRegen            float64  `json:"manaRegen"`
	ElementalResistances []string `json:"elementalResistances"`
	ElementalWeaknesses  []string `json:"elementalWeaknesses"`
}

func (registry installedRegistry) definitions() content.RegistryDefinitions {
	monsters := make(
		[]content.MonsterDefinition,
		len(registry.Monsters),
	)
	for index, monster := range registry.Monsters {
		monsters[index] = content.MonsterDefinition{
			MonsterID: monster.MonsterID,
			Stats: content.MonsterStats{
				MaxHP:                monster.MaxHP,
				ExperienceReward:     monster.ExperienceReward,
				AttackPower:          monster.AttackPower,
				AttackInterval:       monster.AttackInterval,
				AttackRange:          monster.AttackRange,
				MovementSpeed:        monster.MovementSpeed,
				AggroRange:           monster.AggroRange,
				ChaseRange:           monster.ChaseRange,
				DodgeChance:          monster.DodgeChance,
				BlockChance:          monster.BlockChance,
				Defense:              monster.Defense,
				HPRegen:              monster.HPRegen,
				ManaRegen:            monster.ManaRegen,
				ElementalResistances: append([]string(nil), monster.ElementalResistances...),
				ElementalWeaknesses:  append([]string(nil), monster.ElementalWeaknesses...),
			},
		}
	}
	return content.RegistryDefinitions{
		Items:                registry.Items,
		Monsters:             monsters,
		MonsterLootTables:    registry.MonsterLootTables,
		Quests:               registry.Quests,
		NPCs:                 registry.NPCs,
		Dialogues:            registry.Dialogues,
		DialogueSets:         registry.DialogueSets,
		DialogueGroups:       registry.DialogueGroups,
		InformationDialogues: registry.InformationDialogues,
		ActionDialogues:      registry.ActionDialogues,
		Merchants:            registry.Merchants,
	}
}
