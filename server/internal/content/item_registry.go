package content

var ItemRegistry = map[string]ItemDefinition{
	"cloth_hood": {
		ItemID:        "cloth_hood",
		Name:          "Cloth Hood",
		ItemType:      ItemTypeHelmet,
		RequiredLevel: 1,
		AllowedSlots:  []EquipmentSlot{EquipmentSlotHead},
		DefenseBonus:  1,
	},

	"cloth_tunic": {
		ItemID:        "cloth_tunic",
		Name:          "Cloth Tunic",
		ItemType:      ItemTypeChest,
		RequiredLevel: 1,
		AllowedSlots:  []EquipmentSlot{EquipmentSlotChest},
		DefenseBonus:  2,
	},

	"cloth_pants": {
		ItemID:        "cloth_pants",
		Name:          "Cloth Pants",
		ItemType:      ItemTypeLegs,
		RequiredLevel: 1,
		AllowedSlots:  []EquipmentSlot{EquipmentSlotLegs},
		DefenseBonus:  1,
	},

	"cloth_boots": {
		ItemID:        "cloth_boots",
		Name:          "Cloth Boots",
		ItemType:      ItemTypeBoots,
		RequiredLevel: 1,
		AllowedSlots:  []EquipmentSlot{EquipmentSlotFeet},
		DefenseBonus:  1,
	},

	"training_sword": {
		ItemID:           "training_sword",
		Name:             "Training Sword",
		ItemType:         ItemTypeWeapon,
		RequiredLevel:    1,
		AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
		AttackPowerBonus: 5,
		AttackInterval:   2.5,
		AttackRange:      1,
		WeaponSkillType:  WeaponSkillSwordFighting,
	},

	"training_axe": {
		ItemID:           "training_axe",
		Name:             "Training Axe",
		ItemType:         ItemTypeWeapon,
		RequiredLevel:    1,
		AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
		AttackPowerBonus: 6,
		AttackInterval:   2.7,
		AttackRange:      1,
		WeaponSkillType:  WeaponSkillAxeFighting,
	},

	"battle_axe": {
		ItemID:           "battle_axe",
		Name:             "Battle Axe",
		ItemType:         ItemTypeWeapon,
		RequiredLevel:    1,
		AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
		AttackPowerBonus: 10,
		AttackInterval:   2.6,
		AttackRange:      1,
		WeaponSkillType:  WeaponSkillAxeFighting,
	},

	"training_club": {
		ItemID:           "training_club",
		Name:             "Training Club",
		ItemType:         ItemTypeWeapon,
		RequiredLevel:    1,
		AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
		AttackPowerBonus: 7,
		AttackInterval:   3,
		AttackRange:      1,
		WeaponSkillType:  WeaponSkillClubFighting,
	},

	"training_spear": {
		ItemID:           "training_spear",
		Name:             "Training Spear",
		ItemType:         ItemTypeWeapon,
		RequiredLevel:    1,
		AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
		AttackPowerBonus: 8,
		AttackInterval:   3.5,
		AttackRange:      3,
		WeaponSkillType:  WeaponSkillDistanceFighting,
	},

	"wooden_shield": {
		ItemID:        "wooden_shield",
		Name:          "Wooden Shield",
		ItemType:      ItemTypeShield,
		RequiredLevel: 1,
		AllowedSlots:  []EquipmentSlot{EquipmentSlotOffHand},
		DefenseBonus:  3,
		SkillBonuses: SkillBonuses{
			Shield: 1,
		},
	},
}

func GetItemDefinition(itemID string) (ItemDefinition, bool) {
	item, ok := ItemRegistry[itemID]
	return item, ok
}

func GetEquippedItemDefinitions(equipment PlayerEquipment) []ItemDefinition {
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

		item, ok := GetItemDefinition(itemID)
		if !ok {
			continue
		}

		items = append(items, item)
	}

	return items
}

func HasShieldEquipped(equipment PlayerEquipment) bool {
	if equipment.OffHand == "" {
		return false
	}

	item, ok := GetItemDefinition(equipment.OffHand)
	if !ok {
		return false
	}

	return item.IsShield()
}

func GetMainHandWeapon(equipment PlayerEquipment) (ItemDefinition, bool) {
	if equipment.MainHand == "" {
		return ItemDefinition{}, false
	}

	item, ok := GetItemDefinition(equipment.MainHand)
	if !ok || !item.IsWeapon() {
		return ItemDefinition{}, false
	}

	return item, true
}

func CalculateEquipmentStatBonuses(equipment PlayerEquipment) EquipmentStatBonuses {
	equippedItems := GetEquippedItemDefinitions(equipment)

	bonuses := EquipmentStatBonuses{}

	for _, item := range equippedItems {
		bonuses.AttackPowerBonus += item.AttackPowerBonus
		bonuses.DefenseBonus += item.DefenseBonus
		bonuses.SkillBonuses = bonuses.SkillBonuses.Add(item.SkillBonuses)
	}

	return bonuses
}
