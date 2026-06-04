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
