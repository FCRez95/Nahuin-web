package character

import (
	"math"

	"nahuin/server/internal/content"
)

const (
	hpPerLevel            = 8
	manaPerLevel          = 5
	attackPowerPerLevel   = 1.0
	defensePerLevel       = 0.5
	dodgeChancePerLevel   = 0.0015
	blockChancePerLevel   = 0.0015
	movementSpeedPerLevel = 0.02

	maxLevelMovementSpeedBonus = 1.5

	attackPowerPerSkillLevel             = 0.04
	defensePerShieldSkillLevel           = 0.02
	dodgeChancePerSkillLevel             = 0.006
	blockChancePerSkillLevel             = 0.006
	runningSpeedPerSkillLevel            = 0.02
	attackIntervalReductionPerSkillLevel = 0.005
	maxAttackIntervalReduction           = 0.5

	maxDodgeChance       = 0.45
	maxBlockChance       = 0.45
	maxRunningSpeedBonus = 1.5

	shieldDefensivePenalty = 0.5
)

type FinalBattleStats struct {
	MaxHP                     int               `json:"maxHp"`
	MaxMana                   int               `json:"maxMana"`
	AttackPower               float64           `json:"attackPower"`
	Defense                   float64           `json:"defense"`
	DodgeChance               float64           `json:"dodgeChance"`
	BlockChance               float64           `json:"blockChance"`
	AttackInterval            float64           `json:"attackInterval"`
	AttackRange               float64           `json:"attackRange"`
	MovementSpeed             float64           `json:"movementSpeed"`
	OffHandAttack             *FinalAttackStats `json:"offHandAttack,omitempty"`
	DualWieldDamageMultiplier float64           `json:"dualWieldDamageMultiplier,omitempty"`
}

type FinalAttackStats struct {
	AttackPower    float64 `json:"attackPower"`
	AttackInterval float64 `json:"attackInterval"`
	AttackRange    float64 `json:"attackRange"`
}

type StatBuffModifiers struct {
	AttackSpeedPercent   float64
	MovementSpeedPercent float64
	DefensePercent       float64
	DodgeChancePercent   float64
	BlockChancePercent   float64
}

func CalculatePlayerFinalBattleStats(
	stats PlayerStats,
	characterLevel Progress,
	equipment content.PlayerEquipment,
	items *content.ItemRegistry,
) FinalBattleStats {
	equipmentBonuses := items.CalculateEquipmentStatBonuses(equipment)
	mainHandWeapon, hasMainHandWeapon := items.GetMainHandWeapon(equipment)
	offHandWeapon, hasOffHandWeapon := items.GetOffHandWeapon(equipment)
	hasShield := items.HasShieldEquipped(equipment)

	levelBonus := math.Max(float64(characterLevel.Level-1), 0)
	levelMovementBonus := math.Min(levelBonus*movementSpeedPerLevel, maxLevelMovementSpeedBonus)

	nonWeaponAttackPowerBonus := equipmentBonuses.AttackPowerBonus
	if hasMainHandWeapon {
		nonWeaponAttackPowerBonus -= mainHandWeapon.Equipment.AttackPowerBonus
	}
	if hasOffHandWeapon {
		nonWeaponAttackPowerBonus -= offHandWeapon.Equipment.AttackPowerBonus
	}
	sharedAttackPower := float64(stats.BaseAttackPower+nonWeaponAttackPowerBonus) +
		levelBonus*attackPowerPerLevel
	levelAdjustedDefense := float64(stats.BaseDefense+equipmentBonuses.DefenseBonus) + levelBonus*defensePerLevel
	levelAdjustedDodgeChance := stats.BaseDodgeChance + levelBonus*dodgeChancePerLevel
	levelAdjustedBlockChance := stats.BaseBlockChance + levelBonus*blockChancePerLevel
	levelAdjustedMovementSpeed := stats.BaseMovementSpeed + levelMovementBonus

	mainAttack := calculateFinalAttackStats(
		sharedAttackPower,
		stats,
		mainHandWeapon,
		hasMainHandWeapon,
		stats.Skills,
		equipmentBonuses.SkillBonuses,
	)

	shieldSkillLevel := float64(effectiveSkillLevel(stats.Skills.Shield, equipmentBonuses.SkillBonuses.Shield))
	defenseMultiplier := 1 + shieldSkillLevel*defensePerShieldSkillLevel

	rawDodgeChance := math.Min(
		levelAdjustedDodgeChance+float64(effectiveSkillLevel(stats.Skills.Dodging, equipmentBonuses.SkillBonuses.Dodging))*dodgeChancePerSkillLevel,
		maxDodgeChance,
	)

	rawBlockChance := math.Min(
		levelAdjustedBlockChance+float64(effectiveSkillLevel(stats.Skills.Blocking, equipmentBonuses.SkillBonuses.Blocking))*blockChancePerSkillLevel,
		maxBlockChance,
	)

	dodgeChance := rawDodgeChance
	blockChance := rawBlockChance

	if hasShield {
		dodgeChance *= shieldDefensivePenalty
	} else {
		blockChance *= shieldDefensivePenalty
	}

	runningSpeedBonus := math.Min(
		float64(effectiveSkillLevel(stats.Skills.Running, equipmentBonuses.SkillBonuses.Running))*runningSpeedPerSkillLevel,
		maxRunningSpeedBonus,
	)

	finalStats := FinalBattleStats{
		MaxHP:          stats.MaxHP + int(levelBonus)*hpPerLevel,
		MaxMana:        stats.MaxMana + int(levelBonus)*manaPerLevel,
		AttackPower:    mainAttack.AttackPower,
		Defense:        levelAdjustedDefense * defenseMultiplier,
		DodgeChance:    dodgeChance,
		BlockChance:    blockChance,
		AttackInterval: mainAttack.AttackInterval,
		AttackRange:    mainAttack.AttackRange,
		MovementSpeed:  levelAdjustedMovementSpeed * (1 + runningSpeedBonus),
	}

	if hasOffHandWeapon && HasLearnedSkill(&stats.Skills, content.SkillIDDualWielding) {
		offHandAttack := calculateFinalAttackStats(
			sharedAttackPower,
			stats,
			offHandWeapon,
			true,
			stats.Skills,
			equipmentBonuses.SkillBonuses,
		)
		finalStats.OffHandAttack = &offHandAttack
		finalStats.DualWieldDamageMultiplier = DualWieldDamageMultiplier(
			normalizedProgressLevel(stats.Skills.DualWielding),
		)
	}

	return finalStats
}

