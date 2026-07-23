package character

type QuestStatus string

const (
	QuestStatusActive        QuestStatus = "active"
	QuestStatusReadyToTurnIn QuestStatus = "ready_to_turn_in"
	QuestStatusCompleted     QuestStatus = "completed"
)

func (status QuestStatus) Valid() bool {
	return status == QuestStatusActive || status == QuestStatusReadyToTurnIn || status == QuestStatusCompleted
}

type QuestRequirementProgress struct {
	RequirementID string
	CurrentCount  int
	RequiredCount int
	SequenceIndex int
	PartialCount  float64
}
type QuestProgress struct {
	QuestID         string
	Status          QuestStatus
	Requirements    []QuestRequirementProgress
	AcceptedAtUnix  int64
	CompletedAtUnix int64
}
