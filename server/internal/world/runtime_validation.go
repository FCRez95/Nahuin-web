package world

import (
	"fmt"
	"math"
	"strings"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
	"nahuin/server/internal/magic"
	"nahuin/server/internal/questflow"
)

func ValidateRuntimePlayerSnapshot(registry *content.Registry, player *RuntimePlayer) error {
	if registry == nil || registry.Items() == nil || registry.Quests() == nil {
		return fmt.Errorf("content registry is unavailable")
	}
	if player == nil {
		return fmt.Errorf("runtime player is missing")
	}
	if strings.TrimSpace(player.PlayerID) == "" || player.PlayerID != strings.TrimSpace(player.PlayerID) {
		return fmt.Errorf("runtime player ID is invalid")
	}
	if strings.TrimSpace(player.ZoneID) == "" || player.ZoneID != strings.TrimSpace(player.ZoneID) {
		return fmt.Errorf("runtime player zone is invalid")
	}
	if !finite(player.Position.X) || !finite(player.Position.Y) {
		return fmt.Errorf("runtime player position is invalid")
	}
	if player.CurrentHP < 0 || player.CurrentMana < 0 || player.MagicSpecializationPoints < 0 {
		return fmt.Errorf("runtime player durable scalar is negative")
	}
	if player.Coins < 0 || player.Coins > MaxCharacterCoins {
		return fmt.Errorf("runtime player coins are invalid")
	}
	if err := validateProgress("character level", player.CharacterLevel, character.ExperienceToNextCharacterLevel); err != nil {
		return err
	}
	for _, skillID := range content.AllSkillIDs() {
		progress := character.SkillProgress(&player.Stats.Skills, skillID)
		if progress == nil {
			continue
		}
		if err := validateProgress("skill "+string(skillID), *progress, character.ExperienceToNextSkillLevel); err != nil {
			return err
		}
	}
	if !finite(player.RunningDistanceRemainder) || player.RunningDistanceRemainder < 0 || player.RunningDistanceRemainder >= 100 {
		return fmt.Errorf("running distance remainder is invalid")
	}
	if !character.HasLearnedSkill(&player.Stats.Skills, content.SkillIDRunning) && player.RunningDistanceRemainder != 0 {
		return fmt.Errorf("unlearned Running cannot retain distance")
	}
	if err := validateRuntimeItems(registry.Items(), player); err != nil {
		return err
	}
	if err := validateRuntimeMagic(player.Magic); err != nil {
		return err
	}

	seenQuests := make(map[string]struct{}, len(player.Quests))
	for _, progress := range player.Quests {
		if _, duplicate := seenQuests[progress.QuestID]; duplicate {
			return fmt.Errorf("duplicate runtime quest %q", progress.QuestID)
		}
		seenQuests[progress.QuestID] = struct{}{}
		definition, ok := registry.Quests().Get(progress.QuestID)
		if !ok {
			return fmt.Errorf("unknown runtime quest %q", progress.QuestID)
		}
		if err := questflow.ValidateProgressSnapshot(definition, progress); err != nil {
			return err
		}
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func validateProgress(label string, progress character.Progress, threshold func(int) int) error {
	if progress.Level < 1 ||
		progress.ExperienceToNext != threshold(progress.Level) ||
		progress.CurrentExperience < 0 ||
		progress.CurrentExperience >= progress.ExperienceToNext {
		return fmt.Errorf("%s progress is invalid", label)
	}
	return nil
}

func validateRuntimeItems(items *content.ItemRegistry, player *RuntimePlayer) error {
	seenInventory := make(map[string]struct{}, len(player.Inventory))
	for _, item := range player.Inventory {
		itemID := strings.TrimSpace(item.ItemID)
		instanceID := strings.TrimSpace(item.InstanceID)
		if instanceID == "" || instanceID != item.InstanceID ||
			itemID == "" || itemID != item.ItemID ||
			item.Quantity <= 0 || item.Quantity > character.MaxInventoryItemQuantity {
			return fmt.Errorf("runtime inventory row is invalid")
		}
		if _, ok := items.Get(itemID); !ok {
			return fmt.Errorf("runtime inventory references unknown item %q", itemID)
		}
		if _, duplicate := seenInventory[itemID]; duplicate {
			return fmt.Errorf("runtime inventory contains duplicate item %q", itemID)
		}
		seenInventory[itemID] = struct{}{}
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
			return fmt.Errorf("runtime equipment slot %q is invalid", slot)
		}
	}
	return nil
}

func validateRuntimeMagic(state magic.CharacterMagicState) error {
	owned := make(map[magic.MarkID]struct{}, len(state.OwnedElements))
	for _, mark := range state.OwnedElements {
		if !magic.IsElementalCrystalMark(mark.ElementMarkID) || mark.AcquiredAtUnix < 0 {
			return fmt.Errorf("runtime elemental mark is invalid")
		}
		if _, duplicate := owned[mark.ElementMarkID]; duplicate {
			return fmt.Errorf("runtime elemental mark is duplicated")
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
			return fmt.Errorf("runtime magic path is invalid")
		}
		if _, ok := owned[path.ElementMarkID]; !ok {
			return fmt.Errorf("runtime magic path references an unowned element")
		}
		if _, duplicate := paths[key]; duplicate {
			return fmt.Errorf("runtime magic path is duplicated")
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
			return fmt.Errorf("runtime learned magic mark is invalid")
		}
		if _, duplicate := learned[key]; duplicate {
			return fmt.Errorf("runtime learned magic mark is duplicated")
		}
		learned[key] = struct{}{}
	}
	return nil
}
