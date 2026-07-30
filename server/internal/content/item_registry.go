package content

import (
	"fmt"
	"math"
	"sort"
)

type ItemRegistry struct {
	definitions map[string]ItemDefinition
	itemIDs     []string
}

func NewItemRegistry(definitions []ItemDefinition) (*ItemRegistry, error) {
	registry := &ItemRegistry{
		definitions: make(map[string]ItemDefinition, len(definitions)),
		itemIDs:     make([]string, 0, len(definitions)),
	}

	for _, definition := range definitions {
		if err := validateItemDefinition(definition); err != nil {
			return nil, err
		}
		if _, exists := registry.definitions[definition.ItemID]; exists {
			return nil, fmt.Errorf("duplicate item ID %q", definition.ItemID)
		}

		copied := copyItemDefinition(definition)
		registry.definitions[copied.ItemID] = copied
		registry.itemIDs = append(registry.itemIDs, copied.ItemID)
	}

	sort.Strings(registry.itemIDs)
	return registry, nil
}

func (registry *ItemRegistry) Get(itemID string) (ItemDefinition, bool) {
	if registry == nil {
		return ItemDefinition{}, false
	}
	definition, ok := registry.definitions[itemID]
	if !ok {
		return ItemDefinition{}, false
	}
	return copyItemDefinition(definition), true
}

func (registry *ItemRegistry) All() []ItemDefinition {
	if registry == nil {
		return []ItemDefinition{}
	}

	definitions := make([]ItemDefinition, 0, len(registry.itemIDs))
	for _, itemID := range registry.itemIDs {
		definition, _ := registry.Get(itemID)
		definitions = append(definitions, definition)
	}
	return definitions
}

