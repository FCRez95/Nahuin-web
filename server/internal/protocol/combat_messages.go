package protocol

import "nahuin/server/internal/world"

const (
	CombatResultHit      = "hit"
	CombatResultDodged   = "dodged"
	CombatResultBlocked  = "blocked"
	CombatResultNoDamage = "no_damage"
	CombatResultKilled   = "killed"
)

type AttackResultPayload struct {
	AttackerID       string         `json:"attackerId"`
	TargetID         string         `json:"targetId"`
	AttackerPosition world.Position `json:"attackerPosition"`
	TargetPosition   world.Position `json:"targetPosition"`
	Outcome          string         `json:"outcome"`
	Damage           int            `json:"damage"`

	// Compatibility facts are available to server-side callers and old
	// behavioral tests, but are deliberately not part of the presentation
	// wire contract.
	PlayerID string `json:"-"`
	Killed   bool   `json:"-"`
	Dodged   bool   `json:"-"`
	Blocked  bool   `json:"-"`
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

	Killed  bool `json:"-"`
	Dodged  bool `json:"-"`
	Blocked bool `json:"-"`
}

type MonsterAttackResultMessage struct {
	Type    string                     `json:"type"`
	Payload MonsterAttackResultPayload `json:"payload"`
}
