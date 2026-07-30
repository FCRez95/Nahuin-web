package content

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestItemRegistryAcceptsKindsSortsAndDeepCopies(t *testing.T) {
	equipment := validEquipmentItem("z_equipment", EquipmentTypeWeapon, EquipmentSlotMainHand)
	consumable := ItemDefinition{
		ItemID:      "m_consumable",
		Name:        "Consumable",
		Description: "Restores health.",
		ItemKind:    ItemKindConsumable,
		Consumable:  &ConsumableDefinition{HealthRestoreAmount: 10},
	}
	ingredient := ItemDefinition{
		ItemID:      "a_ingredient",
		Name:        "Ingredient",
		Description: "Useful for future recipes.",
		ItemKind:    ItemKindIngredient,
	}

	inputs := []ItemDefinition{equipment, consumable, ingredient}
	registry, err := NewItemRegistry(inputs)
	if err != nil {
		t.Fatal(err)
	}
	if got := itemIDs(registry.All()); !reflect.DeepEqual(got, []string{"a_ingredient", "m_consumable", "z_equipment"}) {
		t.Fatalf("item order = %v", got)
	}
	for _, item := range []ItemDefinition{consumable, ingredient} {
		if item.CanEquipIn(EquipmentSlotMainHand) || item.IsWeapon() || item.IsShield() {
			t.Fatalf("non-equipment item behaved as equipment: %+v", item)
		}
	}

	inputs[0].Equipment.EquipmentType = EquipmentTypeShield
	inputs[0].Equipment.AllowedSlots[0] = EquipmentSlotOffHand
	inputs[1].Consumable.HealthRestoreAmount = 99
	gotEquipment, _ := registry.Get("z_equipment")
	gotConsumable, _ := registry.Get("m_consumable")
	if gotEquipment.Equipment.EquipmentType != EquipmentTypeWeapon ||
		gotEquipment.Equipment.AllowedSlots[0] != EquipmentSlotMainHand ||
		gotConsumable.Consumable.HealthRestoreAmount != 10 {
		t.Fatalf("registry retained caller state: equipment=%+v consumable=%+v", gotEquipment, gotConsumable)
	}

	gotEquipment.Equipment.EquipmentType = EquipmentTypeShield
	gotEquipment.Equipment.AllowedSlots[0] = EquipmentSlotOffHand
	gotConsumable.Consumable.HealthRestoreAmount = 88
	all := registry.All()
	all[2].Equipment.AllowedSlots[0] = EquipmentSlotHead
	againEquipment, _ := registry.Get("z_equipment")
	againConsumable, _ := registry.Get("m_consumable")
	if againEquipment.Equipment.EquipmentType != EquipmentTypeWeapon ||
		againEquipment.Equipment.AllowedSlots[0] != EquipmentSlotMainHand ||
		againConsumable.Consumable.HealthRestoreAmount != 10 {
		t.Fatalf("lookup leaked registry state: equipment=%+v consumable=%+v", againEquipment, againConsumable)
	}

	var nilRegistry *ItemRegistry
	if _, ok := nilRegistry.Get("anything"); ok {
		t.Fatal("nil registry lookup succeeded")
	}
	if got := nilRegistry.All(); got == nil || len(got) != 0 {
		t.Fatalf("nil registry All = %#v", got)
	}
	if got := nilRegistry.GetEquippedItemDefinitions(PlayerEquipment{MainHand: "anything"}); got == nil || len(got) != 0 {
		t.Fatalf("nil registry equipped items = %#v", got)
	}
	if nilRegistry.HasShieldEquipped(PlayerEquipment{OffHand: "anything"}) {
		t.Fatal("nil registry reported a shield")
	}
	if _, ok := nilRegistry.GetMainHandWeapon(PlayerEquipment{MainHand: "anything"}); ok {
		t.Fatal("nil registry reported a weapon")
	}
	if _, ok := nilRegistry.GetOffHandWeapon(PlayerEquipment{OffHand: "anything"}); ok {
		t.Fatal("nil registry reported an off-hand weapon")
	}
	if got := nilRegistry.CalculateEquipmentStatBonuses(PlayerEquipment{MainHand: "anything"}); got != (EquipmentStatBonuses{}) {
		t.Fatalf("nil registry bonuses = %+v", got)
	}
}

