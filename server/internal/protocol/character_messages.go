package protocol

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
)

type CharacterSummaryResponse struct {
	PlayerID         string                     `json:"playerId"`
	Name             string                     `json:"name"`
	ZoneID           string                     `json:"zoneId"`
	CharacterLevel   character.Progress         `json:"characterLevel"`
	CurrentHP        int                        `json:"currentHp"`
	MaxHP            int                        `json:"maxHp"`
	CurrentMana      int                        `json:"currentMana"`
	Coins            int                        `json:"coins"`
	MaxMana          int                        `json:"maxMana"`
	Skills           character.Skills           `json:"skills"`
	FinalBattleStats character.FinalBattleStats `json:"finalBattleStats"`
	Equipment        content.PlayerEquipment    `json:"equipment"`
	EquippedItems    []content.ItemDefinition   `json:"equippedItems"`
	Inventory        []InventoryItemSummary     `json:"inventory"`
	Magic            CharacterMagicSummary      `json:"magic"`
	Quests           QuestJournalSummary        `json:"quests"`
}

// CharacterRefreshRequiredMessage is a payload-free private invalidation. It
// tells the browser that its character summary consumers should reload the
// current server-owned summary.
type CharacterRefreshRequiredMessage struct {
	Type string `json:"type"`
}

func BuildCharacterRefreshRequiredMessage() CharacterRefreshRequiredMessage {
	return CharacterRefreshRequiredMessage{
		Type: "character_refresh_required",
	}
}

type InventoryItemSummary struct {
	InstanceID string                 `json:"instanceId"`
	Quantity   int                    `json:"quantity"`
	Definition content.ItemDefinition `json:"definition"`
}

type CharacterMagicSummary struct {
	OwnedElements        []MagicMarkSummary        `json:"ownedElements"`
	Paths                []MagicPathSummary        `json:"paths"`
	LearnedMarks         []MagicLearnedMarkSummary `json:"learnedMarks"`
	SpecializationPoints int                       `json:"specializationPoints"`
}

type MagicPathSummary struct {
	Element        MagicMarkSummary `json:"element"`
	Specialization MagicMarkSummary `json:"specialization"`
	Depth          int              `json:"depth"`
}

type MagicLearnedMarkSummary struct {
	Mark            MagicMarkSummary `json:"mark"`
	Unlocked        bool             `json:"unlocked"`
	Level           int              `json:"level"`
	CurrentProgress int              `json:"currentProgress"`
	ProgressToNext  int              `json:"progressToNext"`
}

type MagicMarkSummary struct {
	MarkID   string `json:"markId"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type SpendMagicSpecializationPointPayload struct {
	ElementMarkID        string `json:"elementMarkId"`
	SpecializationMarkID string `json:"specializationMarkId"`
}

type MagicSpecializationPointSpendFailedPayload struct {
	Reason string `json:"reason"`
}

type MagicSpecializationPointSpendFailedMessage struct {
	Type    string                                     `json:"type"`
	Payload MagicSpecializationPointSpendFailedPayload `json:"payload"`
}

func MagicMarkDefinitionToSummary(definition magic.MarkDefinition) MagicMarkSummary {
	return MagicMarkSummary{
		MarkID:   string(definition.MarkID),
		Name:     definition.Name,
		Category: string(definition.Category),
	}
}
