package content

import (
	"reflect"
	"testing"
)

func TestSkillIDsAreStableAndMapWeaponSkillsExplicitly(t *testing.T) {
	want := []SkillID{
		SkillIDRunning,
		SkillIDDodging,
		SkillIDBlocking,
		SkillIDUnarmedCombat,
		SkillIDAxeFighting,
		SkillIDSwordFighting,
		SkillIDClubFighting,
		SkillIDDistanceFighting,
		SkillIDShield,
		SkillIDMagic,
		SkillIDDualWielding,
	}
	got := AllSkillIDs()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected skill order: %v", got)
	}
	got[0] = "mutated"
	if !reflect.DeepEqual(AllSkillIDs(), want) {
		t.Fatal("AllSkillIDs leaked its backing slice")
	}
	for _, skillID := range want {
		if !skillID.Valid() {
			t.Fatalf("skill %q must be valid", skillID)
		}
		if display, ok := SkillDisplayName(skillID); !ok || display == "" {
			t.Fatalf("skill %q has no display name", skillID)
		}
	}
	if SkillID("unknown").Valid() {
		t.Fatal("unknown skill must be invalid")
	}

	mappings := map[WeaponSkillType]SkillID{
		WeaponSkillUnarmedCombat:    SkillIDUnarmedCombat,
		WeaponSkillAxeFighting:      SkillIDAxeFighting,
		WeaponSkillSwordFighting:    SkillIDSwordFighting,
		WeaponSkillClubFighting:     SkillIDClubFighting,
		WeaponSkillDistanceFighting: SkillIDDistanceFighting,
		WeaponSkillMagic:            SkillIDMagic,
	}
	for weaponSkill, wantSkill := range mappings {
		if gotSkill, ok := SkillIDForWeaponSkill(weaponSkill); !ok || gotSkill != wantSkill {
			t.Fatalf("weapon skill %q mapped to %q, %v", weaponSkill, gotSkill, ok)
		}
	}
	for _, weaponSkill := range []WeaponSkillType{"", WeaponSkillNone, "unknown"} {
		if gotSkill, ok := SkillIDForWeaponSkill(weaponSkill); ok || gotSkill != "" {
			t.Fatalf("unexpected mapping for %q: %q, %v", weaponSkill, gotSkill, ok)
		}
	}
}