func TestItemRegistryRejectsInvalidKindsAndCommonFields(t *testing.T) {
	valid := validEquipmentItem("item", EquipmentTypeHelmet, EquipmentSlotHead)
	tests := map[string]func(*ItemDefinition){
		"blank ID":          func(value *ItemDefinition) { value.ItemID = "" },
		"untrimmed ID":      func(value *ItemDefinition) { value.ItemID = " item " },
		"oversized ID":      func(value *ItemDefinition) { value.ItemID = strings.Repeat("i", maxShortContentBytes+1) },
		"blank name":        func(value *ItemDefinition) { value.Name = "" },
		"untrimmed name":    func(value *ItemDefinition) { value.Name = " Item " },
		"oversized name":    func(value *ItemDefinition) { value.Name = strings.Repeat("n", maxShortContentBytes+1) },
		"blank description": func(value *ItemDefinition) { value.Description = "" },
		"untrimmed description": func(value *ItemDefinition) {
			value.Description = " Description. "
		},
		"oversized description": func(value *ItemDefinition) {
			value.Description = strings.Repeat("d", maxDialogueTextBytes+1)
		},
		"unknown kind": func(value *ItemDefinition) { value.ItemKind = "food" },
		"equipment missing definition": func(value *ItemDefinition) {
			value.Equipment = nil
		},
		"equipment with consumable": func(value *ItemDefinition) {
			value.Consumable = &ConsumableDefinition{HealthRestoreAmount: 1}
		},
		"consumable missing definition": func(value *ItemDefinition) {
			value.ItemKind, value.Equipment, value.Consumable = ItemKindConsumable, nil, nil
		},
		"consumable with equipment": func(value *ItemDefinition) {
			value.ItemKind = ItemKindConsumable
			value.Consumable = &ConsumableDefinition{HealthRestoreAmount: 1}
		},
		"ingredient with equipment": func(value *ItemDefinition) {
			value.ItemKind = ItemKindIngredient
		},
		"ingredient with consumable": func(value *ItemDefinition) {
			value.ItemKind = ItemKindIngredient
			value.Equipment = nil
			value.Consumable = &ConsumableDefinition{HealthRestoreAmount: 1}
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			value := copyItemDefinition(valid)
			mutate(&value)
			if _, err := NewItemRegistry([]ItemDefinition{value}); err == nil {
				t.Fatal("expected construction to fail")
			}
		})
	}

	if _, err := NewItemRegistry([]ItemDefinition{valid, valid}); err == nil {
		t.Fatal("duplicate item IDs must fail")
	}
	for _, amount := range []int{0, -1} {
		_, err := NewItemRegistry([]ItemDefinition{{
			ItemID:      "consumable",
			Name:        "Consumable",
			Description: "Restores health.",
			ItemKind:    ItemKindConsumable,
			Consumable:  &ConsumableDefinition{HealthRestoreAmount: amount},
		}})
		if err == nil {
			t.Fatalf("health restore amount %d must fail", amount)
		}
	}
}

