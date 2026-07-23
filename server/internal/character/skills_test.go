package character

import (
	"reflect"
	"testing"

	"nahuin/server/internal/content"
)

func TestLearnSkillIsExplicitAndIdempotent(t *testing.T) {
	var skills Skills
	for _, skillID := range content.AllSkillIDs() {
		if HasLearnedSkill(&skills, skillID) || SkillProgress(&skills, skillID) != nil {
			t.Fatalf("empty skills unexpectedly contain %q", skillID)
		}
		learned, err := LearnSkill(&skills, skillID)
		if err != nil || !learned {
			t.Fatalf("learn %q: learned=%v err=%v", skillID, learned, err)
		}
		progress := SkillProgress(&skills, skillID)
		want := Progress{Level: 1, CurrentExperience: 0, ExperienceToNext: ExperienceToNextSkillLevel(1)}
		if progress == nil || !reflect.DeepEqual(*progress, want) {
			t.Fatalf("unexpected %q progress: %+v", skillID, progress)
		}
		progress.Level = 4
		progress.CurrentExperience = 17
		progress.ExperienceToNext = ExperienceToNextSkillLevel(4)
		learned, err = LearnSkill(&skills, skillID)
		if err != nil || learned {
			t.Fatalf("relearn %q: learned=%v err=%v", skillID, learned, err)
		}
		if progress := SkillProgress(&skills, skillID); progress == nil || progress.Level != 4 || progress.CurrentExperience != 17 {
			t.Fatalf("relearning reset %q: %+v", skillID, progress)
		}
	}
}

func TestSkillHelpersRejectInvalidInputs(t *testing.T) {
	var skills Skills
	if learned, err := LearnSkill(&skills, "unknown"); err == nil || learned {
		t.Fatalf("invalid skill learned=%v err=%v", learned, err)
	}
	if learned, err := LearnSkill(nil, content.SkillIDRunning); err == nil || learned {
		t.Fatalf("nil skills learned=%v err=%v", learned, err)
	}
	if SkillProgress(nil, content.SkillIDRunning) != nil || SkillProgress(&skills, "unknown") != nil || HasLearnedSkill(&skills, "unknown") {
		t.Fatal("invalid or nil skill lookup must be empty")
	}
}
