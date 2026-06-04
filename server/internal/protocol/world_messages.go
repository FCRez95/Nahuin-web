package protocol

import "nahuin/server/internal/world"

type MonsterSnapshot struct {
	MonsterID   string         `json:"monsterId"`
	MonsterType string         `json:"monsterType"`
	Position    world.Position `json:"position"`
	CurrentHP   int            `json:"currentHp"`
	MaxHP       int            `json:"maxHp"`
	State       string         `json:"state"`
}

type WorldSnapshotPayload struct {
	ZoneID   string            `json:"zoneId"`
	Player   *PlayerSnapshot   `json:"player,omitempty"`
	Monsters []MonsterSnapshot `json:"monsters"`
}

type WorldSnapshotMessage struct {
	Type    string               `json:"type"`
	Payload WorldSnapshotPayload `json:"payload"`
}

type MonsterStatePayload struct {
	Monsters []MonsterSnapshot `json:"monsters"`
}

type MonsterStateMessage struct {
	Type    string              `json:"type"`
	Payload MonsterStatePayload `json:"payload"`
}