func TestItemRegistryValidatesExactEquipmentRules(t *testing.T) {
	mappings := []struct {
		equipmentType EquipmentType
		slot          EquipmentSlot
	}{
		{EquipmentTypeHelmet, EquipmentSlotHead},
		{EquipmentTypeChest, EquipmentSlotChest},
		{EquipmentTypeLegs, EquipmentSlotLegs},
		{EquipmentTypeBoots, EquipmentSlotFeet},
		{EquipmentTypeShield, EquipmentSlotOffHand},
	}
	for _, mapping := range mappings {
		item := validEquipmentItem("item_"+string(mapping.equipmentType), mapping.equipmentType, mapping.slot)
		if _, err := NewItemRegistry([]ItemDefinition{item}); err != nil {
			t.Fatalf("%s/%s failed: %v", mapping.equipmentType, mapping.slot, err)
		}

		wrong := copyItemDefinition(item)
		wrong.Equipment.AllowedSlots[0] = EquipmentSlotChest
		if wrong.Equipment.AllowedSlots[0] == mapping.slot {
			wrong.Equipment.AllowedSlots[0] = EquipmentSlotHead
		}
		if _, err := NewItemRegistry([]ItemDefinition{wrong}); err == nil {
			t.Fatalf("%s accepted wrong slot %s", mapping.equipmentType, wrong.Equipment.AllowedSlots[0])
		}

		extra := copyItemDefinition(item)
		extra.Equipment.AllowedSlots = append(extra.Equipment.AllowedSlots, EquipmentSlotOffHand)
		if _, err := NewItemRegistry([]ItemDefinition{extra}); err == nil {
			t.Fatalf("%s accepted an extra slot", mapping.equipmentType)
		}
	}

	valid := validEquipmentItem("item", EquipmentTypeWeapon, EquipmentSlotMainHand)
	for name, slots := range map[string][]EquipmentSlot{
		"main only": {EquipmentSlotMainHand},
		"off only":  {EquipmentSlotOffHand},
		"both hands": {
			EquipmentSlotMainHand,
			EquipmentSlotOffHand,
		},
	} {
		t.Run("weapon "+name, func(t *testing.T) {
			item := copyItemDefinition(valid)
			item.Equipment.AllowedSlots = append([]EquipmentSlot(nil), slots...)
			if _, err := NewItemRegistry([]ItemDefinition{item}); err != nil {
				t.Fatalf("valid weapon slots %v failed: %v", slots, err)
			}
		})
	}
	tests := map[string]func(*EquipmentDefinition){
		"unknown type":     func(value *EquipmentDefinition) { value.EquipmentType = "ring" },
		"zero level":       func(value *EquipmentDefinition) { value.RequiredLevel = 0 },
		"negative attack":  func(value *EquipmentDefinition) { value.AttackPowerBonus = -1 },
		"negative defense": func(value *EquipmentDefinition) { value.DefenseBonus = -1 },
		"NaN interval":     func(value *EquipmentDefinition) { value.AttackInterval = math.NaN() },
		"infinite range":   func(value *EquipmentDefinition) { value.AttackRange = math.Inf(1) },
		"zero interval":    func(value *EquipmentDefinition) { value.AttackInterval = 0 },
		"zero range":       func(value *EquipmentDefinition) { value.AttackRange = 0 },
		"magic weapon":     func(value *EquipmentDefinition) { value.WeaponSkillType = WeaponSkillMagic },
		"unarmed weapon":   func(value *EquipmentDefinition) { value.WeaponSkillType = WeaponSkillUnarmedCombat },
		"none weapon":      func(value *EquipmentDefinition) { value.WeaponSkillType = WeaponSkillNone },
		"negative skill":   func(value *EquipmentDefinition) { value.SkillBonuses.Shield = -1 },
		"blank slots":      func(value *EquipmentDefinition) { value.AllowedSlots = nil },
		"unknown slot":     func(value *EquipmentDefinition) { value.AllowedSlots[0] = "ring" },
		"armor slot":       func(value *EquipmentDefinition) { value.AllowedSlots[0] = EquipmentSlotHead },
		"duplicate slots": func(value *EquipmentDefinition) {
			value.AllowedSlots = []EquipmentSlot{EquipmentSlotMainHand, EquipmentSlotMainHand}
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			item := copyItemDefinition(valid)
			mutate(item.Equipment)
			if _, err := NewItemRegistry([]ItemDefinition{item}); err == nil {
				t.Fatal("expected construction to fail")
			}
		})
	}

	nonWeapon := validEquipmentItem("helmet", EquipmentTypeHelmet, EquipmentSlotHead)
	for name, mutate := range map[string]func(*EquipmentDefinition){
		"attack interval": func(value *EquipmentDefinition) { value.AttackInterval = 1 },
		"attack range":    func(value *EquipmentDefinition) { value.AttackRange = 1 },
		"weapon skill":    func(value *EquipmentDefinition) { value.WeaponSkillType = WeaponSkillAxeFighting },
	} {
		t.Run("non-weapon "+name, func(t *testing.T) {
			item := copyItemDefinition(nonWeapon)
			mutate(item.Equipment)
			if _, err := NewItemRegistry([]ItemDefinition{item}); err == nil {
				t.Fatal("expected construction to fail")
			}
		})
	}
}

