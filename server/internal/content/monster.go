package content

type MonsterStats struct {
	MaxHP                int      `json:"maxHp"`
	ExperienceReward     int      `json:"experienceReward"`
	AttackPower          int      `json:"attackPower"`
	AttackInterval       float64  `json:"attackInterval"`
	AttackRange          float64  `json:"attackRange"`
	MovementSpeed        float64  `json:"movementSpeed"`
	AggroRange           float64  `json:"aggroRange"`
	ChaseRange           float64  `json:"chaseRange"`
	DodgeChance          float64  `json:"dodgeChance"`
	BlockChance          float64  `json:"blockChance"`
	Defense              int      `json:"defense"`
	HPRegen              float64  `json:"hpRegen"`
	ManaRegen            float64  `json:"manaRegen"`
	ElementalResistances []string `json:"elementalResistances,omitempty"`
	ElementalWeaknesses  []string `json:"elementalWeaknesses,omitempty"`
}

var MonsterTypes = map[string]MonsterStats{
	"slime": {
		MaxHP:            4000,
		ExperienceReward: 25,
		AttackPower:      4,
		AttackInterval:   3.5,
		AttackRange:      1,
		MovementSpeed:    1,
		AggroRange:       4,
		ChaseRange:       7,
		DodgeChance:      0.01,
		BlockChance:      0,
		Defense:          1,
		HPRegen:          0,
		ManaRegen:        0,
		ElementalWeaknesses: []string{
			"fire",
			"air",
		},
		ElementalResistances: []string{
			"water",
			"earth",
		},
	},
	"wolf": {
		MaxHP:            70,
		ExperienceReward: 45,
		AttackPower:      8,
		AttackInterval:   2.5,
		AttackRange:      1,
		MovementSpeed:    2,
		AggroRange:       5,
		ChaseRange:       9,
		DodgeChance:      0.04,
		BlockChance:      0,
		Defense:          2,
		HPRegen:          0,
		ManaRegen:        0,
		ElementalWeaknesses: []string{
			"water",
			"earth",
		},
		ElementalResistances: []string{
			"fire",
			"air",
		},
	},
}

func GetMonsterStats(monsterType string) (MonsterStats, bool) {
	stats, ok := MonsterTypes[monsterType]
	return stats, ok
}