func (registry *ItemRegistry) GetEquippedItemDefinitions(equipment PlayerEquipment) []ItemDefinition {
	itemIDs := []string{
		equipment.Head,
		equipment.Chest,
		equipment.Legs,
		equipment.Feet,
		equipment.MainHand,
		equipment.OffHand,
	}

	items := make([]ItemDefinition, 0, len(itemIDs))
	for _, itemID := range itemIDs {
		if itemID == "" {
			continue
		}

		item, ok := registry.Get(itemID)
		if !ok || item.ItemKind != ItemKindEquipment || item.Equipment == nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (registry *ItemRegistry) HasShieldEquipped(equipment PlayerEquipment) bool {
	if equipment.OffHand == "" {
		return false
	}

	item, ok := registry.Get(equipment.OffHand)
	return ok && item.IsShield()
}

func (registry *ItemRegistry) GetMainHandWeapon(equipment PlayerEquipment) (ItemDefinition, bool) {
	if equipment.MainHand == "" {
		return ItemDefinition{}, false
	}

	item, ok := registry.Get(equipment.MainHand)
	if !ok || !item.IsWeapon() {
		return ItemDefinition{}, false
	}
	return item, true
}

func (registry *ItemRegistry) GetOffHandWeapon(equipment PlayerEquipment) (ItemDefinition, bool) {
	if equipment.OffHand == "" {
		return ItemDefinition{}, false
	}

	item, ok := registry.Get(equipment.OffHand)
	if !ok || !item.IsWeapon() {
		return ItemDefinition{}, false
	}
	return item, true
}

func (registry *ItemRegistry) CalculateEquipmentStatBonuses(equipment PlayerEquipment) EquipmentStatBonuses {
	bonuses := EquipmentStatBonuses{}
	for _, item := range registry.GetEquippedItemDefinitions(equipment) {
		bonuses.AttackPowerBonus += item.Equipment.AttackPowerBonus
		bonuses.DefenseBonus += item.Equipment.DefenseBonus
		bonuses.SkillBonuses = bonuses.SkillBonuses.Add(item.Equipment.SkillBonuses)
	}
	return bonuses
}

func validateItemDefinition(definition ItemDefinition) error {
	if err := validateIdentifier("item ID", definition.ItemID); err != nil {
		return err
	}
	if err := validateRequiredText("item name", definition.Name, maxShortContentBytes); err != nil {
		return fmt.Errorf("item %q: %w", definition.ItemID, err)
	}
	if err := validateRequiredText("item description", definition.Description, maxDialogueTextBytes); err != nil {
		return fmt.Errorf("item %q: %w", definition.ItemID, err)
	}

	switch definition.ItemKind {
	case ItemKindEquipment:
		if definition.Equipment == nil || definition.Consumable != nil {
			return fmt.Errorf("item %q equipment kind requires only an equipment definition", definition.ItemID)
		}
		if err := validateEquipmentDefinition(*definition.Equipment); err != nil {
			return fmt.Errorf("item %q: %w", definition.ItemID, err)
		}
	case ItemKindConsumable:
		if definition.Equipment != nil || definition.Consumable == nil {
			return fmt.Errorf("item %q consumable kind requires only a consumable definition", definition.ItemID)
		}
		if definition.Consumable.HealthRestoreAmount <= 0 {
			return fmt.Errorf("item %q has non-positive health restore amount", definition.ItemID)
		}
	case ItemKindIngredient:
		if definition.Equipment != nil || definition.Consumable != nil {
			return fmt.Errorf("item %q ingredient kind cannot contain equipment or consumable definitions", definition.ItemID)
		}
	default:
		return fmt.Errorf("item %q has invalid kind %q", definition.ItemID, definition.ItemKind)
	}

	return nil
}

func validateEquipmentDefinition(definition EquipmentDefinition) error {
	expectedSlot, ok := equipmentSlotForType(definition.EquipmentType)
	if !ok {
		return fmt.Errorf("invalid equipment type %q", definition.EquipmentType)
	}
	if definition.RequiredLevel < 1 {
		return fmt.Errorf("equipment has invalid required level %d", definition.RequiredLevel)
	}
	if definition.EquipmentType == EquipmentTypeWeapon {
		if len(definition.AllowedSlots) == 0 {
			return fmt.Errorf("weapon must declare at least one hand slot")
		}
		seenSlots := make(map[EquipmentSlot]struct{}, len(definition.AllowedSlots))
		for _, slot := range definition.AllowedSlots {
			if slot != EquipmentSlotMainHand && slot != EquipmentSlotOffHand {
				return fmt.Errorf("weapon has invalid slot %q", slot)
			}
			if _, duplicate := seenSlots[slot]; duplicate {
				return fmt.Errorf("weapon has duplicate slot %q", slot)
			}
			seenSlots[slot] = struct{}{}
		}
	} else if len(definition.AllowedSlots) != 1 || definition.AllowedSlots[0] != expectedSlot {
		return fmt.Errorf(
			"equipment type %q requires exactly slot %q, got %v",
			definition.EquipmentType,
			expectedSlot,
			definition.AllowedSlots,
		)
	}
	if definition.AttackPowerBonus < 0 || definition.DefenseBonus < 0 {
		return fmt.Errorf("equipment has negative attack or defense bonus")
	}
	if !finiteNonNegative(definition.AttackInterval) || !finiteNonNegative(definition.AttackRange) {
		return fmt.Errorf("equipment has invalid attack interval or range")
	}
	if err := validateSkillBonuses(definition.SkillBonuses); err != nil {
		return err
	}

	if definition.EquipmentType == EquipmentTypeWeapon {
		if definition.AttackInterval <= 0 || definition.AttackRange <= 0 {
			return fmt.Errorf("weapon must have positive attack interval and range")
		}
		if !validEquipmentWeaponSkill(definition.WeaponSkillType) {
			return fmt.Errorf("weapon has invalid weapon skill %q", definition.WeaponSkillType)
		}
		return nil
	}

	if definition.AttackInterval != 0 || definition.AttackRange != 0 {
		return fmt.Errorf("non-weapon equipment must have zero attack interval and range")
	}
	if definition.WeaponSkillType != "" && definition.WeaponSkillType != WeaponSkillNone {
		return fmt.Errorf("non-weapon equipment has invalid weapon skill %q", definition.WeaponSkillType)
	}
	return nil
}

func equipmentSlotForType(equipmentType EquipmentType) (EquipmentSlot, bool) {
	switch equipmentType {
	case EquipmentTypeHelmet:
		return EquipmentSlotHead, true
	case EquipmentTypeChest:
		return EquipmentSlotChest, true
	case EquipmentTypeLegs:
		return EquipmentSlotLegs, true
	case EquipmentTypeBoots:
		return EquipmentSlotFeet, true
	case EquipmentTypeWeapon:
		return EquipmentSlotMainHand, true
	case EquipmentTypeShield:
		return EquipmentSlotOffHand, true
	default:
		return "", false
	}
}

func finiteNonNegative(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}

func validateSkillBonuses(bonuses SkillBonuses) error {
	values := []int{
		bonuses.Running,
		bonuses.Dodging,
		bonuses.Blocking,
		bonuses.UnarmedCombat,
		bonuses.AxeFighting,
		bonuses.SwordFighting,
		bonuses.ClubFighting,
		bonuses.DistanceFighting,
		bonuses.Shield,
		bonuses.Magic,
	}
	for _, value := range values {
		if value < 0 {
			return fmt.Errorf("equipment has negative skill bonus")
		}
	}
	return nil
}

func validEquipmentWeaponSkill(skill WeaponSkillType) bool {
	switch skill {
	case WeaponSkillAxeFighting, WeaponSkillSwordFighting, WeaponSkillClubFighting, WeaponSkillDistanceFighting:
		return true
	default:
		return false
	}
}

func copyItemDefinition(definition ItemDefinition) ItemDefinition {
	copied := definition
	if definition.Equipment != nil {
		equipment := *definition.Equipment
		equipment.AllowedSlots = append([]EquipmentSlot(nil), definition.Equipment.AllowedSlots...)
		copied.Equipment = &equipment
	}
	if definition.Consumable != nil {
		consumable := *definition.Consumable
		copied.Consumable = &consumable
	}
	return copied
}