func TestDefaultItemCatalogIsCanonicalAndRegistryBacked(t *testing.T) {
	registry, err := NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}

	wantIDs := []string{
		"battle_axe",
		"cloth_boots",
		"cloth_hood",
		"cloth_pants",
		"cloth_tunic",
		"dual_coin",
		"redvein_root",
		"training_axe",
		"training_club",
		"training_spear",
		"training_sword",
		"weak_health_potion",
		"wooden_shield",
	}
	if got := itemIDs(registry.Items().All()); !reflect.DeepEqual(got, wantIDs) {
		t.Fatalf("default item IDs = %v, want %v", got, wantIDs)
	}

	want := map[string]struct {
		name        string
		description string
		equipment   EquipmentDefinition
	}{
		"cloth_hood": {
			name:        "Cloth Hood",
			description: "A simple cloth hood that offers modest protection to a new adventurer.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeHelmet, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotHead}, DefenseBonus: 1,
			},
		},
		"cloth_tunic": {
			name:        "Cloth Tunic",
			description: "A plain cloth tunic that cushions the wearer against light blows.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeChest, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotChest}, DefenseBonus: 2,
			},
		},
		"cloth_pants": {
			name:        "Cloth Pants",
			description: "Sturdy cloth pants made for the first steps of an adventurer.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeLegs, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotLegs}, DefenseBonus: 1,
			},
		},
		"cloth_boots": {
			name:        "Cloth Boots",
			description: "Simple cloth boots that protect the feet without hindering movement.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeBoots, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotFeet}, DefenseBonus: 1,
			},
		},
		"training_sword": {
			name:        "Training Sword",
			description: "A balanced practice sword made for learning the fundamentals of sword fighting.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeWeapon, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{
					EquipmentSlotMainHand,
					EquipmentSlotOffHand,
				},
				AttackPowerBonus: 5,
				AttackInterval:   2.5, AttackRange: 1, WeaponSkillType: WeaponSkillSwordFighting,
			},
		},
		"training_axe": {
			name:        "Training Axe",
			description: "A blunt-edged practice axe made for learning the fundamentals of axe fighting.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeWeapon, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotMainHand}, AttackPowerBonus: 6,
				AttackInterval: 2.7, AttackRange: 1, WeaponSkillType: WeaponSkillAxeFighting,
			},
		},
		"battle_axe": {
			name:        "Battle Axe",
			description: "A heavy battle axe built to deliver powerful chopping blows.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeWeapon, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotMainHand}, AttackPowerBonus: 10,
				AttackInterval: 2.6, AttackRange: 1, WeaponSkillType: WeaponSkillAxeFighting,
			},
		},
		"training_club": {
			name:        "Training Club",
			description: "A weighted practice club made for learning the fundamentals of club fighting.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeWeapon, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotMainHand}, AttackPowerBonus: 7,
				AttackInterval: 3, AttackRange: 1, WeaponSkillType: WeaponSkillClubFighting,
			},
		},
		"training_spear": {
			name:        "Training Spear",
			description: "A long practice spear made for learning to strike from a distance.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeWeapon, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotMainHand}, AttackPowerBonus: 8,
				AttackInterval: 3.5, AttackRange: 3, WeaponSkillType: WeaponSkillDistanceFighting,
			},
		},
		"wooden_shield": {
			name:        "Wooden Shield",
			description: "A basic wooden shield that helps its bearer turn aside incoming attacks.",
			equipment: EquipmentDefinition{
				EquipmentType: EquipmentTypeShield, RequiredLevel: 1,
				AllowedSlots: []EquipmentSlot{EquipmentSlotOffHand}, DefenseBonus: 3,
				SkillBonuses: SkillBonuses{Shield: 1},
			},
		},
	}

	if weapon, ok := registry.Items().GetOffHandWeapon(PlayerEquipment{OffHand: "training_sword"}); !ok ||
		weapon.ItemID != "training_sword" {
		t.Fatalf("Training Sword did not resolve as off-hand weapon: %+v ok=%v", weapon, ok)
	}
	for name, equipment := range map[string]PlayerEquipment{
		"empty":   {},
		"shield":  {OffHand: "wooden_shield"},
		"unknown": {OffHand: "missing"},
	} {
		if weapon, ok := registry.Items().GetOffHandWeapon(equipment); ok {
			t.Fatalf("%s resolved as off-hand weapon: %+v", name, weapon)
		}
	}
	for _, item := range registry.Items().All() {
		expected, isEquipment := want[item.ItemID]
		if isEquipment {
			if item.ItemKind != ItemKindEquipment || item.Equipment == nil || item.Consumable != nil ||
				item.Name != expected.name || item.Description != expected.description ||
				!reflect.DeepEqual(*item.Equipment, expected.equipment) {
				t.Fatalf("unexpected production equipment %q: %+v", item.ItemID, item)
			}
			continue
		}
		switch item.ItemID {
		case "weak_health_potion":
			if item.Name != "Weak Health Potion" ||
				item.Description != "A small vial of crimson tonic that restores a modest amount of life." ||
				item.ItemKind != ItemKindConsumable ||
				item.Equipment != nil ||
				item.Consumable == nil ||
				item.Consumable.HealthRestoreAmount != 25 {
				t.Fatalf("unexpected production consumable: %+v", item)
			}
		case "redvein_root":
			if item.Name != "Redvein Root" ||
				item.Description != "A tough root threaded with crimson veins and valued for alchemical study." ||
				item.ItemKind != ItemKindIngredient ||
				item.Equipment != nil ||
				item.Consumable != nil {
				t.Fatalf("unexpected production ingredient: %+v", item)
			}
		case ItemIDDualCoin:
			if item.Name != "Dual Coin" ||
				item.Description != "Mysterious coin" ||
				item.ItemKind != ItemKindIngredient ||
				item.Equipment != nil ||
				item.Consumable != nil {
				t.Fatalf("unexpected Dual Coin definition: %+v", item)
			}
		default:
			t.Fatalf("unexpected production item %q: %+v", item.ItemID, item)
		}
	}

	for _, itemID := range []string{
		registry.Items().GetEquippedItemDefinitions(NewStarterEquipment())[0].ItemID,
		NewStarterEquipment().Head,
		NewStarterEquipment().Chest,
		NewStarterEquipment().Legs,
		NewStarterEquipment().Feet,
		NewStarterEquipment().MainHand,
		NewStarterEquipment().OffHand,
	} {
		item, ok := registry.Items().Get(itemID)
		if !ok || item.ItemKind != ItemKindEquipment || item.Equipment == nil {
			t.Fatalf("starter item %q did not resolve to equipment", itemID)
		}
	}
	for _, quest := range registry.Quests().All() {
		for _, itemID := range quest.AcceptanceItemIDs {
			item, ok := registry.Items().Get(itemID)
			if !ok || item.ItemKind != ItemKindEquipment {
				t.Fatalf("quest %q item %q did not resolve to equipment", quest.QuestID, itemID)
			}
		}
	}
	merchant, _ := registry.Merchants().Get(MerchantIDRookGuardShopKeeper)
	for _, entry := range merchant.Items {
		item, ok := registry.Items().Get(entry.ItemID)
		if !ok {
			t.Fatalf("merchant item %q did not resolve", entry.ItemID)
		}
		if entry.ItemID == "weak_health_potion" {
			if item.ItemKind != ItemKindConsumable {
				t.Fatalf("merchant potion resolved to %q", item.ItemKind)
			}
		} else if item.ItemKind != ItemKindEquipment {
			t.Fatalf("merchant item %q did not resolve to equipment", entry.ItemID)
		}
	}
	for monsterType, table := range MonsterLootTables {
		for _, entry := range table {
			item, ok := registry.Items().Get(entry.ItemID)
			if !ok {
				t.Fatalf("monster %q item %q did not resolve", monsterType, entry.ItemID)
			}
			if entry.ItemID == "redvein_root" {
				if monsterType != "wolf" || item.ItemKind != ItemKindIngredient {
					t.Fatalf("root loot resolved incorrectly: monster=%q item=%+v", monsterType, item)
				}
			} else if item.ItemKind != ItemKindEquipment {
				t.Fatalf("monster %q item %q did not resolve to equipment", monsterType, entry.ItemID)
			}
		}
	}
	if len(MonsterLootTables["slime"]) != 2 {
		t.Fatalf("slime loot changed: %+v", MonsterLootTables["slime"])
	}
	wolfLoot := MonsterLootTables["wolf"]
	if len(wolfLoot) != 3 {
		t.Fatalf("wolf loot count = %d, want 3", len(wolfLoot))
	}
	rootLoot := wolfLoot[2]
	if rootLoot.ItemID != "redvein_root" || rootLoot.DropChance != 0.25 ||
		rootLoot.MinQuantity != 1 || rootLoot.MaxQuantity != 1 {
		t.Fatalf("unexpected root loot entry: %+v", rootLoot)
	}
}

