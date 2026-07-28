package world

import "testing"

func TestPlayerZoneVisibilityForExplicitlyClassifiesCurrentZones(t *testing.T) {
	tests := []struct {
		zone       string
		visibility PlayerZoneVisibility
		online     bool
	}{
		{ZoneRookGuard1, PlayerZoneOffline, false},
		{ZoneRookGuard2, PlayerZoneOnline, true},
		{"zone_1", PlayerZoneOnline, true},
	}
	for _, test := range tests {
		visibility, ok := PlayerZoneVisibilityFor(test.zone)
		if !ok || visibility != test.visibility ||
			IsOnlinePlayerZone(test.zone) != test.online {
			t.Fatalf(
				"zone %q visibility=(%q,%t) online=%t",
				test.zone,
				visibility,
				ok,
				IsOnlinePlayerZone(test.zone),
			)
		}
	}
}

func TestPlayerZoneVisibilityForFailsUnknownZonesClosed(t *testing.T) {
	if visibility, ok := PlayerZoneVisibilityFor("future-zone"); ok || visibility != "" {
		t.Fatalf("unknown zone visibility=(%q,%t)", visibility, ok)
	}
	if IsOnlinePlayerZone("future-zone") {
		t.Fatal("unknown zone must not default to online")
	}
}
