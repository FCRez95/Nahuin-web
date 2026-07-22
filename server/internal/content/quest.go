package content

import (
	"fmt"
	"sort"
	"strings"
)

const (
	QuestIDRookGuardFirstStepsBeyondStone    = "rookguard_first_steps_beyond_stone"
	NPCIDRookGuardGatewayCrystal             = "rookguard_gateway_crystal"
	NPCIDRookGuardCrys                       = "rookguard_crys"
	QuestTargetIDRookGuardCrys               = NPCIDRookGuardCrys
	QuestRequirementIDSpeakWithCrys          = "speak_with_crys"
	QuestRequirementIDReturnToGatewayCrystal = "return_to_gateway_crystal"
)

type QuestRequirementType string

const (
	QuestRequirementTypeTalkToNPC          QuestRequirementType = "talk_to_npc"
	QuestRequirementTypeReturnToQuestGiver QuestRequirementType = "return_to_quest_giver"
)

func (requirementType QuestRequirementType) valid() bool {
	return requirementType == QuestRequirementTypeTalkToNPC || requirementType == QuestRequirementTypeReturnToQuestGiver
}

type QuestRequirementDefinition struct {
	RequirementID string
	Type          QuestRequirementType
	TargetID      string
	RequiredCount int
	Text          string
}

type QuestRewardDefinition struct {
	Experience int
}

type QuestDefinition struct {
	QuestID      string
	Title        string
	Description  string
	QuestGiverID string
	Requirements []QuestRequirementDefinition
	Rewards      QuestRewardDefinition
}

type QuestRegistry struct {
	definitions map[string]QuestDefinition
	questIDs    []string
}

func NewQuestRegistry(definitions []QuestDefinition) (*QuestRegistry, error) {
	registry := &QuestRegistry{
		definitions: make(map[string]QuestDefinition, len(definitions)),
		questIDs:    make([]string, 0, len(definitions)),
	}

	for _, definition := range definitions {
		if err := validateQuestDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.definitions[definition.QuestID]; exists {
			return nil, fmt.Errorf("duplicate quest ID %q", definition.QuestID)
		}

		copy := copyQuestDefinition(definition)
		registry.definitions[copy.QuestID] = copy
		registry.questIDs = append(registry.questIDs, copy.QuestID)
	}

	sort.Strings(registry.questIDs)
	return registry, nil
}

func (registry *QuestRegistry) Get(questID string) (QuestDefinition, bool) {
	if registry == nil {
		return QuestDefinition{}, false
	}
	definition, ok := registry.definitions[questID]
	if !ok {
		return QuestDefinition{}, false
	}
	return copyQuestDefinition(definition), true
}

func (registry *QuestRegistry) All() []QuestDefinition {
	if registry == nil {
		return []QuestDefinition{}
	}
	definitions := make([]QuestDefinition, 0, len(registry.questIDs))
	for _, questID := range registry.questIDs {
		definition, _ := registry.Get(questID)
		definitions = append(definitions, definition)
	}
	return definitions
}

func (registry *QuestRegistry) ForGiver(questGiverID string) []QuestDefinition {
	definitions := make([]QuestDefinition, 0)
	for _, definition := range registry.All() {
		if definition.QuestGiverID == questGiverID {
			definitions = append(definitions, definition)
		}
	}
	return definitions
}

func validateQuestDefinition(definition QuestDefinition) error {
	if err := validateIdentifier("quest ID", definition.QuestID); err != nil {
		return err
	}
	if err := validateRequiredText("quest title", definition.Title, maxShortContentBytes); err != nil {
		return fmt.Errorf("quest %q: %w", definition.QuestID, err)
	}
	if err := validateRequiredText("quest description", definition.Description, maxDialogueTextBytes); err != nil {
		return fmt.Errorf("quest %q: %w", definition.QuestID, err)
	}
	if err := validateIdentifier("quest giver ID", definition.QuestGiverID); err != nil {
		return fmt.Errorf("quest %q: %w", definition.QuestID, err)
	}
	if definition.Rewards.Experience < 0 {
		return fmt.Errorf("quest %q has negative experience reward", definition.QuestID)
	}
	if len(definition.Requirements) == 0 {
		return fmt.Errorf("quest %q must contain at least one requirement", definition.QuestID)
	}

	requirementIDs := make(map[string]struct{}, len(definition.Requirements))
	for _, requirement := range definition.Requirements {
		if err := validateIdentifier("quest requirement ID", requirement.RequirementID); err != nil {
			return fmt.Errorf("quest %q: %w", definition.QuestID, err)
		}
		if _, exists := requirementIDs[requirement.RequirementID]; exists {
			return fmt.Errorf("quest %q has duplicate requirement ID %q", definition.QuestID, requirement.RequirementID)
		}
		requirementIDs[requirement.RequirementID] = struct{}{}
		if !requirement.Type.valid() {
			return fmt.Errorf("quest %q requirement %q has invalid type %q", definition.QuestID, requirement.RequirementID, requirement.Type)
		}
		if err := validateIdentifier("quest requirement target ID", requirement.TargetID); err != nil {
			return fmt.Errorf("quest %q requirement %q: %w", definition.QuestID, requirement.RequirementID, err)
		}
		if requirement.RequiredCount <= 0 {
			return fmt.Errorf("quest %q requirement %q has non-positive required count", definition.QuestID, requirement.RequirementID)
		}
		if err := validateRequiredText("quest requirement text", requirement.Text, maxDialogueTextBytes); err != nil {
			return fmt.Errorf("quest %q requirement %q: %w", definition.QuestID, requirement.RequirementID, err)
		}
	}
	return nil
}

func copyQuestDefinition(definition QuestDefinition) QuestDefinition {
	definition.Requirements = append([]QuestRequirementDefinition(nil), definition.Requirements...)
	return definition
}

func validateIdentifier(fieldName, value string) error {
	return validateRequiredText(fieldName, value, maxShortContentBytes)
}

func validateRequiredText(fieldName, value string, maximumBytes int) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is empty", fieldName)
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("%s must be trimmed", fieldName)
	}
	if len(value) > maximumBytes {
		return fmt.Errorf("%s exceeds %d UTF-8 bytes", fieldName, maximumBytes)
	}
	return nil
}
