package protocol

import "testing"

func TestEntityVisibilityExitConstructionIsStrict(t *testing.T) {
	message, err := BuildEntityVisibilityExitMessage(
		VisibilityEntityMonster,
		"monster",
		"zone",
	)
	if err != nil {
		t.Fatal(err)
	}
	if message.Type != "entity_visibility_exit" ||
		message.Payload.EntityKind != VisibilityEntityMonster ||
		message.Payload.EntityID != "monster" ||
		message.Payload.ZoneID != "zone" {
		t.Fatalf("message = %+v", message)
	}
	for _, test := range []struct {
		kind VisibilityEntityKind
		id   string
		zone string
	}{
		{kind: "npc", id: "id", zone: "zone"},
		{kind: VisibilityEntityLoot, zone: "zone"},
		{kind: VisibilityEntityPlayer, id: "id"},
	} {
		if _, err := BuildEntityVisibilityExitMessage(
			test.kind,
			test.id,
			test.zone,
		); err == nil {
			t.Fatalf("invalid exit succeeded: %+v", test)
		}
	}
}
