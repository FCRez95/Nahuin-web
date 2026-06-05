package character

type PlayerStats struct {
	MaxHP              int     `json:"maxHp"`
	MaxMana            int     `json:"maxMana"`
	BaseAttackPower    int     `json:"baseAttackPower"`
	BaseAttackInterval float64 `json:"baseAttackInterval"`
	BaseAttackRange    float64 `json:"baseAttackRange"`
	BaseMovementSpeed  float64 `json:"baseMovementSpeed"`
	BaseDodgeChance    float64 `json:"baseDodgeChance"`
	BaseBlockChance    float64 `json:"baseBlockChance"`
	BaseDefense        int     `json:"baseDefense"`
	HPRegen            float64 `json:"hpRegen"`
	ManaRegen          float64 `json:"manaRegen"`
	Skills             Skills  `json:"skills"`
}

func NewDefaultPlayerStats() PlayerStats {
	stats := NewBasePlayerStats()
	stats.Skills = NewDefaultSkills()
	return stats
}

func NewBasePlayerStats() PlayerStats {
	return PlayerStats{
		MaxHP:              100,
		MaxMana:            100,
		BaseAttackPower:    1,
		BaseAttackInterval: 3.0,
		BaseAttackRange:    1,
		BaseMovementSpeed:  1,
		BaseDodgeChance:    0.02,
		BaseBlockChance:    0.02,
		BaseDefense:        1,
		HPRegen:            0.5,
		ManaRegen:          0.5,
	}
}
