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
		nil,
		true,
		&LearnedSkillSummary{
			SkillID: content.SkillIDRunning, Progress: progress, NewlyLearned: true,
		},
	)
	if completed.Payload.LearnedSkill == nil ||
		completed.Payload.LearnedSkill.SkillID != content.SkillIDRunning ||
		!completed.Payload.NewlyCompleted ||
		completed.Payload.RewardExperience != 25 {
		t.Fatalf("unexpected completion payload: %+v", completed.Payload)
	}
	encoded, err = json.Marshal(completed)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"grantedItems":[]`) {
		t.Fatalf("completion replay must contain an initialized grant list: %s", encoded)
	}
}

func TestQuestRewardSummariesAndCompletionDeltasUseCanonicalItemNames(t *testing.T) {
	registry, err := content.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	summary, ok := BuildQuestSummary(registry, character.QuestProgress{
		QuestID: content.QuestIDRookGuardBrothersErrand,
		Status:  character.QuestStatusActive,
	})
	if !ok || summary.Rewards.Experience != 25 ||
		len(summary.Rewards.Items) != 1 ||
		summary.Rewards.Items[0] != (QuestRewardItemSummary{
			ItemID:   content.ItemIDDualCoin,
			Name:     "Dual Coin",
			Quantity: 1,
		}) {
		t.Fatalf("unexpected quest reward summary: %+v", summary.Rewards)
	}

	message := BuildQuestCompletedMessage(
		"request",
		summary,
		25,
		[]QuestRewardItemSummary{{
			ItemID: content.ItemIDDualCoin, Name: "Dual Coin", Quantity: 1,
		}},
		true,
		nil,
	)
	encoded, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"grantedItems":[{"itemId":"dual_coin","name":"Dual Coin","quantity":1}]`) ||
		strings.Contains(string(encoded), "instanceId") {
		t.Fatalf("completion reward delta has the wrong shape: %s", encoded)
	}
}
