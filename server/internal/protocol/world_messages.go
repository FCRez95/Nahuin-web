package protocol

import "nahuin/server/internal/world"

type WorldSnapshotPayload struct {
	ZoneID         string                      `json:"zoneId"`
	Player         SelfPlayerSnapshot          `json:"player"`
	Players        []PublicPlayerState         `json:"players"`
	Monsters       []AuthoritativeMonsterState `json:"monsters"`
	NPCs           []NPCSnapshot               `json:"npcs"`
	LootContainers []LootContainerSnapshot     `json:"lootContainers"`
	Quests         QuestJournalSummary         `json:"quests"`
}

type WorldSnapshotMessage struct {
	Type    string               `json:"type"`
	Payload WorldSnapshotPayload `json:"payload"`
}

type MonsterStatePayload struct {
	Monsters []AuthoritativeMonsterState `json:"monsters"`
}

type MonsterStateMessage struct {
	Type    string              `json:"type"`
	Payload MonsterStatePayload `json:"payload"`
}

type PlayerStateMessage struct {
	Type    string            `json:"type"`
	Payload PublicPlayerState `json:"payload"`
}

type PlayerLeftPayload struct {
	PlayerID string               `json:"playerId"`
	ZoneID   string               `json:"zoneId"`
	Revision world.EntityRevision `json:"revision"`
}

type PlayerLeftMessage struct {
	Type    string            `json:"type"`
	Payload PlayerLeftPayload `json:"payload"`
}
