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
	QuestRequirementTypeWeaponHits         QuestRequirementType = "weapon_hits"
	QuestRequirementTypeMonsterKills       QuestRequirementType = "monster_kills"
	QuestRequirementTypeDistanceTraveled   QuestRequirementType = "distance_traveled"
	QuestRequirementTypeIncomingHits       QuestRequirementType = "incoming_hits"
	QuestRequirementTypeSuccessfulBlocks   QuestRequirementType = "successful_blocks"
	QuestRequirementTypeSuccessfulDodges   QuestRequirementType = "successful_dodges"
)

func (requirementType QuestRequirementType) valid() bool {
	switch requirementType {
	case QuestRequirementTypeTalkToNPC,
		QuestRequirementTypeReturnToQuestGiver,
		QuestRequirementTypeWeaponHits,
		QuestRequirementTypeMonsterKills,
		QuestRequirementTypeDistanceTraveled,
		QuestRequirementTypeIncomingHits,
		QuestRequirementTypeSuccessfulBlocks,
		QuestRequirementTypeSuccessfulDodges:
		return true
	default:
		return false
	}
}

type QuestRequirementDefinition struct {
	RequirementID   string
	Type            QuestRequirementType
	TargetID        string
	RequiredSkillID SkillID
	RequiredCount   int
	Text            string
}

type QuestDefinition struct {
	QuestID            string
	Title              string
	Description        string
	QuestGiverID       string
	Requirements       []QuestRequirementDefinition
	AcceptanceItemIDs  []string
	RewardExperience   int
	RewardLearnedSkill SkillID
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
	if definition.RewardExperience < 0 {
		return fmt.Errorf("quest %q has negative experience reward", definition.QuestID)
	}
	if definition.RewardLearnedSkill != "" && !definition.RewardLearnedSkill.Valid() {
		return fmt.Errorf("quest %q has invalid learned-skill reward %q", definition.QuestID, definition.RewardLearnedSkill)
	}
	if len(definition.Requirements) == 0 {
		return fmt.Errorf("quest %q must contain at least one requirement", definition.QuestID)
	}

	itemIDs := make(map[string]struct{}, len(definition.AcceptanceItemIDs))
	for _, itemID := range definition.AcceptanceItemIDs {
		if err := validateIdentifier("acceptance item ID", itemID); err != nil {
			return fmt.Errorf("quest %q: %w", definition.QuestID, err)
		}
		if _, exists := ItemRegistry[itemID]; !exists {
			return fmt.Errorf("quest %q references missing acceptance item %q", definition.QuestID, itemID)
		}
		if _, exists := itemIDs[itemID]; exists {
			return fmt.Errorf("quest %q has duplicate acceptance item %q", definition.QuestID, itemID)
		}
		itemIDs[itemID] = struct{}{}
	}

	requirementIDs := make(map[string]struct{}, len(definition.Requirements))
	returnCount := 0
	for index, requirement := range definition.Requirements {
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
		switch requirement.Type {
		case QuestRequirementTypeTalkToNPC, QuestRequirementTypeReturnToQuestGiver:
			if err := validateIdentifier("quest requirement target ID", requirement.TargetID); err != nil {
				return fmt.Errorf("quest %q requirement %q: %w", definition.QuestID, requirement.RequirementID, err)
			}
			if requirement.RequiredSkillID != "" {
				return fmt.Errorf("quest %q requirement %q cannot have a skill qualifier", definition.QuestID, requirement.RequirementID)
			}
			if requirement.Type == QuestRequirementTypeReturnToQuestGiver {
				returnCount++
				if index != len(definition.Requirements)-1 {
					return fmt.Errorf("quest %q return requirement %q must be final", definition.QuestID, requirement.RequirementID)
				}
			}
		case QuestRequirementTypeWeaponHits, QuestRequirementTypeMonsterKills:
			if requirement.TargetID != "" {
				return fmt.Errorf("quest %q requirement %q cannot have a target qualifier", definition.QuestID, requirement.RequirementID)
			}
			if !isTrainableWeaponSkill(requirement.RequiredSkillID) {
				return fmt.Errorf("quest %q requirement %q has invalid weapon skill qualifier %q", definition.QuestID, requirement.RequirementID, requirement.RequiredSkillID)
			}
		default:
			if requirement.TargetID != "" || requirement.RequiredSkillID != "" {
				return fmt.Errorf("quest %q requirement %q cannot have target or skill qualifiers", definition.QuestID, requirement.RequirementID)
			}
		}
		if requirement.RequiredCount <= 0 {
			return fmt.Errorf("quest %q requirement %q has non-positive required count", definition.QuestID, requirement.RequirementID)
		}
		if err := validateRequiredText("quest requirement text", requirement.Text, maxDialogueTextBytes); err != nil {
			return fmt.Errorf("quest %q requirement %q: %w", definition.QuestID, requirement.RequirementID, err)
		}
	}
	if definition.RewardLearnedSkill != "" && returnCount != 1 {
		return fmt.Errorf("quest %q with learned-skill reward must contain exactly one final return requirement", definition.QuestID)
	}
	return nil
}

func copyQuestDefinition(definition QuestDefinition) QuestDefinition {
	definition.Requirements = append([]QuestRequirementDefinition(nil), definition.Requirements...)
	definition.AcceptanceItemIDs = append([]string(nil), definition.AcceptanceItemIDs...)
	return definition
}

func isTrainableWeaponSkill(skillID SkillID) bool {
	switch skillID {
	case SkillIDAxeFighting, SkillIDSwordFighting, SkillIDClubFighting, SkillIDDistanceFighting:
		return true
	default:
		return false
	}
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
