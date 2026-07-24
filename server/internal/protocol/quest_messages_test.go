package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"nahuin/server/internal/character"
	"nahuin/server/internal/content"
)

func TestQuestResultMessagesEncodeCanonicalEffectsAndNonNullCollections(t *testing.T) {
	accepted := BuildQuestAcceptedMessage("request", QuestSummary{QuestID: "quest"}, nil, false)
	encoded, err := json.Marshal(accepted)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"grantedItems":[]`) ||
		!strings.Contains(string(encoded), `"newlyAccepted":false`) {
		t.Fatalf("acceptance replay must contain an initialized grant list: %s", encoded)
	}

	progress := character.Progress{Level: 1, ExperienceToNext: 50}
	completed := BuildQuestCompletedMessage(
		"request",
		QuestSummary{QuestID: "quest"},
		25,
		true,
		&LearnedSkillSummary{
			SkillID: content.SkillIDRunning, Progress: progress, NewlyLearned: true,
		},
		PlayerProgressionSnapshot{},
	)
	if completed.Payload.LearnedSkill == nil ||
		completed.Payload.LearnedSkill.SkillID != content.SkillIDRunning ||
		!completed.Payload.NewlyCompleted ||
		completed.Payload.RewardExperience != 25 {
		t.Fatalf("unexpected completion payload: %+v", completed.Payload)
	}
}
