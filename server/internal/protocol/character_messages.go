package protocol

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

type CharacterSummaryResponse struct {
	PlayerID         string                     `json:"playerId"`
	Name             string                     `json:"name"`
	ZoneID           string                     `json:"zoneId"`
	CharacterLevel   character.Progress         `json:"characterLevel"`
	CurrentHP        int                        `json:"currentHp"`
	MaxHP            int                        `json:"maxHp"`
	CurrentMana      int                        `json:"currentMana"`
	MaxMana          int                        `json:"maxMana"`
	Skills           character.Skills           `json:"skills"`
	FinalBattleStats character.FinalBattleStats `json:"finalBattleStats"`
	Equipment        content.PlayerEquipment    `json:"equipment"`
	EquippedItems    []content.ItemDefinition   `json:"equippedItems"`
	Inventory        []InventoryItemSummary     `json:"inventory"`
	Marks            []CharacterMarkSummary     `json:"marks"`
}

type InventoryItemSummary struct {
	InstanceID string                 `json:"instanceId"`
	Quantity   int                    `json:"quantity"`
	Definition content.ItemDefinition `json:"definition"`
}

type CharacterMarkSummary struct {
	MarkID   string `json:"markId"`
	Name     string `json:"name"`
	Category string `json:"category"`
}
