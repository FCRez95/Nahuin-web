package content

type SkillID string

const (
	SkillIDRunning          SkillID = "running"
	SkillIDDodging          SkillID = "dodging"
	SkillIDBlocking         SkillID = "blocking"
	SkillIDUnarmedCombat    SkillID = "unarmed_combat"
	SkillIDAxeFighting      SkillID = "axe_fighting"
	SkillIDSwordFighting    SkillID = "sword_fighting"
	SkillIDClubFighting     SkillID = "club_fighting"
	SkillIDDistanceFighting SkillID = "distance_fighting"
	SkillIDShield           SkillID = "shield"
	SkillIDMagic            SkillID = "magic"
	SkillIDDualWielding     SkillID = "dual_wielding"
)

var allSkillIDs = []SkillID{
	SkillIDRunning,
	SkillIDDodging,
	SkillIDBlocking,
	SkillIDUnarmedCombat,
	SkillIDAxeFighting,
	SkillIDSwordFighting,
	SkillIDClubFighting,
	SkillIDDistanceFighting,
	SkillIDShield,
	SkillIDMagic,
	SkillIDDualWielding,
}

func (id SkillID) Valid() bool {
	switch id {
	case SkillIDRunning,
		SkillIDDodging,
		SkillIDBlocking,
		SkillIDUnarmedCombat,
		SkillIDAxeFighting,
		SkillIDSwordFighting,
		SkillIDClubFighting,
		SkillIDDistanceFighting,
		SkillIDShield,
		SkillIDMagic,
		SkillIDDualWielding:
		return true
	default:
		return false
	}
}

func AllSkillIDs() []SkillID {
	return append([]SkillID(nil), allSkillIDs...)
}

func SkillIDForWeaponSkill(weaponSkill WeaponSkillType) (SkillID, bool) {
	switch weaponSkill {
	case WeaponSkillUnarmedCombat:
		return SkillIDUnarmedCombat, true
	case WeaponSkillAxeFighting:
		return SkillIDAxeFighting, true
	case WeaponSkillSwordFighting:
		return SkillIDSwordFighting, true
	case WeaponSkillClubFighting:
		return SkillIDClubFighting, true
	case WeaponSkillDistanceFighting:
		return SkillIDDistanceFighting, true
	case WeaponSkillMagic:
		return SkillIDMagic, true
	default:
		return "", false
	}
}

func SkillDisplayName(id SkillID) (string, bool) {
	switch id {
	case SkillIDRunning:
		return "Running", true
	case SkillIDDodging:
		return "Dodging", true
	case SkillIDBlocking:
		return "Blocking", true
	case SkillIDUnarmedCombat:
		return "Unarmed Combat", true
	case SkillIDAxeFighting:
		return "Axe Fighting", true
	case SkillIDSwordFighting:
		return "Sword Fighting", true
	case SkillIDClubFighting:
		return "Club Fighting", true
	case SkillIDDistanceFighting:
		return "Distance Fighting", true
	case SkillIDShield:
		return "Shield", true
	case SkillIDMagic:
		return "Magic", true
	case SkillIDDualWielding:
		return "Dual Wielding", true
	default:
		return "", false
	}
}
