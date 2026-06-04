package content

type EquipmentSlot string

const (
	EquipmentSlotHead     EquipmentSlot = "head"
	EquipmentSlotChest    EquipmentSlot = "chest"
	EquipmentSlotLegs     EquipmentSlot = "legs"
	EquipmentSlotFeet     EquipmentSlot = "feet"
	EquipmentSlotMainHand EquipmentSlot = "main_hand"
	EquipmentSlotOffHand  EquipmentSlot = "off_hand"
)

type ItemType string

const (
	ItemTypeHelmet ItemType = "helmet"
	ItemTypeChest  ItemType = "chest"
	ItemTypeLegs   ItemType = "legs"
	ItemTypeBoots  ItemType = "boots"
	ItemTypeWeapon ItemType = "weapon"
	ItemTypeShield ItemType = "shield"
)

type WeaponSkillType string

const (
	WeaponSkillNone             WeaponSkillType = "none"
	WeaponSkillUnarmedCombat    WeaponSkillType = "unarmed_combat"
	WeaponSkillAxeFighting      WeaponSkillType = "axe_fighting"
	WeaponSkillSwordFighting    WeaponSkillType = "sword_fighting"
	WeaponSkillClubFighting     WeaponSkillType = "club_fighting"
	WeaponSkillDistanceFighting WeaponSkillType = "distance_fighting"
	WeaponSkillMagic            WeaponSkillType = "magic"
)

type SkillBonuses struct {
	Running          int `json:"running"`
	Dodging          int `json:"dodging"`
	Blocking         int `json:"blocking"`
	UnarmedCombat    int `json:"unarmedCombat"`
	AxeFighting      int `json:"axeFighting"`
	SwordFighting    int `json:"swordFighting"`
	ClubFighting     int `json:"clubFighting"`
	DistanceFighting int `json:"distanceFighting"`
	Shield           int `json:"shield"`
	Magic            int `json:"magic"`
}

type ItemDefinition struct {
	ItemID           string          `json:"itemId"`
	Name             string          `json:"name"`
	ItemType         ItemType        `json:"itemType"`
	RequiredLevel    int             `json:"requiredLevel"`
	AllowedSlots     []EquipmentSlot `json:"allowedSlots"`
	AttackPowerBonus int             `json:"attackPowerBonus"`
	DefenseBonus     int             `json:"defenseBonus"`
	AttackInterval   float64         `json:"attackInterval"`
	AttackRange      float64         `json:"attackRange"`
	WeaponSkillType  WeaponSkillType `json:"weaponSkillType"`
	TwoHanded        bool            `json:"twoHanded"`
	SkillBonuses     SkillBonuses    `json:"skillBonuses"`
}

type PlayerEquipment struct {
	Head     string `json:"head"`
	Chest    string `json:"chest"`
	Legs     string `json:"legs"`
	Feet     string `json:"feet"`
	MainHand string `json:"mainHand"`
	OffHand  string `json:"offHand"`
}

type EquipmentStatBonuses struct {
	AttackPowerBonus int
	DefenseBonus     int
	SkillBonuses     SkillBonuses
}

func (item ItemDefinition) CanEquipIn(slot EquipmentSlot) bool {
	for _, allowedSlot := range item.AllowedSlots {
		if allowedSlot == slot {
			return true
		}
	}

	return false
}

func (item ItemDefinition) IsWeapon() bool {
	return item.ItemType == ItemTypeWeapon
}

func (item ItemDefinition) IsShield() bool {
	return item.ItemType == ItemTypeShield
}

func (equipment PlayerEquipment) ItemIDForSlot(slot EquipmentSlot) string {
	switch slot {
	case EquipmentSlotHead:
		return equipment.Head
	case EquipmentSlotChest:
		return equipment.Chest
	case EquipmentSlotLegs:
		return equipment.Legs
	case EquipmentSlotFeet:
		return equipment.Feet
	case EquipmentSlotMainHand:
		return equipment.MainHand
	case EquipmentSlotOffHand:
		return equipment.OffHand
	default:
		return ""
	}
}

func (equipment *PlayerEquipment) SetItemIDForSlot(slot EquipmentSlot, itemID string) bool {
	switch slot {
	case EquipmentSlotHead:
		equipment.Head = itemID
	case EquipmentSlotChest:
		equipment.Chest = itemID
	case EquipmentSlotLegs:
		equipment.Legs = itemID
	case EquipmentSlotFeet:
		equipment.Feet = itemID
	case EquipmentSlotMainHand:
		equipment.MainHand = itemID
	case EquipmentSlotOffHand:
		equipment.OffHand = itemID
	default:
		return false
	}

	return true
}

func (bonuses SkillBonuses) Add(other SkillBonuses) SkillBonuses {
	return SkillBonuses{
		Running:          bonuses.Running + other.Running,
		Dodging:          bonuses.Dodging + other.Dodging,
		Blocking:         bonuses.Blocking + other.Blocking,
		UnarmedCombat:    bonuses.UnarmedCombat + other.UnarmedCombat,
		AxeFighting:      bonuses.AxeFighting + other.AxeFighting,
		SwordFighting:    bonuses.SwordFighting + other.SwordFighting,
		ClubFighting:     bonuses.ClubFighting + other.ClubFighting,
		DistanceFighting: bonuses.DistanceFighting + other.DistanceFighting,
		Shield:           bonuses.Shield + other.Shield,
		Magic:            bonuses.Magic + other.Magic,
	}
}
