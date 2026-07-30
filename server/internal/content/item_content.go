package content

func itemContent() contentDefinitions {
	return contentDefinitions{
		items: []ItemDefinition{
			equipmentItem(
				"cloth_hood",
				"Cloth Hood",
				"A simple cloth hood that offers modest protection to a new adventurer.",
				EquipmentDefinition{
					EquipmentType: EquipmentTypeHelmet,
					RequiredLevel: 1,
					AllowedSlots:  []EquipmentSlot{EquipmentSlotHead},
					DefenseBonus:  1,
				},
			),
			equipmentItem(
				"cloth_tunic",
				"Cloth Tunic",
				"A plain cloth tunic that cushions the wearer against light blows.",
				EquipmentDefinition{
					EquipmentType: EquipmentTypeChest,
					RequiredLevel: 1,
					AllowedSlots:  []EquipmentSlot{EquipmentSlotChest},
					DefenseBonus:  2,
				},
			),
			equipmentItem(
				"cloth_pants",
				"Cloth Pants",
				"Sturdy cloth pants made for the first steps of an adventurer.",
				EquipmentDefinition{
					EquipmentType: EquipmentTypeLegs,
					RequiredLevel: 1,
					AllowedSlots:  []EquipmentSlot{EquipmentSlotLegs},
					DefenseBonus:  1,
				},
			),
			equipmentItem(
				"cloth_boots",
				"Cloth Boots",
				"Simple cloth boots that protect the feet without hindering movement.",
				EquipmentDefinition{
					EquipmentType: EquipmentTypeBoots,
					RequiredLevel: 1,
					AllowedSlots:  []EquipmentSlot{EquipmentSlotFeet},
					DefenseBonus:  1,
				},
			),
			equipmentItem(
				"training_sword",
				"Training Sword",
				"A balanced practice sword made for learning the fundamentals of sword fighting.",
				EquipmentDefinition{
					EquipmentType: EquipmentTypeWeapon,
					RequiredLevel: 1,
					AllowedSlots: []EquipmentSlot{
						EquipmentSlotMainHand,
						EquipmentSlotOffHand,
					},
					AttackPowerBonus: 5,
					AttackInterval:   2.5,
					AttackRange:      1,
					WeaponSkillType:  WeaponSkillSwordFighting,
				},
			),
			equipmentItem(
				"training_axe",
				"Training Axe",
				"A blunt-edged practice axe made for learning the fundamentals of axe fighting.",
				EquipmentDefinition{
					EquipmentType:    EquipmentTypeWeapon,
					RequiredLevel:    1,
					AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
					AttackPowerBonus: 6,
					AttackInterval:   2.7,
					AttackRange:      1,
					WeaponSkillType:  WeaponSkillAxeFighting,
				},
			),
			equipmentItem(
				"battle_axe",
				"Battle Axe",
				"A heavy battle axe built to deliver powerful chopping blows.",
				EquipmentDefinition{
					EquipmentType:    EquipmentTypeWeapon,
					RequiredLevel:    1,
					AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
					AttackPowerBonus: 10,
					AttackInterval:   2.6,
					AttackRange:      1,
					WeaponSkillType:  WeaponSkillAxeFighting,
				},
			),
			equipmentItem(
				"training_club",
				"Training Club",
				"A weighted practice club made for learning the fundamentals of club fighting.",
				EquipmentDefinition{
					EquipmentType:    EquipmentTypeWeapon,
					RequiredLevel:    1,
					AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
					AttackPowerBonus: 7,
					AttackInterval:   3,
					AttackRange:      1,
					WeaponSkillType:  WeaponSkillClubFighting,
				},
			),
			equipmentItem(
				"training_spear",
				"Training Spear",
				"A long practice spear made for learning to strike from a distance.",
				EquipmentDefinition{
					EquipmentType:    EquipmentTypeWeapon,
					RequiredLevel:    1,
					AllowedSlots:     []EquipmentSlot{EquipmentSlotMainHand},
					AttackPowerBonus: 8,
					AttackInterval:   3.5,
					AttackRange:      3,
					WeaponSkillType:  WeaponSkillDistanceFighting,
				},
			),
			equipmentItem(
				"wooden_shield",
				"Wooden Shield",
				"A basic wooden shield that helps its bearer turn aside incoming attacks.",
				EquipmentDefinition{
					EquipmentType: EquipmentTypeShield,
					RequiredLevel: 1,
					AllowedSlots:  []EquipmentSlot{EquipmentSlotOffHand},
					DefenseBonus:  3,
					SkillBonuses: SkillBonuses{
						Shield: 1,
					},
				},
			),
			consumableItem(
				"weak_health_potion",
				"Weak Health Potion",
				"A small vial of crimson tonic that restores a modest amount of life.",
				ConsumableDefinition{HealthRestoreAmount: 25},
			),
			ingredientItem(
				"redvein_root",
				"Redvein Root",
				"A tough root threaded with crimson veins and valued for alchemical study.",
			),
			ingredientItem(
				ItemIDDualCoin,
				"Dual Coin",
				"Mysterious coin",
			),
		},
	}
}

func equipmentItem(
	itemID string,
	name string,
	description string,
	equipment EquipmentDefinition,
) ItemDefinition {
	return ItemDefinition{
		ItemID:      itemID,
		Name:        name,
		Description: description,
		ItemKind:    ItemKindEquipment,
		Equipment:   &equipment,
	}
}

func consumableItem(
	itemID string,
	name string,
	description string,
	consumable ConsumableDefinition,
) ItemDefinition {
	return ItemDefinition{
		ItemID:      itemID,
		Name:        name,
		Description: description,
		ItemKind:    ItemKindConsumable,
		Consumable:  &consumable,
	}
}

func ingredientItem(itemID string, name string, description string) ItemDefinition {
	return ItemDefinition{
		ItemID:      itemID,
		Name:        name,
		Description: description,
		ItemKind:    ItemKindIngredient,
	}
}
