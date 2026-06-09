package world

const (
	ZoneRookGuard1 = "rookguard_zone1"
	ZoneRookGuard2 = "rookguard_zone2"
)

var RookGuardStageTwoStartPosition = Position{X: 9, Y: 4}

func IsOnlinePlayerZone(zoneID string) bool {
	return zoneID != ZoneRookGuard1
}