func TestAggregateRegistryOwnsItemCrossReferences(t *testing.T) {
	standaloneQuest := validQuest("quest", "giver")
	standaloneQuest.AcceptanceItemIDs = []string{"missing"}
	if _, err := NewQuestRegistry([]QuestDefinition{standaloneQuest}); err != nil {
		t.Fatalf("standalone quest registry consulted item content: %v", err)
	}
	standaloneMerchant := validMerchant("merchant")
	standaloneMerchant.Items[0].ItemID = "missing"
	if _, err := NewMerchantRegistry([]MerchantDefinition{standaloneMerchant}); err != nil {
		t.Fatalf("standalone merchant registry consulted item content: %v", err)
	}

	definitions := defaultContentDefinitions()
	for index := range definitions.quests {
		if len(definitions.quests[index].AcceptanceItemIDs) > 0 {
			definitions.quests[index].AcceptanceItemIDs[0] = "missing"
			break
		}
	}
	if _, err := registryFromDefinitions(definitions); err == nil ||
		!strings.Contains(err.Error(), "references missing acceptance item") {
		t.Fatalf("missing quest item error = %v", err)
	}

	definitions = defaultContentDefinitions()
	definitions.merchants[0].Items[0].ItemID = "missing"
	if _, err := registryFromDefinitions(definitions); err == nil ||
		!strings.Contains(err.Error(), "merchant") || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("missing merchant item error = %v", err)
	}
}

