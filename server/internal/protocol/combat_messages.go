package protocol

const (
	CombatResultHit      = "hit"
	CombatResultDodged   = "dodged"
	CombatResultBlocked  = "blocked"
	CombatResultNoDamage = "no_damage"
	CombatResultKilled   = "killed"
)

type AttackResultPayload struct {
	Accepted         bool   `json:"accepted"`
	Reason           string `json:"reason,omitempty"`
	PlayerID         string `json:"playerId"`
	TargetID         string `json:"targetId"`
	Damage           int    `json:"damage"`
	MonsterCurrentHP int    `json:"monsterCurrentHp"`
	MonsterMaxHP     int    `json:"monsterMaxHp"`
	Killed           bool   `json:"killed"`
	Dodged           bool   `json:"dodged"`
	Blocked          bool   `json:"blocked"`
}

type AttackResultMessage struct {
	Type    string              `json:"type"`
	Payload AttackResultPayload `json:"payload"`
}

type MonsterAttackResultPayload struct {
	MonsterID       string `json:"monsterId"`
	PlayerID        string `json:"playerId"`
	Damage          int    `json:"damage"`
	PlayerCurrentHP int    `json:"playerCurrentHp"`
	PlayerMaxHP     int    `json:"playerMaxHp"`
	Killed          bool   `json:"killed"`
	Dodged          bool   `json:"dodged"`
	Blocked         bool   `json:"blocked"`
}

type MonsterAttackResultMessage struct {
	Type    string                     `json:"type"`
	Payload MonsterAttackResultPayload `json:"payload"`
}
