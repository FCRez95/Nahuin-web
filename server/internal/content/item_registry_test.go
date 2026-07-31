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

	definitions := syntheticRegistryDefinitions()
	definitions.Quests[0].AcceptanceItemIDs = []string{"missing"}
	if _, err := NewRegistry(definitions); err == nil ||
		!strings.Contains(err.Error(), "references missing acceptance item") {
		t.Fatalf("missing quest item error = %v", err)
	}

	definitions = syntheticRegistryDefinitions()
	definitions.Merchants[0].Items[0].ItemID = "missing"
	if _, err := NewRegistry(definitions); err == nil ||
		!strings.Contains(err.Error(), "merchant") || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("missing merchant item error = %v", err)
	}
}

func TestMonsterLootTableValidation(t *testing.T) {
	item := validEquipmentItem(
		"cloth_hood",
		EquipmentTypeHelmet,
		EquipmentSlotHead,
	)
	items, err := NewItemRegistry([]ItemDefinition{item})
	if err != nil {
		t.Fatal(err)
	}
	monsters, err := NewMonsterRegistry([]MonsterDefinition{{
		MonsterID: "slime",
		Stats:     validMonsterStats(),
	}})
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string][]MonsterLootTableDefinition{
		"unknown monster": {{MonsterID: "dragon", Entries: []LootTableEntry{{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 1, MaxQuantity: 1}}}},
		"unknown item":    {{MonsterID: "slime", Entries: []LootTableEntry{{ItemID: "missing", DropChance: 1, MinQuantity: 1, MaxQuantity: 1}}}},
		"duplicate item": {{MonsterID: "slime", Entries: []LootTableEntry{
			{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 1, MaxQuantity: 1},
			{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 1, MaxQuantity: 1},
		}}},
		"zero chance":           {{MonsterID: "slime", Entries: []LootTableEntry{{ItemID: "cloth_hood", DropChance: 0, MinQuantity: 1, MaxQuantity: 1}}}},
		"large chance":          {{MonsterID: "slime", Entries: []LootTableEntry{{ItemID: "cloth_hood", DropChance: 1.1, MinQuantity: 1, MaxQuantity: 1}}}},
		"NaN chance":            {{MonsterID: "slime", Entries: []LootTableEntry{{ItemID: "cloth_hood", DropChance: math.NaN(), MinQuantity: 1, MaxQuantity: 1}}}},
		"zero minimum":          {{MonsterID: "slime", Entries: []LootTableEntry{{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 0, MaxQuantity: 1}}}},
		"maximum below minimum": {{MonsterID: "slime", Entries: []LootTableEntry{{ItemID: "cloth_hood", DropChance: 1, MinQuantity: 2, MaxQuantity: 1}}}},
	}
	for name, tables := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewMonsterLootRegistry(tables, monsters, items); err == nil {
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

	first, err := NewRegistry(RegistryDefinitions{
		Items: []ItemDefinition{firstDefinition},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewRegistry(RegistryDefinitions{
		Items: []ItemDefinition{secondDefinition},
	})
	if err != nil {
		t.Fatal(err)
	}

	firstItem, _ := first.Items().Get("shared")
	secondItem, _ := second.Items().Get("shared")
	if firstItem.Name != "First" || secondItem.Name != "Second" {
		t.Fatalf("independent registries crossed definitions: first=%+v second=%+v", firstItem, secondItem)
	}
}

func TestValidateStarterEquipmentRequiresEveryAssignedSlot(t *testing.T) {
	definitions := syntheticRegistryDefinitions().Items
	items, err := NewItemRegistry(definitions)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateStarterEquipment(items); err != nil {
		t.Fatalf("synthetic starter equipment is incompatible: %v", err)
	}

	for index := range definitions {
		if definitions[index].ItemID == "training_axe" {
			definitions[index].Equipment.AllowedSlots =
				[]EquipmentSlot{EquipmentSlotOffHand}
		}
	}
	items, err = NewItemRegistry(definitions)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateStarterEquipment(items); err == nil ||
		!strings.Contains(err.Error(), "main_hand") {
		t.Fatalf("wrong starter slot error = %v", err)
	}

	missing, err := NewItemRegistry([]ItemDefinition{})
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateStarterEquipment(missing); err == nil ||
		!strings.Contains(err.Error(), "missing item") {
		t.Fatalf("missing starter item error = %v", err)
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

func itemIDs(definitions []ItemDefinition) []string {
	ids := make([]string, len(definitions))
	for index, definition := range definitions {
		ids[index] = definition.ItemID
	}
	return ids
}

func validMonsterStats() MonsterStats {
	return MonsterStats{
		MaxHP:          10,
		AttackInterval: 1,
		AttackRange:    1,
		MovementSpeed:  1,
		AggroRange:     1,
		ChaseRange:     1,
	}
}