func ApplyStatBuffModifiers(stats FinalBattleStats, modifiers StatBuffModifiers) FinalBattleStats {
	if modifiers.AttackSpeedPercent > 0 {
		stats.AttackInterval = stats.AttackInterval / (1 + modifiers.AttackSpeedPercent/100)
		if stats.OffHandAttack != nil {
			offHandAttack := *stats.OffHandAttack
			offHandAttack.AttackInterval = offHandAttack.AttackInterval /
				(1 + modifiers.AttackSpeedPercent/100)
			stats.OffHandAttack = &offHandAttack
		}
	}

	if modifiers.MovementSpeedPercent > 0 {
		stats.MovementSpeed *= 1 + modifiers.MovementSpeedPercent/100
	}

	if modifiers.DefensePercent > 0 {
		stats.Defense *= 1 + modifiers.DefensePercent/100
	}

	if modifiers.DodgeChancePercent > 0 {
		stats.DodgeChance = math.Min(
			stats.DodgeChance+modifiers.DodgeChancePercent/100,
			maxDodgeChance,
		)
	}

	if modifiers.BlockChancePercent > 0 {
		stats.BlockChance = math.Min(
			stats.BlockChance+modifiers.BlockChancePercent/100,
			maxBlockChance,
		)
	}

	return stats
}

func DualWieldDamageMultiplier(level int) float64 {
	if level <= 0 {
		return 0
	}
	return math.Min(1, 0.30+0.005*float64(level))
}

func calculateFinalAttackStats(
	sharedAttackPower float64,
	stats PlayerStats,
	weapon content.ItemDefinition,
	hasWeapon bool,
	skills Skills,
	bonuses content.SkillBonuses,
) FinalAttackStats {
	rawAttackPower := sharedAttackPower
	weaponSkillType := content.WeaponSkillUnarmedCombat
	baseAttackInterval := stats.BaseAttackInterval
	attackRange := stats.BaseAttackRange

	if hasWeapon {
		rawAttackPower += float64(weapon.Equipment.AttackPowerBonus)
		weaponSkillType = weapon.Equipment.WeaponSkillType
		baseAttackInterval = weapon.Equipment.AttackInterval
		attackRange = weapon.Equipment.AttackRange
	}

	attackSkillLevel := attackSkillLevelForWeapon(skills, bonuses, weaponSkillType)
	return FinalAttackStats{
		AttackPower: rawAttackPower *
			(1 + float64(attackSkillLevel)*attackPowerPerSkillLevel),
		AttackInterval: calculateAttackInterval(baseAttackInterval, attackSkillLevel),
		AttackRange:    attackRange,
	}
}

func normalizedProgressLevel(progress *Progress) int {
	if progress == nil || progress.Level < 1 {
		return 0
	}

	return progress.Level
}

func effectiveSkillLevel(progress *Progress, bonus int) int {
	if progress == nil {
		return 0
	}
	return normalizedProgressLevel(progress) + bonus
}

func attackSkillLevelForWeapon(
	skills Skills,
	bonuses content.SkillBonuses,
	weaponSkillType content.WeaponSkillType,
) int {
	switch weaponSkillType {
	case content.WeaponSkillAxeFighting:
		return effectiveSkillLevel(skills.AxeFighting, bonuses.AxeFighting)
	case content.WeaponSkillSwordFighting:
		return effectiveSkillLevel(skills.SwordFighting, bonuses.SwordFighting)
	case content.WeaponSkillClubFighting:
		return effectiveSkillLevel(skills.ClubFighting, bonuses.ClubFighting)
	case content.WeaponSkillDistanceFighting:
		return effectiveSkillLevel(skills.DistanceFighting, bonuses.DistanceFighting)
	case content.WeaponSkillMagic:
		return effectiveSkillLevel(skills.Magic, bonuses.Magic)
	case content.WeaponSkillUnarmedCombat:
		return effectiveSkillLevel(skills.UnarmedCombat, bonuses.UnarmedCombat)
	default:
		return 0
	}
}

func calculateAttackInterval(baseInterval float64, skillLevel int) float64 {
	reduction := math.Min(float64(skillLevel)*attackIntervalReductionPerSkillLevel, maxAttackIntervalReduction)
	return baseInterval * (1 - reduction)
}