func TestMonsterLootTableValidation(t *testing.T) {
	items, err := NewItemRegistry(itemContent().items)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateMonsterLootTables(MonsterLootTables, items); err != nil {
		t.Fatalf("default loot failed validation: %v", err)
	}

	tests := map[string]map[string][]LootTableEntry{
		"unknown monster": {"dragon": {{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 1, MaxQuantity: 1}}},
		"unknown item":    {"slime": {{ItemID: "missing", DropChance: 1, MinQuantity: 1, MaxQuantity: 1}}},
		"duplicate item": {"slime": {
			{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 1, MaxQuantity: 1},
			{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 1, MaxQuantity: 1},
		}},
		"zero chance":  {"slime": {{ItemID: "cloth_hood", DropChance: 0, MinQuantity: 1, MaxQuantity: 1}}},
		"large chance": {"slime": {{ItemID: "cloth_hood", DropChance: 1.1, MinQuantity: 1, MaxQuantity: 1}}},
		"NaN chance":   {"slime": {{ItemID: "cloth_hood", DropChance: math.NaN(), MinQuantity: 1, MaxQuantity: 1}}},
		"zero minimum": {"slime": {{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 0, MaxQuantity: 1}}},
		"maximum below minimum": {
			"slime": {{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 2, MaxQuantity: 1}},
		},
	}
	for name, tables := range tests {
		t.Run(name, func(t *testing.T) {
			if err := validateMonsterLootTables(tables, items); err == nil {
				t.Fatal("expected validation to fail")
			}
		})
	}
}

func TestIndependentRegistriesDoNotShareSameIDDefinitions(t *testing.T) {
	firstDefinition := validEquipmentItem("shared", EquipmentTypeHelmet, EquipmentSlotHead)
	firstDefinition.Name = "First"
	secondDefinition := copyItemDefinition(firstDefinition)
	secondDefinition.Name = "Second"

	first, err := NewRegistry([]ItemDefinition{firstDefinition}, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewRegistry([]ItemDefinition{secondDefinition}, nil, nil, nil, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	firstItem, _ := first.Items().Get("shared")
	secondItem, _ := second.Items().Get("shared")
	if firstItem.Name != "First" || secondItem.Name != "Second" {
		t.Fatalf("independent registries crossed definitions: first=%+v second=%+v", firstItem, secondItem)
	}
}

func validEquipmentItem(itemID string, equipmentType EquipmentType, slot EquipmentSlot) ItemDefinition {
	equipment := EquipmentDefinition{
		EquipmentType: equipmentType,
		RequiredLevel: 1,
		AllowedSlots:  []EquipmentSlot{slot},
	}
	if equipmentType == EquipmentTypeWeapon {
		equipment.AttackPowerBonus = 1
		equipment.AttackInterval = 2
		equipment.AttackRange = 1
		equipment.WeaponSkillType = WeaponSkillAxeFighting
	}
	return ItemDefinition{
		ItemID:      itemID,
		Name:        "Item",
		Description: "Item description.",
		ItemKind:    ItemKindEquipment,
		Equipment:   &equipment,
	}
}

func defaultContentDefinitions() contentDefinitions {
	return mergeContentDefinitions(
		itemContent(),
		gatewayCrystalContent(),
		informationContent(),
		instructorContent(),
		actionContent(),
		merchantContent(),
	)
}

func registryFromDefinitions(definitions contentDefinitions) (*Registry, error) {
	return NewRegistry(
		definitions.items,
		definitions.quests,
		definitions.npcs,
		definitions.dialogues,
		definitions.dialogueSets,
		definitions.dialogueGroups,
		definitions.informationDialogues,
		definitions.actionDialogues,
		definitions.merchants,
	)
}
