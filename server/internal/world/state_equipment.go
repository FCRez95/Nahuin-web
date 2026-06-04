package world

import (
	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func (s *State) EquipItem(playerID string, inventoryItemID string, slot content.EquipmentSlot) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player.CurrentHP <= 0 {
		return false
	}

	return character.EquipItem(
		&player.Inventory,
		&player.Equipment,
		player.CharacterLevel,
		inventoryItemID,
		slot,
	)
}

func (s *State) UnequipItem(playerID string, slot content.EquipmentSlot) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	player, ok := s.Players[playerID]
	if !ok || player.CurrentHP <= 0 {
		return false
	}

	return character.UnequipItem(
		&player.Inventory,
		&player.Equipment,
		slot,
	)
}
