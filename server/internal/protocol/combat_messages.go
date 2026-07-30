package protocol

import (
	"nahuin/server/internal/content"
	"nahuin/server/internal/world"
)

const (
	CombatResultHit      = "hit"
	CombatResultDodged   = "dodged"
	CombatResultBlocked  = "blocked"
	CombatResultNoDamage = "no_damage"
	CombatResultKilled   = "killed"
)

type AttackResultPayload struct {
	AttackerID       string                `json:"attackerId"`
	TargetID         string                `json:"targetId"`
	AttackerPosition world.Position        `json:"attackerPosition"`
	TargetPosition   world.Position        `json:"targetPosition"`
	Outcome          string                `json:"outcome"`
	Damage           int                   `json:"damage"`
	AttackHand       content.EquipmentSlot `json:"attackHand"`
}

type AttackResultMessage struct {
	Type    string              `json:"type"`
	Payload AttackResultPayload `json:"payload"`
}

type MonsterAttackResultPayload struct {
	MonsterID       string         `json:"monsterId"`
	PlayerID        string         `json:"playerId"`
	MonsterPosition world.Position `json:"monsterPosition"`
	PlayerPosition  world.Position `json:"playerPosition"`
	Outcome         string         `json:"outcome"`
	Damage          int            `json:"damage"`
}

type MonsterAttackResultMessage struct {
	Type    string                     `json:"type"`
	Payload MonsterAttackResultPayload `json:"payload"`
}
