package world

const (
	ZoneRookGuard1 = "rookguard_zone1"
	ZoneRookGuard2 = "rookguard_zone2"
)

var RookGuardStageTwoStartPosition = Position{X: 6, Y: 4}

type PlayerZoneVisibility string

const (
	PlayerZoneOffline PlayerZoneVisibility = "offline"
	PlayerZoneOnline  PlayerZoneVisibility = "online"
)

func PlayerZoneVisibilityFor(zoneID string) (PlayerZoneVisibility, bool) {
	switch zoneID {
	case ZoneRookGuard1:
		return PlayerZoneOffline, true
	case ZoneRookGuard2, "zone_1":
		return PlayerZoneOnline, true
	default:
		return "", false
	}
}

func IsOnlinePlayerZone(zoneID string) bool {
	visibility, ok := PlayerZoneVisibilityFor(zoneID)
	return ok && visibility == PlayerZoneOnline
}
